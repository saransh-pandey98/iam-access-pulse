/*
 * Copyright (c) 2018 Nutanix Inc. All rights reserved.
 *
 * Author: ranjan@nutanix.com
 *
 * FIQL parser
 *
 * FIQL spec - https://tools.ietf.org/html/draft-nottingham-atompub-fiql-00
 *
 * Usage: Define boolean expressions.
 *
 * Operators:
 *   LPAREN   = "[(]"
 *   RPAREN   = "[)]"
 *   AND      = ";"
 *   OR       = ","
 *   EQ       = "=="
 *   GE       = "=ge="
 *   GT       = "=gt="
 *   LE       = "=le="
 *   LT       = "=lt="
 *   NE       = "!="
 *   CONTAINS = "=cs="
 *   IN       = "=in="
 * Operator precedence:
 *   LPAREN , RPAREN > AND > OR
 * E.g.
 *   foo=ge=10;bar!=test
 *   genertes the following parse tree
 *   OP AND (off:9) ,
 *       l:(CONSTRAINT (foo, GE, 10) (off:0) ,
 *           l:(<nil>),
 *           r:(<nil>)
 *         ),
 *       r:(CONSTRAINT (bar, NE, test) (off:10) ,
 *           l:(<nil>),
 *           r:(<nil>)
 *         )
 * Algorithm
 *   Parser uses a modified shunting yard algorithm, with support for parantheses.
 *
 */

package fiql

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"regexp"
)

var (
	tokenOperatorHandlerMap = map[string]func(*FiqlParser, *LexerNode) error{
		OR:     orHandler,
		AND:    andHandler,
		LPAREN: lparenHandler,
		RPAREN: rparenHandler,
	}
)

// Creates a new FIQL Parser object
//
func NewFiqlParser() *FiqlParser {
	var regexes = map[string]*regexp.Regexp{}

	for token, pattern := range tokenToCharSeqMap {
		regexes[token] = regexp.MustCompile(pattern)
	}
	return &FiqlParser{
		&stack{nil, "Lexer stack"},
		&stack{nil, "Operator stack"},
		&stack{nil, "Operand stack"},
		regexes,
		new(ASTNode),
	}
}

// Handler for processing the operator stack
// Handle the and operator

func andHandler(f *FiqlParser, n *LexerNode) error {
	// Keep popping till we are empty or find a lparen or an OR
	// then push
	for f.operatorS.Len() > 0 {
		v := f.operatorS.Peek().(*LexerNode)
		if v.T == OPERATOR && v.V == LPAREN || v.V == OR {
			break
		} else {
			v = f.operatorS.Pop().(*LexerNode)
			binaryOperatorAstHandler(f, v)
		}
	}
	f.operatorS.Push(n)
	return nil
}

// Handle the or operator
func orHandler(f *FiqlParser, n *LexerNode) error {
	// Keep popping till we are empty or find a lparen or an OR
	// then push
	for f.operatorS.Len() > 0 {
		v := f.operatorS.Peek().(*LexerNode)
		if v.T == OPERATOR && v.V == LPAREN {
			break
		} else {
			v = f.operatorS.Pop().(*LexerNode)
			binaryOperatorAstHandler(f, v)
		}
	}
	f.operatorS.Push(n)
	return nil
}

// Handle the Left parenthesis
func lparenHandler(f *FiqlParser, n *LexerNode) error {
	f.operatorS.Push(n)

	return nil
}

// Handle the Right parenthesis
func rparenHandler(f *FiqlParser, n *LexerNode) error {
	var lparenFound = false
	if f.operatorS.Len() > 0 {
		for f.operatorS.Len() > 0 {
			v := (f.operatorS.Pop()).(*LexerNode)
			if v.V == LPAREN {
				lparenFound = true
				break
			} else {
				binaryOperatorAstHandler(f, v)
			}
		}
	}

	if lparenFound {
		return nil
	} else {
		return fmt.Errorf("Missing matching ( for token at %d", n.Offset)
	}
}

// Handlers for processing the operand stack
// We only need 1 for now due to all the operators being binary

func binaryOperatorAstHandler(f *FiqlParser, n *LexerNode) error {
	var operand1, operand2 *ASTNode
	if operand1 = f.operandS.Pop().(*ASTNode); operand1 == nil {
		return fmt.Errorf("binaryOpAstHandler: operand 1 missing")
	}
	if operand2 = f.operandS.Pop().(*ASTNode); operand2 == nil {
		return fmt.Errorf("binaryOpAstHandler: operand 2 missing")
	}
	f.operandS.Push(&ASTNode{*n, operand2, operand1})

	return nil
}

// Find the matching regex from the Left for the next token
//
func (f *FiqlParser) MatchingRegex(s string) (string, string, bool) {
	for token, pattern := range f.regexes {
		if loc := pattern.FindStringIndex(s); loc != nil && loc[0] == 0 {
			return token, s[loc[0]:loc[1]], true
		}
	}

	return "", "", false
}

// Processes the token when it encounters operators AND/OR
//
func (f *FiqlParser) CreateConstraint() error {
	history := f.LS.Len()
	if history <= 0 {
		// Something went wrong with parsing
		return fmt.Errorf("CreateConstraint called but history is empty")
	} else {
		// Two cases, we have a contraint with just the Selector or with Selector, comparator, arg
		if v, ok := (f.LS.Peek()).(*LexerNode); ok {
			switch v.T {
			case SELECTOR:
				f.LS.Pop()
				f.LS.Push(&LexerNode{CONSTRAINT, &Constraint{
					v.V, nil, nil}, v.Offset})
			case ARGUMENT:
				if history < 3 {
					return fmt.Errorf("CreateConstraint called: history < 3")
				} else {
					f.LS.Pop()
					comparison := (f.LS.Pop()).(*LexerNode)
					selector := (f.LS.Pop()).(*LexerNode)

					f.LS.Push(&LexerNode{CONSTRAINT, &Constraint{
						selector.V, comparison.V, v.V},
						selector.Offset})
				}
			}
		}
	}
	return nil
}

// Uses a stack to create the token sequence as we scan Left to Right
// The stack has a PeekAt interface so we can iterate later to construct
// the AST
func (f *FiqlParser) ProcessToken(token string, value string, offset int) error {
	logrus.Debug(token, value)
	switch token {
	case LPAREN:
		f.LS.Push(&LexerNode{OPERATOR, token, offset})
	case RPAREN:
		if err := f.CreateConstraint(); err != nil {
			return err
		}
		f.LS.Push(&LexerNode{OPERATOR, token, offset})
	case OR, AND:
		if f.LS.Peek().(*LexerNode).T != OPERATOR {
			if err := f.CreateConstraint(); err != nil {
				return err
			}
		}
		f.LS.Push(&LexerNode{OPERATOR, token, offset})
	case LE, LT, GT, GE, NE, CONTAINS, IN, EQ:
		f.LS.Push(&LexerNode{COMPARISON, token, offset})
	case STRING:
		if f.LS.Len() > 0 && f.LS.Peek().(*LexerNode).T == COMPARISON {
			f.LS.Push(&LexerNode{ARGUMENT, value, offset})
		} else {
			f.LS.Push(&LexerNode{SELECTOR, value, offset})
		}
	case NUMBER:
		if f.LS.Len() > 0 && f.LS.Peek().(*LexerNode).T == COMPARISON {
			f.LS.Push(&LexerNode{ARGUMENT, value, offset})
		} else {
			f.LS.Push(&LexerNode{SELECTOR, value, offset})
		}
	case EOS:
		if f.LS.Len() > 0 && f.LS.Peek().(*LexerNode).T != OPERATOR {
			if err := f.CreateConstraint(); err != nil {
				return err
			}
		}
	}

	return nil
}

func (f *FiqlParser) processTokenFromLSorOperatorS(n *LexerNode) error {
	switch n.T {
	case CONSTRAINT:
		astNode := &ASTNode{LexerNode{
			CONSTRAINT, n.V, n.Offset},
			nil, nil}
		f.operandS.Push(astNode)
	case OPERATOR:
		fn := tokenOperatorHandlerMap[n.V.(string)]
		fn(f, n)
	default:
		return fmt.Errorf("Unknown token found %s", n)
	}
	return nil
}

// The main parse loop that creates the abstract syntax tree
//
func (f *FiqlParser) Parse(fiqlString string) error {
	// Lexer step - convert input streams into lexer tokens
	for i := 0; i < len(fiqlString); {
		token, match, found := f.MatchingRegex(fiqlString[i:])
		if found {
			offset := i
			i = i + len(match)
			if err := f.ProcessToken(token, match, offset); err != nil {
				return err
			}
		} else {
			return fmt.Errorf(
				"Lexer cannot find a valid token in what is Left : %s",
				fiqlString[i:])
		}
	}
	if err := f.ProcessToken(EOS, "",
		len(fiqlString)); err != nil {
		return err
	}

	// Parser Step 1, process the input token stream
	for i := 0; i < f.LS.Len(); i++ {
		// Token yet to be processed
		n := f.LS.PeekAt(i).(*LexerNode)

		if err := f.processTokenFromLSorOperatorS(n); err != nil {
			return err
		}
	}

	// Parser step 2, process the remainder of the operator stack
	for ok := true; ok && f.operatorS.Len() > 0; {
		n := f.operatorS.Pop().(*LexerNode)
		binaryOperatorAstHandler(f, n)
	}

	// Set the AST root node
	if f.operandS.Len() != 1 {
		return fmt.Errorf(
			"Operand stack has more than 1 node.")
	} else {
		f.AST = f.operandS.Pop().(*ASTNode)
	}

	return nil
}

// Define stringer interfaces so we can print nicely
// formated struct values
func (l *LexerNode) String() string {
	return fmt.Sprintf("%s, %s", l.T, l.V)
}

func (a *ASTNode) String() string {
	return fmt.Sprintf("%s %s (off:%d) , l:(%s), r:(%s)",
		a.T, a.V, a.Offset, a.Left, a.Right)
}

func (c *Constraint) String() string {
	return fmt.Sprintf("(%s, %s, %s)", c.Selector,
		c.Comparison, c.Argument)
}
