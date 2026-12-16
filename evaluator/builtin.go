package evaluator

import (
	"fmt"

	"github.com/conao3/go-glisp/types"
)

func truth(ok bool) types.Expr {
	if ok {
		return &types.T
	}
	return &types.NIL
}

func doAtom(args []types.Expr, env *types.Environment) (types.Expr, error) {
	value, err := EvalExpr(args[0], env)
	if err != nil {
		return nil, err
	}
	_, ok := value.(types.Atom)
	return truth(ok), nil
}

func doEq(args []types.Expr, env *types.Environment) (types.Expr, error) {
	lhs, err := EvalExpr(args[0], env)
	if err != nil {
		return nil, err
	}
	rhs, err := EvalExpr(args[1], env)
	if err != nil {
		return nil, err
	}
	left, leftOK := lhs.(*types.Symbol)
	right, rightOK := rhs.(*types.Symbol)
	return truth(leftOK && rightOK && left.Name == right.Name), nil
}

func doCar(args []types.Expr, env *types.Environment) (types.Expr, error) {
	value, err := EvalExpr(args[0], env)
	if err != nil {
		return nil, err
	}
	if value == &types.NIL {
		return value, nil
	}
	if cell, ok := value.(*types.Cons); ok {
		return cell.Car, nil
	}
	return nil, fmt.Errorf("car expects a cons cell or nil")
}

func doCdr(args []types.Expr, env *types.Environment) (types.Expr, error) {
	value, err := EvalExpr(args[0], env)
	if err != nil {
		return nil, err
	}
	if value == &types.NIL {
		return value, nil
	}
	if cell, ok := value.(*types.Cons); ok {
		return cell.Cdr, nil
	}
	return nil, fmt.Errorf("cdr expects a cons cell or nil")
}

func doCons(args []types.Expr, env *types.Environment) (types.Expr, error) {
	car, err := EvalExpr(args[0], env)
	if err != nil {
		return nil, err
	}
	cdr, err := EvalExpr(args[1], env)
	if err != nil {
		return nil, err
	}
	return &types.Cons{Car: car, Cdr: cdr}, nil
}

func doCond(args []types.Expr, env *types.Environment) (types.Expr, error) {
	for _, arg := range args {
		clause, ok := listElements(arg)
		if !ok || len(clause) != 2 {
			return nil, fmt.Errorf("cond expects (test result) clauses")
		}
		value, err := EvalExpr(clause[0], env)
		if err != nil {
			return nil, err
		}
		if value != &types.NIL {
			return EvalExpr(clause[1], env)
		}
	}
	return &types.NIL, nil
}

func doQuote(args []types.Expr, _ *types.Environment) (types.Expr, error) {
	return args[0], nil
}

func doLambda(args []types.Expr, _ *types.Environment) (types.Expr, error) {
	if _, err := lambdaParams(args[0]); err != nil {
		return nil, err
	}
	return &types.Cons{
		Car: &types.Symbol{Name: "lambda"},
		Cdr: &types.Cons{
			Car: args[0],
			Cdr: &types.Cons{Car: args[1], Cdr: &types.NIL},
		},
	}, nil
}

func bind(args []types.Expr, env *types.Environment, name string, assign func(string, types.Expr) types.Expr) (types.Expr, error) {
	target, err := EvalExpr(args[0], env)
	if err != nil {
		return nil, err
	}
	sym, ok := target.(*types.Symbol)
	if !ok || sym == nil {
		return nil, fmt.Errorf("%s expects a symbol", name)
	}
	value, err := EvalExpr(args[1], env)
	if err != nil {
		return nil, err
	}
	return assign(sym.Name, value), nil
}

func doSet(args []types.Expr, env *types.Environment) (types.Expr, error) {
	return bind(args, env, "set", env.SetValue)
}

func doFset(args []types.Expr, env *types.Environment) (types.Expr, error) {
	return bind(args, env, "fset", env.SetFunction)
}
