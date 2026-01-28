/*
* Copyright (c) 2018 Nutanix Inc. All rights reserved.
*
* Author: ranjan@nutanix.com
*
* FIQL Abstract syntax tree evaluator
*
 */

package fiql

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

// This implements a fiql expression evaluator where the backend may not natively
// support evaluating fiql expressions

type EvaluatorHandler struct {
	Value   interface{}
	Handler func(interface{}, interface{}, string) (interface{}, error)
}

type ParameterHandlerMap map[string]EvaluatorHandler

// Numeric evaluator
func NumericEvaluator(f interface{}, parsed_v interface{}, operator string) (interface{}, error) {
	if f_v, ok := f.(float64); ok {
		if parsed_f_v_str, ok := parsed_v.(string); ok {
			if parsed_f_v, err := strconv.ParseFloat(parsed_f_v_str, 64); err == nil {
				switch operator {
				case EQ:
					return parsed_f_v == f_v, nil
				case LE:
					return f_v <= parsed_f_v, nil
				case GE:
					return f_v >= parsed_f_v, nil
				case NE:
					return f_v != parsed_f_v, nil
				default:
					return false, fmt.Errorf("unknown operator %v", operator)
				}
			} else {
				return false, err
			}
		} else {
			return false, fmt.Errorf("Failed to parse as string  %v", parsed_v)
		}
	} else {
		return false, fmt.Errorf("parameter is not float64")
	}
}

// Unix Time evaluator - parsed string can in Unix time int64 or RFC3339 format
func UnixTimeEvaluator(ut interface{}, parsed_v interface{}, operator string) (interface{}, error) {
	if ut_v, ok := ut.(int64); ok {
		parsed_ut_v, err := strconv.ParseInt(parsed_v.(string), 10, 64)
		if err != nil {
			t, err := time.Parse(time.RFC3339, "2006-01-02T15:04:05+07:00")
			if err != nil {
				return false, err
			} else {
				parsed_ut_v = t.Unix()
			}
		}
		switch operator {
		case EQ:
			return ut_v == parsed_ut_v, nil
		case LE:
			return ut_v <= parsed_ut_v, nil
		case GE:
			return ut_v >= parsed_ut_v, nil
		case NE:
			return ut_v != parsed_ut_v, nil
		default:
			return false, fmt.Errorf("unknown operator %v", operator)
		}
	} else {
		return false, fmt.Errorf("parameter is not int64")
	}
}

// True evaluator - always returns true for EQ in expressions
// useful during development
func BoolTrueEvaluatorEQ(ut interface{}, parsed_v interface{}, operator string) (interface{}, error) {
	switch operator {
	case EQ:
		return ut.(bool), nil
	default:
		return false, nil
	}
	return ut.(bool), nil
}

// String evaluator
func StringEvaluator(s interface{}, parsed_v interface{}, operator string) (interface{}, error) {
	if s_v, ok := s.(string); ok {
		if parsed_s_v, ok := parsed_v.(string); ok {
			switch operator {
			case EQ:
				return s_v == parsed_v, nil
			case CONTAINS:
				if rexp, rexpCompileError := regexp.Compile(parsed_s_v); rexpCompileError == nil {
					return rexp.MatchString(s_v), nil
				} else {
					return false, fmt.Errorf("argument isn'T a valid regex %v", parsed_s_v)
				}
			case LE, GE:
				return false, fmt.Errorf("not supported %v", operator)
			case NE:
				return s_v != parsed_s_v, nil
			case IN:
				return false, fmt.Errorf("not implemented %v", operator)
			default:
				return false, fmt.Errorf("unknown operator %v", operator)
			}
		} else {
			return false, fmt.Errorf("failed to parse as string %v", parsed_v)
		}
	} else {
		return false, fmt.Errorf("parameter is not a string")
	}
}

// Takes a constraint in the form of an AST node and evaluates the expressions against
// the parameters provided. If parameters are not found, evaluates to false with an error
func EvaluateConstraint(ast *ASTNode, handlerMap *ParameterHandlerMap) (bool, error) {
	if c, ok := (*ast).V.(*Constraint); ok {
		selector := c.Selector.(string)
		operator := c.Comparison.(string)
		arg := c.Argument.(string)
		if evHandler, evHandlerFound := (*handlerMap)[selector]; evHandlerFound {
			if result, err := evHandler.Handler(evHandler.Value, arg, operator); err == nil {
				return result.(bool), nil
			} else {
				return false, err
			}
		} else {
			return false, fmt.Errorf("missing Handler for Selector %v", selector)
		}
	} else {
		return false, fmt.Errorf("constraint not found %v", (*ast))
	}
}

type EvaluatorResult struct {
	result bool
	err    error
}

// This is the main loop for the FIQL expression evaluator
func FiqlEvaluator(ast *ASTNode, handlerMap *ParameterHandlerMap) (bool, error) {
	// Walk down the syntax tree and evaluate
	if ast.T == OPERATOR {
		switch v := ast.V; {
		case v.(string) == AND:
			if l, err_l := FiqlEvaluator(ast.Left, handlerMap); err_l == nil {
				if !l {
					return false, nil
				} else {
					if r, err_r := FiqlEvaluator(ast.Right, handlerMap); err_r == nil {
						return l && r, nil
					} else {
						return false, err_r
					}
				}
			} else {
				return false, err_l
			}
		case v.(string) == OR:
			// TODO: The evaluation of the OR expressions could be done concurrently
			if l, err_l := FiqlEvaluator(ast.Left, handlerMap); err_l == nil {
				if r, err_r := FiqlEvaluator(ast.Right, handlerMap); err_r == nil {
					return l || r, nil
				} else {
					return false, err_r
				}
			} else {
				return false, err_l
			}
		default:
			return false, fmt.Errorf("unknown operator")
		}
	} else if ast.T == CONSTRAINT {
		retval, err := EvaluateConstraint(ast, handlerMap)
		return retval, err
	} else {
		return false, fmt.Errorf("unknown AST node type")
	}

	return false, fmt.Errorf("default error return")
}
