package reader_test

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/conao3/go-glisp/reader"
)

func TestReadExpr(t *testing.T) {
	tests := []struct{ input, want string }{
		{"(  )", "nil"},
		{"(a b c)", "(a b c)"},
		{"(a . b)", "(a . b)"},
		{"(a b . c)", "(a b . c)"},
		{"(a .(b c))", "(a b c)"},
		{"(a . nil)", "(a)"},
		{"(a .. .b b. ...)", "(a .. .b b. ...)"},
		{"(x1 1x -item2 +thing3 -20 +30 001 - +)", "(x1 1x -item2 +thing3 -20 30 1 - +)"},
		{"'alpha", "(quote alpha)"},
		{"''(x . y)", "(quote (quote (x . y)))"},
		{"; leading\r\n(a ; inside\r\n b . ; before tail\n c ; after tail\n)", "(a b . c)"},
		{"'; quoted form can follow a comment\n (a b)", "(quote (a b))"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			r := reader.NewStream(iotest.OneByteReader(strings.NewReader(tt.input)))
			got, err := r.ReadExpr()
			if err != nil || got.String() != tt.want {
				t.Fatalf("ReadExpr(%q) = %v, %v; want %s", tt.input, got, err, tt.want)
			}
			if _, err := r.ReadExpr(); !errors.Is(err, io.EOF) {
				t.Fatalf("after expression: got %v, want EOF", err)
			}
		})
	}
}

func TestMultipleExpressions(t *testing.T) {
	r := reader.New(" ; comment\nfirst (second\n third)'fourth ; trailer")
	for _, want := range []string{"first", "(second third)", "(quote fourth)"} {
		value, err := r.ReadExpr()
		if err != nil || value.String() != want {
			t.Fatalf("ReadExpr() = %v, %v; want %s", value, err, want)
		}
	}
	if _, err := r.ReadExpr(); !errors.Is(err, io.EOF) {
		t.Fatalf("after trailer: got %v, want EOF", err)
	}
}

func TestInvalidForms(t *testing.T) {
	tests := []struct{ input, message string }{
		{"(. a)", "before '.'"},
		{"(a .)", "after '.'"},
		{"(a . .)", "after '.'"},
		{"(a .", "after '.'"},
		{"(a . b c)", "after dotted tail"},
		{"(a . b", "after dotted tail"},
		{"(a", "before end of input"},
		{"(", "before end of input"},
		{"'", "after quote"},
		{")", "unexpected ')'"},
		{"\x00", "unsupported input"},
		{"999999999999999999999999999999", "integer out of range"},
		{strings.Repeat("(", 5000), "nesting is too deep"},
	}
	for _, tt := range tests {
		t.Run(tt.message, func(t *testing.T) {
			_, err := reader.New(tt.input).ReadExpr()
			var syntaxErr *reader.SyntaxError
			if !errors.As(err, &syntaxErr) || !strings.Contains(syntaxErr.Message, tt.message) {
				t.Fatalf("ReadExpr() error = %v; want syntax error containing %q", err, tt.message)
			}
		})
	}
}

func TestErrorLocationAndRecovery(t *testing.T) {
	r := reader.New("; first line\n  ) unread\n(a . b extra)\nnext")
	for _, loc := range [][2]int{{2, 3}, {3, 8}} {
		_, err := r.ReadExpr()
		var syntaxErr *reader.SyntaxError
		if !errors.As(err, &syntaxErr) || syntaxErr.Line != loc[0] || syntaxErr.Column != loc[1] {
			t.Fatalf("error = %v; want line %d, column %d", err, loc[0], loc[1])
		}
		if err := r.DiscardLine(); err != nil {
			t.Fatal(err)
		}
	}
	next, err := r.ReadExpr()
	if err != nil || next.String() != "next" {
		t.Fatalf("ReadExpr() after recovery = %v, %v", next, err)
	}
}

func TestReadCompatibility(t *testing.T) {
	r := reader.New("() 42")
	if got := r.Read().String(); got != "nil" {
		t.Fatalf("Read() = %q", got)
	}
	if got := r.Read().String(); got != "42" {
		t.Fatalf("Read() = %q", got)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("Read() did not panic at EOF")
		}
	}()
	r.Read()
}

func TestReaderPropagatesDottedTailIOFailure(t *testing.T) {
	want := errors.New("input interrupted")
	in := io.MultiReader(strings.NewReader("(a ."), iotest.ErrReader(want))
	if _, err := reader.NewStream(in).ReadExpr(); !errors.Is(err, want) {
		t.Fatalf("ReadExpr() error = %v; want %v", err, want)
	}
}
