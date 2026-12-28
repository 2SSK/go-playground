package app

import (
	"fmt"
	"gowc/internal/counter"
	"io"
)

func printOutput(w io.Writer, stats counter.Stats, fl flags) error {
	if !fl.anySet() {
		_, err := fmt.Fprintf(
			w,
			"Lines: %d\nWords: %d\nBytes: %d\nRunes: %d\n",
			stats.Lines,
			stats.Words,
			stats.Bytes,
			stats.Runes,
		)

		return err
	}

	if fl.lines {
		if _, err := fmt.Fprintf(w, "Lines: %d\n", stats.Lines); err != nil {
			return err
		}
	}

	if fl.words {
		if _, err := fmt.Fprintf(w, "Words: %d\n", stats.Words); err != nil {
			return err
		}
	}

	if fl.bytes {
		if _, err := fmt.Fprintf(w, "Bytes: %d\n", stats.Bytes); err != nil {
			return err
		}
	}

	if fl.runes {
		if _, err := fmt.Fprintf(w, "Runes: %d\n", stats.Runes); err != nil {
			return err
		}
	}

	return nil
}

func printHelp(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  gowc [flags] <file>")
	fmt.Fprintln(w, "  cat <file> | gowc [flags]")
	fmt.Fprintln(w, "\nFlags:")
	fmt.Fprintln(w, "  -l    count lines")
	fmt.Fprintln(w, "  -w    count words")
	fmt.Fprintln(w, "  -b    count bytes")
	fmt.Fprintln(w, "  -r    count runes")
}
