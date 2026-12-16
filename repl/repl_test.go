package repl_test

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/conao3/go-glisp/repl"
)

func TestBatchStages(t *testing.T) {
	for _, tc := range []struct {
		stage repl.Stage
		input string
		want  string
	}{
		{repl.StageDefault, "(set 'x 7)\n;; comment\n(cons\n x 2) x", "7\n(7 . 2)\n7\n"},
		{repl.StageEvaluator, "(cons 1 2)\n", "(1 . 2)\n"},
		{repl.StageReader, "unknown (car 1) '(a . b)", "unknown\n(car 1)\n(quote (a . b))\n"},
		{repl.StageDefault, "\n; empty\n", ""},
	} {
		var out, diagnostics bytes.Buffer
		err := repl.Run(strings.NewReader(tc.input), &out, &diagnostics, tc.stage, false)
		if err != nil || out.String() != tc.want || diagnostics.Len() != 0 {
			t.Errorf("stage %d: out = %q; diagnostics = %q; err = %v; want %q", tc.stage, &out, &diagnostics, err, tc.want)
		}
	}
}

func TestBatchStopsOnError(t *testing.T) {
	for _, tc := range []struct {
		input, want string
	}{
		{"1 (car 2) 3", "car expects"},
		{"1 ) 3", "unexpected ')'"},
		{"1 (2", "before end of input"},
	} {
		var out bytes.Buffer
		err := repl.Run(strings.NewReader(tc.input), &out, io.Discard, repl.StageDefault, false)
		if err == nil || !strings.Contains(err.Error(), tc.want) || out.String() != "1\n" {
			t.Errorf("out = %q; err = %v; want first result and error containing %q", &out, err, tc.want)
		}
	}
}

func TestInteractiveRecovery(t *testing.T) {
	var out, diagnostics bytes.Buffer
	in := strings.NewReader(") ignored\n(car 2) 3\n")
	err := repl.Run(in, &out, &diagnostics, repl.StageDefault, true)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "glisp> glisp> glisp> 3\nglisp> \n"; got != want {
		t.Errorf("out = %q; want %q", got, want)
	}
	if got, want := diagnostics.String(), "line 1, column 1: unexpected ')'\ncar expects a cons cell or nil\n"; got != want {
		t.Errorf("diagnostics = %q; want %q", got, want)
	}
}

func TestStartUsesOutputWriter(t *testing.T) {
	var out bytes.Buffer
	repl.Start(strings.NewReader("(cons 1 2)\n"), &out, repl.StageEvaluator)
	if got, want := out.String(), "glisp> (1 . 2)\nglisp> \n"; got != want {
		t.Fatalf("out = %q; want %q", got, want)
	}
}

func TestLargeInput(t *testing.T) {
	symbol := strings.Repeat("s", 80_000)
	var out bytes.Buffer
	err := repl.Run(strings.NewReader(symbol), &out, io.Discard, repl.StageReader, false)
	if err != nil || out.String() != symbol+"\n" {
		t.Fatalf("large input: got %d bytes, error %v; want %d bytes", out.Len(), err, len(symbol)+1)
	}
}

func TestReadError(t *testing.T) {
	inputErr := errors.New("read did not complete")
	err := repl.Run(iotest.ErrReader(inputErr), io.Discard, io.Discard, repl.StageDefault, true)
	if !errors.Is(err, inputErr) {
		t.Fatalf("error = %v; want %v", err, inputErr)
	}
}
