/*
 * Copyright (c) 2018 Nutanix Inc. All rights reserved.
 *
 * Author: ranjan@nutanix.com
 *
 * FIQL parser defines.
 *
 */

package fiql

import (
	"regexp"
)

const (
	charseq_LPAREN   = "[(]"
	charseq_RPAREN   = "[)]"
	charseq_AND      = ";"
	charseq_OR       = ","
	charseq_EQ       = "=="
	charseq_GE       = "=ge="
	charseq_GT       = "=gt="
	charseq_LE       = "=le="
	charseq_LT       = "=lt="
	charseq_NE       = "!="
	charseq_STRING   = "[^();,=!]+"
	charseq_CONTAINS = "=cs="
	charseq_IN       = "=in="
	charseq_NUMBER   = "^[+-]?[0-9]+(\\.[0-9]+)?$"
)

// Define the tokens
const (
	LPAREN   = "LPAREN"
	RPAREN   = "RPAREN"
	AND      = "AND"
	OR       = "OR"
	EQ       = "EQ"
	GE       = "GE"
	GT       = "GT"
	LE       = "LE"
	LT       = "LT"
	NE       = "NE"
	NUMBER   = "NUMBER"
	STRING   = "STRING"
	CONTAINS = "CONTAINS"
	IN       = "IN"
	EOS      = "EOS"
)

// Define additional constants
type NodeType string

const (
	ARGUMENT   = "ARG"
	CONSTRAINT = "CONSTRAINT"
	COMPARISON = "COMPARISON"
	OPERATOR   = "OP"
	SENTINEL   = "SENTINEL"
	SELECTOR   = "SELECTOR"
	TOKEN      = "TOKEN"
)

// Token to regex map
var (
	tokenToCharSeqMap = map[string]string{
		LPAREN:   charseq_LPAREN,
		RPAREN:   charseq_RPAREN,
		AND:      charseq_AND,
		OR:       charseq_OR,
		EQ:       charseq_EQ,
		GE:       charseq_GE,
		GT:       charseq_GT,
		LE:       charseq_LE,
		LT:       charseq_LT,
		NE:       charseq_NE,
		NUMBER:   charseq_NUMBER,
		STRING:   charseq_STRING,
		CONTAINS: charseq_CONTAINS,
		IN:       charseq_IN,
	}
)

type FiqlParser struct {
	LS        *stack // lexer stack
	operatorS *stack // operator stack
	operandS  *stack // operand stack
	regexes   map[string]*regexp.Regexp
	AST       *ASTNode // the generated AST
}

type LexerNode struct {
	T      NodeType // type of lexer node
	V      interface{}
	Offset int // used for reporting parse error Offset in input stream
}

type ASTNode struct {
	LexerNode
	Left, Right *ASTNode
}

type Operator struct {
	OpType int
}

type Constraint struct {
	Selector, Comparison, Argument interface{}
}
