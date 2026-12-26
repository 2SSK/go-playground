package main

import (
	"flag"
	"fmt"
	"gowc/internal/common"
	"gowc/internal/file"
	"gowc/internal/pipe"
	"os"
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

func run() error {
	fl := parseFlags()
	args := flag.Args()

	// Case 1: One or more files passed
	if len(args) > 0 {
		var total common.Stats
		var hadErr bool

		for _, path := range args {
			stats, err := file.ProcessFile(path)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
				hadErr = true
				continue
			}

			fmt.Printf("==> %s <==\n", path)
			printOutput(stats, fl)

			total.Lines += stats.Lines
			total.Words += stats.Words
			total.Bytes += stats.Bytes
			total.Runes += stats.Runes
		}

		if len(args) > 1 {
			fmt.Println("==> total <==")
			printOutput(total, fl)
		}

		if hadErr {
			return fmt.Errorf("one or more files failed")
		}
		return nil
	}

	// Case 2: Piped stdin
	if pipe.IsPiped() {
		stats, err := common.ProcessReader(os.Stdin)
		if err != nil {
			return err
		}
		printOutput(stats, fl)
		return nil
	}

	// Case 3. No args and no pipe
	help()
	return fmt.Errorf("no input provided")
}

func parseFlags() flags {
	var fl flags
	flag.Usage = help
	flag.BoolVar(&fl.lines, "l", false, "count lines")
	flag.BoolVar(&fl.words, "w", false, "count words")
	flag.BoolVar(&fl.bytes, "b", false, "count bytes")
	flag.BoolVar(&fl.runes, "r", false, "count runes")
	flag.Parse()
	return fl
}

func printOutput(stats common.Stats, fl flags) {
	if !fl.anySet() {
		fmt.Printf("Lines: %d\nWords: %d\nBytes: %d\nRunes: %d\n", stats.Lines, stats.Words, stats.Bytes, stats.Runes)
		return
	}
	if fl.lines {
		fmt.Printf("Lines: %d\n", stats.Lines)
	}
	if fl.words {
		fmt.Printf("Words: %d\n", stats.Words)
	}
	if fl.bytes {
		fmt.Printf("Bytes: %d\n", stats.Bytes)
	}
	if fl.runes {
		fmt.Printf("Runes: %d\n", stats.Runes)
	}
}

func help() {
	fmt.Println("Usage:")
	fmt.Println("  app [flags] <file>")
	fmt.Println("  cat <file> | app [flags]")
	fmt.Println("\nFlags:")
	flag.PrintDefaults()
}
