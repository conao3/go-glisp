package repl

import (
	"errors"
	"fmt"
	"io"

	"github.com/conao3/go-glisp/evaluator"
	"github.com/conao3/go-glisp/reader"
	"github.com/conao3/go-glisp/types"
)

const PROMPT = "glisp> "

type Stage int

const (
	StageDefault Stage = iota
	StageReader
	StageEvaluator
)

// Run reads and prints expressions. Interactive sessions prompt and report
// Lisp errors to diagnostics before continuing; batch sessions return the
// first error without prompting.
func Run(in io.Reader, out, diagnostics io.Writer, stage Stage, interactive bool) error {
	r := reader.NewStream(in)
	env := types.NewEnvironment()

	for {
		if interactive {
			if _, err := fmt.Fprint(out, PROMPT); err != nil {
				return err
			}
		}
		expr, err := r.ReadExpr()
		if errors.Is(err, io.EOF) {
			return finish(out, interactive)
		}
		if err != nil {
			var syntaxErr *reader.SyntaxError
			if !interactive || !errors.As(err, &syntaxErr) {
				return err
			}
			if _, err := fmt.Fprintln(diagnostics, syntaxErr); err != nil {
				return err
			}
			if err := r.DiscardLine(); err != nil {
				if errors.Is(err, io.EOF) {
					return finish(out, interactive)
				}
				return err
			}
			continue
		}

		if stage != StageReader {
			expr, err = evaluator.EvalExpr(expr, env)
			if err != nil {
				if !interactive {
					return err
				}
				if _, err := fmt.Fprintln(diagnostics, err); err != nil {
					return err
				}
				continue
			}
		}
		if _, err := fmt.Fprintln(out, expr); err != nil {
			return err
		}
	}
}

func finish(out io.Writer, interactive bool) error {
	if interactive {
		_, err := fmt.Fprintln(out)
		return err
	}
	return nil
}

// Start runs an interactive session and writes both results and diagnostics
// to out.
func Start(in io.Reader, out io.Writer, stage Stage) {
	if err := Run(in, out, out, stage, true); err != nil {
		fmt.Fprintln(out, err)
	}
}
