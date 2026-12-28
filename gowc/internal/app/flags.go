package app

import (
	"flag"
	"io"
)

type flags struct {
	lines bool
	words bool
	bytes bool
	runes bool
}

func (f flags) anySet() bool {
	return f.lines || f.words || f.bytes || f.runes
}

func parseFlags(args []string, stderr io.Writer) (flags, []string, error) {
	var fl flags

	fs := flag.NewFlagSet("gowc", flag.ContinueOnError)
	fs.SetOutput(stderr)

	fs.BoolVar(&fl.lines, "l", false, "count lines")
	fs.BoolVar(&fl.words, "w", false, "count words")
	fs.BoolVar(&fl.bytes, "b", false, "count bytes")
	fs.BoolVar(&fl.runes, "r", false, "count runes")

	if err := fs.Parse(args); err != nil {
		return flags{}, nil, err
	}

	return fl, fs.Args(), nil
}
