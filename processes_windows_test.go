//go:build windows

package gameproc

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestNamedSetMatchesPairwise(t *testing.T) {
	old := func(p Process, names []string) bool {
		exe := trimExe(filepath.Base(p.Exe))
		if p.Exe == "" {
			return true
		}
		for _, name := range names {
			if strings.EqualFold(exe, trimExe(name)) {
				return true
			}
		}
		return false
	}
	cases := []struct {
		name  string
		exe   string
		names []string
	}{
		{"case of an exe", `C:\g\GAME.EXE`, []string{"game"}},
		{"exe suffix on the wanted name", `C:\g\My Game.exe`, []string{"My Game.exe"}},
		{"full path", `C:\opt\games\Game.exe`, []string{"Game"}},
		{"suffix-only wanted name", `C:\g\Game.exe`, []string{`dir\Game`}},
		{"empty name list", `C:\g\Game.exe`, nil},
	}
	for _, tc := range cases {
		p := Process{Exe: tc.exe}
		if got, want := p.Named(tc.names...), old(p, tc.names); got != want {
			t.Errorf("%s: set %v pairwise %v exe=%q names=%q", tc.name, got, want, tc.exe, tc.names)
		}
	}
}
