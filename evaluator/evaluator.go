package evaluator

import (
	"fmt"

	"github.com/conao3/go-glisp/types"
)

type builtinFunc func(args []types.Expr, env *types.Environment) (types.Expr, error)

type builtinSpec struct {
	arity int // -1 means variadic.
	call  builtinFunc
}

var builtin map[string]builtinSpec

func init() {
	builtin = map[string]builtinSpec{
		"atom":   {1, doAtom},
		"eq":     {2, doEq},
		"car":    {1, doCar},
		"cdr":    {1, doCdr},
		"cons":   {2, doCons},
		"cond":   {-1, doCond},
		"quote":  {1, doQuote},
		"lambda": {2, doLambda},
		"set":    {2, doSet},
		"fset":   {2, doFset},
	}
}

func listElements(expr types.Expr) ([]types.Expr, bool) {
	var elements []types.Expr
	for expr != &types.NIL {
		cell, ok := expr.(*types.Cons)
		if !ok || cell == nil {
			return nil, false
		}
		elements = append(elements, cell.Car)
		expr = cell.Cdr
	}
	return elements, true
}

func lambdaParams(expr types.Expr) ([]*types.Symbol, error) {
	params, ok := listElements(expr)
	if !ok {
		return nil, fmt.Errorf("lambda parameters must form a proper list")
	}
	symbols := make([]*types.Symbol, len(params))
	for i, param := range params {
		sym, ok := param.(*types.Symbol)
		if !ok || sym == nil || sym == &types.NIL || sym == &types.T {
			return nil, fmt.Errorf("lambda parameter %d must be a bindable symbol", i+1)
		}
		symbols[i] = sym
	}
	return symbols, nil
}

func applyLambda(fn types.Expr, args []types.Expr, env *types.Environment) (types.Expr, error) {
	form, ok := listElements(fn)
	if !ok || len(form) != 3 {
		return nil, fmt.Errorf("expected a lambda with a parameter list and one body expression")
	}
	op, ok := form[0].(*types.Symbol)
	if !ok || op == nil || op.Name != "lambda" {
		return nil, fmt.Errorf("expected a lambda in function position")
	}
	params, err := lambdaParams(form[1])
	if err != nil {
		return nil, err
	}
	if len(params) != len(args) {
		return nil, fmt.Errorf("lambda expects %d argument(s), got %d", len(params), len(args))
	}
	extended := types.NewEnclosedEnvironment(env)
	for i, param := range params {
		arg, err := EvalExpr(args[i], env)
		if err != nil {
			return nil, err
		}
		extended.SetValue(param.Name, arg)
	}
	return EvalExpr(form[2], extended)
}

// EvalExpr evaluates expr in env, reporting malformed forms as errors.
func EvalExpr(expr types.Expr, env *types.Environment) (types.Expr, error) {
	switch expr := expr.(type) {
	case *types.Symbol:
		if expr == &types.T || expr == &types.NIL {
			return expr, nil
		}
		if value, ok := env.GetValue(expr.Name); ok {
			return value, nil
		}
		return nil, fmt.Errorf("undefined symbol: %s", expr.Name)
	case types.Atom:
		return expr, nil
	case *types.Cons:
		args, ok := listElements(expr.Cdr)
		if !ok {
			return nil, fmt.Errorf("function arguments must form a proper list")
		}
		switch op := expr.Car.(type) {
		case *types.Symbol:
			if fn, ok := env.GetFunction(op.Name); ok {
				return applyLambda(fn, args, env)
			}
			if spec, ok := builtin[op.Name]; ok {
				if spec.arity >= 0 && len(args) != spec.arity {
					return nil, fmt.Errorf("%s expects %d argument(s), got %d", op.Name, spec.arity, len(args))
				}
				return spec.call(args, env)
			}
			return nil, fmt.Errorf("undefined function: %s", op.Name)
		case *types.Cons:
			return applyLambda(op, args, env)
		default:
			return nil, fmt.Errorf("expected a function name or lambda in function position")
		}
	default:
		return nil, fmt.Errorf("invalid expression")
	}
}

// Eval evaluates expr in env and panics on errors.
func Eval(expr types.Expr, env *types.Environment) types.Expr {
	value, err := EvalExpr(expr, env)
	if err != nil {
		panic(err.Error())
	}
	return value
}
