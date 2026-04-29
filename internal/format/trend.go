package format

import (
	"fmt"
	"io"
	"math"

	"github.com/local/todo-cli/internal/snapshot"
)

type TrendFormatter struct {
	w    io.Writer
	last int
}

func NewTrendFormatter(w io.Writer, last int) *TrendFormatter {
	return &TrendFormatter{w: w, last: last}
}

func (f *TrendFormatter) RenderSnapshots(snaps []snapshot.Snapshot) {
	if len(snaps) == 0 {
		fmt.Fprintln(f.w, "no snapshot data yet — run `todo install-hooks` to start tracking")
		return
	}
	if f.last <= 0 {
		// last<=0 treated as no limit
	} else if len(snaps) > f.last {
		snaps = snaps[len(snaps)-f.last:]
	}
	maxVal := 1
	for _, s := range snaps {
		if s.Total > maxVal {
			maxVal = s.Total
		}
	}
	const height = 8
	for row := height; row >= 1; row-- {
		threshold := int(math.Round(float64(maxVal) * float64(row) / float64(height)))
		line := ""
		for _, s := range snaps {
			if s.Total >= threshold {
				line += "█   "
			} else {
				line += "    "
			}
		}
		if row == height {
			fmt.Fprintf(f.w, "%4d │%s\n", maxVal, line)
		} else {
			fmt.Fprintf(f.w, "     │%s\n", line)
		}
	}
	fmt.Fprintf(f.w, "   0 │\n")
	fmt.Fprint(f.w, "     └")
	for range snaps {
		fmt.Fprint(f.w, "────")
	}
	fmt.Fprintln(f.w)
	fmt.Fprint(f.w, "      ")
	for _, s := range snaps {
		short := s.Commit
		if len(short) > 3 {
			short = short[:3]
		}
		fmt.Fprintf(f.w, "%-4s", short)
	}
	fmt.Fprintln(f.w)
	fmt.Fprint(f.w, "      ")
	for _, s := range snaps {
		fmt.Fprintf(f.w, "%-4d", s.Total)
	}
	fmt.Fprintln(f.w)
}
