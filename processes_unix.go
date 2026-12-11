//go:build !windows

package gameproc

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Rethunk-Tech/go-desktopenv/flatpak"
	"github.com/Rethunk-Tech/go-safefs"
)

// nameIndex is the wanted names, keyed once per Processes call as runs compared them: exact base for a Linux
// name, lower-case stem for a .exe or .dll.
type nameIndex struct {
	exact  map[string]struct{}
	folded map[string]struct{}
}

func indexNames(names []string) nameIndex {
	idx := nameIndex{
		exact:  make(map[string]struct{}, len(names)),
		folded: make(map[string]struct{}, len(names)),
	}
	for _, n := range names {
		idx.exact[n] = struct{}{}
		idx.folded[strings.ToLower(trimExe(n))] = struct{}{}
	}
	return idx
}

// comparableArg is the base name runs matched against, plus whether that match folded case (.exe/.dll).
// Wine and Proton carry the Windows path of the game as their program, and Windows names ignore case. A Linux
// name is matched exactly: ignoring case there would make /bin/sh a program called "SH".
func comparableArg(a string) (key string, fold bool) {
	base := filepath.Base(strings.ReplaceAll(a, `\`, "/"))
	if ext := strings.ToLower(filepath.Ext(base)); ext == ".exe" || ext == ".dll" {
		return strings.ToLower(strings.TrimSuffix(base, filepath.Ext(base))), true
	}
	return base, false
}

func (idx nameIndex) hasArg(a string) bool {
	key, fold := comparableArg(a)
	if fold {
		_, ok := idx.folded[key]
		return ok
	}
	_, ok := idx.exact[key]
	return ok
}

func (idx nameIndex) runs(args []string) bool {
	if len(args) == 0 {
		return false
	}
	if idx.hasArg(args[0]) {
		return !systemProgram(args[0])
	}
	return hosted(args) && len(args) > 1 && idx.hasArg(args[1])
}

// runs reports whether args start the program name, directly or through dotnet or mono.
func runs(args []string, name string) bool {
	return indexNames([]string{name}).runs(args)
}

// hosted reports whether args run a program through dotnet or mono, which then is the second argument.
func hosted(args []string) bool {
	if len(args) < 2 {
		return false
	}
	host := filepath.Base(args[0])
	return host == "dotnet" || host == "mono"
}

// runsAny reports whether args start any of names.
func runsAny(args, names []string) bool {
	return indexNames(names).runs(args)
}

// Named reports whether p is one of names, as Processes matched it.
func (p Process) Named(names ...string) bool { return runsAny(p.Args, names) }

// Processes lists running processes whose program is one of names, in one pass over the process table. procDir is a
// /proc-shaped tree. Only the literal "/proc" inside a Flatpak lists the host's processes, through flatpak-spawn
// (which needs --talk-name=org.freedesktop.Flatpak); a fake tree is never sent to the host.
func Processes(procDir string, names ...string) ([]Process, error) {
	if procDir == "/proc" && flatpak.Inside() {
		return hostProcesses(names)
	}
	idx := indexNames(names)
	entries, err := os.ReadDir(procDir)
	if err != nil {
		return nil, err
	}
	var out []Process
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		raw, err := safefs.ReadFile(filepath.Join(procDir, e.Name(), "cmdline"))
		if err != nil {
			continue
		}
		args := strings.Split(string(bytes.TrimRight(raw, "\x00")), "\x00")
		if !idx.runs(args) {
			continue
		}
		p := Process{PID: pid, Args: args}
		// Unreadable for another user's process, and the Args still name the install then.
		p.Exe, _ = os.Readlink(filepath.Join(procDir, e.Name(), "exe"))
		// A program named without its folder ("sh") is a system one when its executable is. One named by a path is
		// judged by that path alone: Wine names the game's .exe, though its executable may be a system Wine's.
		if !strings.ContainsAny(args[0], `/\`) && systemProgram(p.Exe) && !hosted(args) {
			continue
		}
		p.Start = startTime(procDir, e.Name())
		out = append(out, p)
	}
	return out, nil
}

// clockTicks is the kernel's USER_HZ, 100 on every Linux platform Go supports.
const clockTicks = 100

// startTime is when the process began, from its /proc/<pid>/stat start tick and the boot time in /proc/stat;
// the zero time when either is unreadable.
func startTime(procDir, pid string) time.Time {
	stat, err := safefs.ReadFile(filepath.Join(procDir, pid, "stat"))
	if err != nil {
		return time.Time{}
	}
	// The command name may hold spaces and parentheses, so fields count from the last ')'.
	_, afterName, found := strings.CutLast(string(stat), ")")
	if !found {
		return time.Time{}
	}
	fields := strings.Fields(afterName)
	if len(fields) < 20 {
		return time.Time{}
	}
	ticks, err := strconv.ParseInt(fields[19], 10, 64)
	if err != nil {
		return time.Time{}
	}
	sys, err := safefs.ReadFile(filepath.Join(procDir, "stat"))
	if err != nil {
		return time.Time{}
	}
	for line := range strings.SplitSeq(string(sys), "\n") {
		if v, ok := strings.CutPrefix(line, "btime "); ok {
			boot, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			if err != nil {
				return time.Time{}
			}
			return time.Unix(boot+ticks/clockTicks, 0)
		}
	}
	return time.Time{}
}

// hostScript lists every host process, since /proc inside the sandbox shows only the sandbox's own. It runs two programs
// in all, not one per process, since a desktop runs hundreds of processes. It prints "pid start-unix" lines (the start
// from the stat start tick, as hostStartOf computes it, which the proc entry's mtime is not: the kernel may recreate
// that inode while the process runs), a NUL, then grep's "pid/cmdline:arg" record per argument, NUL-terminated so an
// argument may hold any other byte.
const hostScript = hostStartOf + `cd /proc && for p in [0-9]*; do startof "$p" && echo "$p $S $(readlink "$p/exe" 2>/dev/null)"; done; printf '\0'; grep -Hasz '' [0-9]*/cmdline 2>/dev/null; exit 0`

func hostProcesses(names []string) ([]Process, error) {
	out, err := hostOutput("sh", "-c", hostScript)
	if err != nil {
		return nil, err
	}
	return parseHostProcesses(string(out), names...), nil
}

func parseHostProcesses(out string, names ...string) []Process {
	idx := indexNames(names)
	starts, cmdlines, _ := strings.Cut(out, "\x00")
	start := map[int]time.Time{}
	exe := map[int]string{}
	for line := range strings.SplitSeq(starts, "\n") {
		pid, rest, _ := strings.Cut(line, " ")
		sec, path, _ := strings.Cut(rest, " ")
		p, perr := strconv.Atoi(pid)
		s, serr := strconv.ParseInt(sec, 10, 64)
		if perr == nil && serr == nil {
			start[p] = time.Unix(s, 0)
			if path != "" {
				exe[p] = path
			}
		}
	}
	var procs []Process
	cur := Process{PID: -1}
	flush := func() {
		if cur.PID < 0 || !idx.runs(cur.Args) {
			return
		}
		cur.Exe = exe[cur.PID]
		cur.Start = start[cur.PID]
		if len(cur.Args) > 0 && !strings.ContainsAny(cur.Args[0], `/\`) && systemProgram(cur.Exe) && !hosted(cur.Args) {
			return
		}
		procs = append(procs, cur)
	}
	for rec := range strings.SplitSeq(cmdlines, "\x00") {
		file, arg, ok := strings.Cut(rec, ":")
		pidText, isCmdline := strings.CutSuffix(file, "/cmdline")
		pid, err := strconv.Atoi(pidText)
		if !ok || !isCmdline || err != nil {
			continue
		}
		if pid != cur.PID {
			flush()
			cur = Process{PID: pid}
		}
		cur.Args = append(cur.Args, arg)
	}
	flush()
	return procs
}
