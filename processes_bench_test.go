//go:build !windows

package gameproc

import (
	"fmt"
	"testing"
)

func BenchmarkRunsAny(b *testing.B) {
	procs := make([][]string, 1000)
	for i := range procs {
		procs[i] = []string{fmt.Sprintf("/opt/games/game-%d", i)}
	}
	names := make([]string, 400)
	for i := range names {
		names[i] = fmt.Sprintf("title-%d", i)
	}
	names[399] = "game-500"
	b.ReportAllocs()
	b.ResetTimer()
	var n int
	for b.Loop() {
		idx := indexNames(names)
		for _, args := range procs {
			if idx.runs(args) {
				n++
			}
		}
	}
	_ = n
}
