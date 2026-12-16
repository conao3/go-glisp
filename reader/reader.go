package reader

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/conao3/go-glisp/types"
)

// SyntaxError describes malformed input at a 1-based line and byte column.
type SyntaxError struct {
	Line, Column int
	Message      string
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("line %d, column %d: %s", e.Line, e.Column, e.Message)
}

type Reader struct {
	input        *bufio.Reader
	line, column int
}

func New(input string) *Reader {
	return NewStream(strings.NewReader(input))
}

// NewStream reads expressions incrementally from input.
func NewStream(input io.Reader) *Reader {
	return &Reader{input: bufio.NewReader(input), line: 1, column: 1}
}

func (r *Reader) peek() (byte, error) {
	b, err := r.input.Peek(1)
	if err != nil {
		return 0, err
	}
	return b[0], nil
}

// advance consumes a byte already obtained with peek.
func (r *Reader) advance(chr byte) {
	r.input.Discard(1)
	if chr == '\n' {
		r.line++
		r.column = 1
	} else {
		r.column++
	}
}

func (r *Reader) syntax(message string) *SyntaxError {
	return &SyntaxError{Line: r.line, Column: r.column, Message: message}
}

// DiscardLine skips the rest of the current line after malformed input.
func (r *Reader) DiscardLine() error {
	for {
		chr, err := r.peek()
		if err != nil {
			return err
		}
		r.advance(chr)
		if chr == '\n' {
			return nil
		}
	}
}

func (r *Reader) skipTrivia() (byte, error) {
	for {
		chr, err := r.peek()
		if err != nil {
			return 0, err
		}
		switch {
		case GetSyntaxType(chr) == Whitespace:
			r.advance(chr)
		case chr == ';':
			if err := r.DiscardLine(); err != nil {
				return 0, err
			}
		default:
			return chr, nil
		}
	}
}

func (r *Reader) standaloneDot() (bool, error) {
	b, err := r.input.Peek(2)
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	// A final dot can have no following byte.
	return len(b) == 1 || GetSyntaxType(b[1]) != Constituent, nil
}

func (r *Reader) readDottedTail(depth int) (types.Expr, error) {
	r.advance('.')
	chr, err := r.skipTrivia()
	switch {
	case errors.Is(err, io.EOF) || (err == nil && chr == ')'):
		return nil, r.syntax("expected an expression after '.'")
	case err != nil:
		return nil, err
	case chr == '.':
		dot, err := r.standaloneDot()
		if err != nil {
			return nil, err
		}
		if dot {
			return nil, r.syntax("expected an expression after '.'")
		}
	}
	cdr, err := r.readCurrent(chr, depth)
	if err != nil {
		return nil, err
	}
	chr, err = r.skipTrivia()
	if errors.Is(err, io.EOF) || (err == nil && chr != ')') {
		return nil, r.syntax("expected ')' after dotted tail")
	}
	if err != nil {
		return nil, err
	}
	r.advance(chr)
	return cdr, nil
}

func (r *Reader) readList(depth int) (types.Expr, error) {
	var head, tail *types.Cons
	for {
		chr, err := r.skipTrivia()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil, r.syntax("expected ')' before end of input")
			}
			return nil, err
		}
		if chr == ')' {
			r.advance(chr)
			if head == nil {
				return &types.NIL, nil
			}
			return head, nil
		}
		if chr == '.' {
			dot, err := r.standaloneDot()
			if err != nil {
				return nil, err
			}
			if dot {
				if tail == nil {
					return nil, r.syntax("a dotted list needs an element before '.'")
				}
				cdr, err := r.readDottedTail(depth)
				if err != nil {
					return nil, err
				}
				tail.Cdr = cdr
				return head, nil
			}
		}

		expr, err := r.readCurrent(chr, depth)
		if err != nil {
			return nil, err
		}
		cell := &types.Cons{Car: expr, Cdr: &types.NIL}
		if tail == nil {
			head = cell
		} else {
			tail.Cdr = cell
		}
		tail = cell
	}
}

func isInteger(name string) bool {
	if name[0] == '+' || name[0] == '-' {
		name = name[1:]
	}
	if name == "" {
		return false
	}
	for i := range len(name) {
		if name[i] < '0' || name[i] > '9' {
			return false
		}
	}
	return true
}

func (r *Reader) readSymbol() (types.Expr, error) {
	line, column := r.line, r.column
	var token strings.Builder
	for {
		chr, err := r.peek()
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		if err != nil || GetSyntaxType(chr) != Constituent {
			break
		}
		token.WriteByte(chr)
		r.advance(chr)
	}
	name := token.String()
	switch {
	case name == "t":
		return &types.T, nil
	case name == "nil":
		return &types.NIL, nil
	case isInteger(name):
		num, err := strconv.Atoi(name)
		if err != nil {
			return nil, &SyntaxError{Line: line, Column: column, Message: "integer out of range"}
		}
		return &types.Int{Value: num}, nil
	default:
		return &types.Symbol{Name: name}, nil
	}
}

func (r *Reader) readCurrent(chr byte, depth int) (types.Expr, error) {
	const maxNesting = 4096
	if depth >= maxNesting {
		return nil, r.syntax("expression nesting is too deep")
	}
	switch chr {
	case '(':
		r.advance(chr)
		return r.readList(depth + 1)
	case ')':
		return nil, r.syntax("unexpected ')'")
	case '\'':
		r.advance(chr)
		chr, err := r.skipTrivia()
		if errors.Is(err, io.EOF) {
			return nil, r.syntax("expected an expression after quote")
		}
		if err != nil {
			return nil, err
		}
		expr, err := r.readCurrent(chr, depth+1)
		if err != nil {
			return nil, err
		}
		return &types.Cons{
			Car: &types.Symbol{Name: "quote"},
			Cdr: &types.Cons{Car: expr, Cdr: &types.NIL},
		}, nil
	default:
		if GetSyntaxType(chr) == Constituent {
			return r.readSymbol()
		}
		return nil, r.syntax(fmt.Sprintf("unsupported input byte %q", chr))
	}
}

// ReadExpr reads the next expression. It returns io.EOF only when there are
// no more expressions; an unfinished list or quote is a syntax error.
func (r *Reader) ReadExpr() (types.Expr, error) {
	chr, err := r.skipTrivia()
	if err != nil {
		return nil, err
	}
	return r.readCurrent(chr, 0)
}

// Read reads the next expression and panics on errors, including EOF.
func (r *Reader) Read() types.Expr {
	expr, err := r.ReadExpr()
	if err != nil {
		panic(err.Error())
	}
	return expr
}
