package evaluator_test

import (
	"io"
	"strings"
	"testing"

	"github.com/conao3/go-glisp/evaluator"
	"github.com/conao3/go-glisp/reader"
	"github.com/conao3/go-glisp/types"
)

func TestEvalExpr(t *testing.T) {
	tests := []struct{ program, want string }{
		{"t", "t"},
		{"()", "nil"},
		{"(atom nil)", "t"},
		{"(atom '(a))", "nil"},
		{"(eq 'item2 'item2)", "t"},
		{"(eq 'a 'b)", "nil"},
		{"(eq 2 2)", "nil"},
		{"(car (cons 1 2))", "1"},
		{"(cdr (cons 1 2))", "2"},
		{"(cons 'a '(b c))", "(a b c)"},
		{"(car nil)", "nil"},
		{"(cdr ())", "nil"},
		{"(cond)", "nil"},
		{"(cond (nil missing) (t 42) (missing missing))", "42"},
		{"(cond (nil 1) (nil 2) (t 3))", "3"},
		{"(cond (nil 1) (() 2))", "nil"},
		{"(quote undefined)", "undefined"},
		{"((lambda () 23))", "23"},
		{"((lambda (a b) (cons a b)) 1 2)", "(1 . 2)"},
		{"(set 'x 5) ((lambda (x) ((lambda () x))) 7)", "7"},
		{"(set 'x 5) ((lambda (x y) y) 7 x)", "5"},
		{"(set 'x 5) ((lambda (x) x) 7) x", "5"},
		{"(set 'pair 10) (fset 'pair (lambda (a b) (cons a b))) (cons pair (pair 1 2))", "(10 1 . 2)"},
		{"(fset 'answer '(lambda () 42)) (answer)", "42"},
	}
	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			r := reader.New(tt.program)
			env := types.NewEnvironment()
			var value types.Expr
			for {
				expr, err := r.ReadExpr()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				value, err = evaluator.EvalExpr(expr, env)
				if err != nil {
					t.Fatal(err)
				}
			}
			if got := value.String(); got != tt.want {
				t.Fatalf("result = %s; want %s", got, tt.want)
			}
		})
	}
}

func TestEvalErrors(t *testing.T) {
	tests := []struct{ program, message string }{
		{"unknown", "undefined symbol: unknown"},
		{"(unknown)", "undefined function: unknown"},
		{"(atom)", "atom expects 1"},
		{"(quote a b)", "quote expects 1"},
		{"(cons 1 . 2)", "proper list"},
		{"(car 1)", "car expects a cons cell"},
		{"(cdr 1)", "cdr expects a cons cell"},
		{"(cond t)", "cond expects (test result) clauses"},
		{"(cond (t))", "cond expects (test result) clauses"},
		{"(lambda (a . b) a)", "parameters must form a proper list"},
		{"(lambda (1) 3)", "parameter 1 must be a bindable symbol"},
		{"(lambda (nil) 3)", "parameter 1 must be a bindable symbol"},
		{"(lambda () 1 2)", "lambda expects 2"},
		{"((lambda (x) x))", "lambda expects 1 argument(s), got 0"},
		{"((lambda () 1) (set 'x 2))", "lambda expects 0 argument(s), got 1"},
		{"((quote x))", "expected a lambda"},
		{"(1 2)", "expected a function"},
		{"(set 1 2)", "set expects a symbol"},
		{"(fset 1 2)", "fset expects a symbol"},
	}
	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			env := types.NewEnvironment()
			_, err := evaluator.EvalExpr(reader.New(tt.program).Read(), env)
			if err == nil || !strings.Contains(err.Error(), tt.message) {
				t.Fatalf("EvalExpr() error = %v; want %q", err, tt.message)
			}
			if _, exists := env.GetValue("x"); exists {
				t.Fatal("argument to invalid call unexpectedly ran")
			}
		})
	}
}

func TestEvalCompatibility(t *testing.T) {
	env := types.NewEnvironment()
	if got := evaluator.Eval(reader.New("(cons 1 2)").Read(), env).String(); got != "(1 . 2)" {
		t.Fatalf("Eval() = %q", got)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("Eval() did not panic for invalid input")
		}
	}()
	evaluator.Eval(reader.New("(car 1)").Read(), env)
}
