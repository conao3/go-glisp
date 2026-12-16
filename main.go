package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/conao3/go-glisp/repl"
)

func main() {
	info, err := os.Stdin.Stat()
	interactive := err == nil && info.Mode()&os.ModeCharDevice != 0
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, interactive))
}

func run(args []string, in io.Reader, out, diagnostics io.Writer, interactive bool) int {
	flags := flag.NewFlagSet("go-glisp", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	stageReader := flags.Bool("sr", false, "stop after reading and print each form")
	stageEvaluator := flags.Bool("se", false, "evaluate and print each result (default)")
	input := flags.String("i", "", "read from file; use - for stdin")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	stage := repl.StageDefault
	if *stageReader {
		stage = repl.StageReader
	} else if *stageEvaluator {
		stage = repl.StageEvaluator
	}

	if *input != "" && *input != "-" {
		file, err := os.Open(*input)
		if err != nil {
			fmt.Fprintf(diagnostics, "go-glisp: %v\n", err)
			return 1
		}
		defer file.Close()
		in = file
		interactive = false
	}

	if err := repl.Run(in, out, diagnostics, stage, interactive); err != nil {
		fmt.Fprintf(diagnostics, "go-glisp: %v\n", err)
		return 1
	}
	return 0
}
