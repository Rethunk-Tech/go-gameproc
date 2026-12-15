# Changelog

Notable changes to `go-gameproc`. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.5] - 2026-12-15

### Changed

- Updated dependencies (go-desktopenv v0.9.4, go-safefs v0.10.1).

## [0.1.4] - 2026-12-10

### Fixed

- Matching many program names against the process table looks up a set instead of comparing every pair.

## [0.1.3] - 2026-11-21

### Fixed

- A `.dll` name is treated as the program it names, and a name that includes `.exe` never matches.
- Programs under `/usr/lib` and `/usr/lib64` are skipped.
- A zero grace on stop no longer reports a successful kill as still exiting.
- A pid wider than 31 bits no longer reaches kill as pid 0.
- On Windows, tracking a reused pid releases the job it replaces, `Alive` reports a process it may not open as running, and `Stop` can kill a recycled pid.
- On Flatpak, host processes are probed through `/proc` so `EPERM` reads as alive, `WaitPID` waits on a recycled host pid, host listing returns a pathless system program, and the host stat file is read whole so a newline in a command name cannot cut the listing.

## [0.1.2] - 2026-11-07

### Fixed

- On Flatpak, a host process is identified by its start tick, and its start time is checked and the signal sent in one host command.
- On Windows, a NUL in the environment is refused and liveness is read from the process handle.
- On Unix, signals go through a pidfd and a recycled pid is refused.

## [0.1.1] - 2026-11-02

### Fixed

- A process's start time is unknown, rather than misread, when its `/proc` stat line has no closing parenthesis.

## [0.1.0] - 2026-10-29

### Added

- `Processes` lists the running processes whose program is one of the given names in one pass: executable, command
  line and start time, from a `/proc`-shaped tree, from the host through `flatpak-spawn` inside a Flatpak, or from
  Toolhelp on Windows. It never mistakes a system program, or a launcher that names the program in its arguments,
  for the program.
- `Process.Named`, `RunsFrom`, `LinkedFrom` and `ExeIs` tell which install a process runs from: by executable, by an
  argument, by a Wine `Z:` path, or through a symlinked deploy.
- `Alive`, `Terminate`, `Stop` and `ImagePath` check, end and identify a process by pid. `Stop` asks a Wine process
  to close first, so a launcher that tracks it sees a clean exit.
- `WaitPID` and `StatusOf` wait for any pid and report its exit code and signal; a Unix process that is not a child
  gives `ErrNotChild` once it is gone.
- `PrepareTree`, `TrackTree`, `KillTree` and `UntrackTree` start a child so that it and everything it starts can be
  ended together: a process group on Unix, a job object on Windows.
- `StartOwnConsole` starts a Windows console program in a console that it reads and writes itself.

[Unreleased]: https://github.com/Rethunk-Tech/go-gameproc/compare/v0.1.4...HEAD
[0.1.4]: https://github.com/Rethunk-Tech/go-gameproc/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/Rethunk-Tech/go-gameproc/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/Rethunk-Tech/go-gameproc/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/Rethunk-Tech/go-gameproc/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/Rethunk-Tech/go-gameproc/releases/tag/v0.1.0
