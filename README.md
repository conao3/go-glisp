<p align="center"><img src="docs/assets/banner.png" alt="go-glisp: A small Lisp interpreter written in Go with an interactive REPL" width="880"></p>
<p align="center"><strong>A small Lisp interpreter written in Go with an interactive REPL</strong></p>
<p align="center"><a href="https://github.com/conao3/go-glisp/stargazers"><img src="https://img.shields.io/github/stars/conao3/go-glisp?style=flat" alt="GitHub stars"></a></p>
<p align="center"><a href="#installation">Installation</a> | <a href="#usage">Usage</a> | <a href="#examples">Examples</a> | <a href="#license">License</a></p>
<h1>go-glisp</h1>

A Lisp interpreter written in Go. This project implements core Lisp primitives including lambda expressions, list operations, and a REPL for interactive evaluation.

## Features

- S-expression parser with dotted pairs, semicolon comments, and quote shorthand
- Core Lisp primitives: `atom`, `eq`, `car`, `cdr`, `cons`, `cond`, `quote`
- Named and anonymous functions with local parameter bindings
- Variable and function bindings via `set` and `fset`
- Interactive REPL, script input, and a reader-only mode

## Installation

Building from source requires Go 1.26 or later. The interpreter uses only the Go standard library.

```bash
go install github.com/conao3/go-glisp@latest
```

Or build from source:

```bash
git clone https://github.com/conao3/go-glisp.git
cd go-glisp
go build
```

## Usage

Start the REPL:

```bash
go-glisp
```

Run with a file:

```bash
go-glisp -i script.lisp
```

Use `-i -` (or omit `-i`) to read from standard input. Files and pipes print one result per form without prompts. A malformed form or evaluation error stops a script with a diagnostic on standard error and a nonzero exit status. In an interactive session, you can continue after an error.

### Command-line Options

| Flag | Description |
|------|-------------|
| `-i <file>` | Read from a file; use `-i -` for stdin |
| `-sr` | Print parsed forms without evaluating them |
| `-se` | Evaluate forms and print their results (the default) |

## Examples

```lisp
glisp> (cons 1 2)
(1 . 2)

glisp> (car (cons 1 2))
1

glisp> (cdr (cons 1 2))
2

glisp> (set 'x 10)
10

glisp> ((lambda (a b) (cons a b)) 1 2)
(1 . 2)
```

### Defining Functions

```lisp
glisp> (fset 'pair (lambda (a b) (cons a b)))
(lambda (a b) (cons a b))

glisp> (pair 1 2)
(1 . 2)
```

Lambdas take a list of parameter names (which can be empty) and one body expression.
Arguments are evaluated in the caller's environment before the body runs.
The body sees its local parameters and can look up other names in the calling environment; lambdas do not capture lexical closures.

### A script with comments and multiple forms

```lisp
; Quotes are shorthand for (quote ...).
(set 'data '(left . right))
(car data) (cdr data) ; Two expressions on the same line.
(cons
  'first
  '(second third))
```

This prints:

```text
(left . right)
left
right
(first second third)
```

## Built-in Functions

| Function | Description |
|----------|-------------|
| `atom` | Returns `t` if the argument is an atom, `nil` otherwise |
| `eq` | Returns `t` if both arguments evaluate to symbols with the same name |
| `car` | Returns the first element of a cons cell, or `nil` for `nil` |
| `cdr` | Returns the tail of a cons cell, or `nil` for `nil` |
| `cons` | Constructs a new cons cell |
| `cond` | Evaluates `(test result)` clauses in order and returns the first result with a non-`nil` test, or `nil` if none match |
| `quote` | Returns its argument unevaluated |
| `lambda` | Creates an anonymous function |
| `set` | Binds a value to a symbol |
| `fset` | Binds a function to a symbol |

## Project Structure

```
go-glisp/
├── main.go           # Entry point and CLI handling
├── reader/           # S-expression parser
├── evaluator/        # Expression evaluator
├── repl/             # Read-Eval-Print loop
└── types/            # Core data types (Int, Symbol, Cons, Environment)
```

## Checks

```bash
go test ./...
go vet ./...
```

## License

[Apache License 2.0](LICENSE)
