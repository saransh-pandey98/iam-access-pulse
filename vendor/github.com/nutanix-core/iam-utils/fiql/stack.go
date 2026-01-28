/*
* Copyright (c) 2018 Nutanix Inc. All rights reserved.
*
* Author: ranjan@nutanix.com
*
* Stack implementation with peek, peekat functions
*
 */
package fiql

import (
	"fmt"
)

// A stack implementation with an additional peek, peekat functions

type stack struct {
	vec  []interface{}
	name string
}

func (s *stack) Empty() bool       { return len(s.vec) == 0 }
func (s *stack) Peek() interface{} { return s.vec[len(s.vec)-1] }
func (s *stack) PeekAt(i int) interface{} {
	if i < len(s.vec) && i >= 0 {
		return s.vec[i]
	}
	return nil
}
func (s *stack) Len() int           { return len(s.vec) }
func (s *stack) Push(i interface{}) { s.vec = append(s.vec, i) }
func (s *stack) Pop() interface{} {
	if len(s.vec) > 0 {
		d := s.vec[len(s.vec)-1]
		s.vec = s.vec[:len(s.vec)-1]
		return d
	} else {
		return nil
	}
}

// Stringer interface method for stack
func (s *stack) String() string {
	var pprint string = ""

	pprint = fmt.Sprintf("-- Stack bottom : %s", s.name)
	for i := 0; i < s.Len(); i++ {
		pprint = fmt.Sprintf("%s\n%s", pprint, s.PeekAt(i))
	}
	pprint = fmt.Sprintf("%s\n-- Stack top ", pprint)

	return pprint
}
