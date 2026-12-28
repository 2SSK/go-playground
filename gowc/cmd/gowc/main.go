package main

import (
	"fmt"
	"gowc/internal/app"
	"os"
)

func main() {
	application := app.New()

	if err := application.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
