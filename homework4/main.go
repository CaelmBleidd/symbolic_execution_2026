package main

import (
	"fmt"
	"go/token"
	"go/types"

	"symbolic-execution-course/internal/memory"
	"symbolic-execution-course/internal/symbolic"
)

func main() {
	personType := types.NewStruct(
		[]*types.Var{
			types.NewField(
				token.NoPos,
				nil,
				"Name",
				types.Typ[types.String],
				false,
			),
			types.NewField(
				token.NoPos,
				nil,
				"Age",
				types.Typ[types.Int],
				false,
			),
		},
		nil,
	)

	mem := memory.NewSymbolicMemory()

	p := mem.Allocate(personType)

	mem.AssignField(
		p,
		personType,
		0,
		symbolic.NewStringConstant("Alice"),
	)

	mem.AssignField(
		p,
		personType,
		1,
		symbolic.NewIntConstant(25),
	)

	name := mem.GetFieldValue(p, personType, 0)
	age := mem.GetFieldValue(p, personType, 1)

	fmt.Println("Reference:", p)
	fmt.Println("Name:", name)
	fmt.Println("Age:", age)
}
