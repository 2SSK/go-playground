package app

import (
	"errors"
	"flag"
	"fmt"
	"gowc/internal/counter"
	"gowc/internal/input"
	"io"
	"os"
)

type App struct {
	Stdin    io.Reader
	Stdout   io.Writer
	Stderr   io.Writer
	IsPiped  func() bool
	OpenFile func(string) (io.ReadCloser, error)
}

func New() *App {
	return &App{
		Stdin:   os.Stdin,
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
		IsPiped: input.IsPiped,
		OpenFile: func(path string) (io.ReadCloser, error) {
			return input.Open(path)
		},
	}
}

func (a *App) Run(args []string) error {
	fl, files, err := parseFlags(args, a.Stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}

		return err
	}

	// File input takes priority when paths are provided.
	if len(files) > 0 {
		return a.runFiles(files, fl)
	}

	if a.IsPiped() {
		stats, err := counter.ProcessReader(a.Stdin)
		if err != nil {
			return fmt.Errorf("read stdin: %w", err)
		}

		return printOutput(a.Stdout, stats, fl)
	}

	printHelp(a.Stderr)

	return errors.New("no input provided")
}

func (a *App) runFiles(files []string, fl flags) error {
	var total counter.Stats
	var hadErr bool

	for _, path := range files {
		stats, err := a.processFile(path)
		if err != nil {
			fmt.Fprintf(a.Stderr, "%s: %v\n", path, err)
			hadErr = true
			continue
		}

		fmt.Fprintf(a.Stdout, "==> %s <==\n", path)

		if err := printOutput(a.Stdout, stats, fl); err != nil {
			return err
		}

		total.Lines += stats.Lines
		total.Words += stats.Words
		total.Bytes += stats.Bytes
		total.Runes += stats.Runes
	}

	if len(files) > 1 {
		fmt.Fprintln(a.Stdout, "==> total <==")

		if err := printOutput(a.Stdout, total, fl); err != nil {
			return err
		}
	}

	if hadErr {
		return errors.New("one or more files failed")
	}

	return nil
}

func (a *App) processFile(path string) (counter.Stats, error) {
	file, err := a.OpenFile(path)
	if err != nil {
		return counter.Stats{}, err
	}

	defer file.Close()

	return counter.ProcessReader(file)
}
