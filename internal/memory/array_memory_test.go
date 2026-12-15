package memory

import (
	"go/types"
	"symbolic-execution-course/internal/symbolic"
	"testing"
)

func TestArrayReadWrite(t *testing.T) {
	mem := NewSymbolicMemory()
	typ := types.Typ[types.Int]

	n := symbolic.NewSymbolicVariable("n", symbolic.IntType)
	a := mem.AllocateArray(typ, n)
	b := mem.Allocate(types.NewArray(typ, 5))

	i := symbolic.NewIntConstant(0)
	j := symbolic.NewIntConstant(1)
	zero := symbolic.NewIntConstant(0)
	seven := symbolic.NewIntConstant(7)

	old := mem.GetFromArray(a, typ, i)
	mem.AssignToArray(a, typ, i, seven)

	first := mem.GetFromArray(a, typ, i)
	second := mem.GetFromArray(a, typ, j)
	other := mem.GetFromArray(b, typ, i)
	length := mem.GetArrayLength(a)

	tr, solver := newMemorySolver(t, mem)

	assertCondition(t, tr, solver,
		symbolic.NewBinaryOperation(n, symbolic.NewIntConstant(2), symbolic.GE),
	)

	for _, condition := range []symbolic.SymbolicExpression{
		eq(length, n),
		eq(old, zero),
		eq(first, seven),
		eq(second, zero),
		eq(other, zero),
		ne(a, b),
	} {
		checkEntailed(t, tr, solver, condition)
	}
}

func TestArrayAliasing(t *testing.T) {
	mem := NewSymbolicMemory()
	typ := types.Typ[types.Int]

	p := mem.NewInputRef("p")
	q := mem.NewInputRef("q")

	i := symbolic.NewSymbolicVariable("i", symbolic.IntType)
	j := symbolic.NewSymbolicVariable("j", symbolic.IntType)

	seven := symbolic.NewIntConstant(7)
	old := mem.GetFromArray(q, typ, j)

	mem.AssignToArray(p, typ, i, seven)
	result := mem.GetFromArray(q, typ, j)

	pLen := mem.GetArrayLength(p)
	qLen := mem.GetArrayLength(q)

	tr, solver := newMemorySolver(t, mem)

	for _, condition := range []symbolic.SymbolicExpression{
		ne(p, symbolic.NewNullRef()),
		ne(q, symbolic.NewNullRef()),
		symbolic.NewBinaryOperation(i, symbolic.NewIntConstant(0), symbolic.GE),
		symbolic.NewBinaryOperation(j, symbolic.NewIntConstant(0), symbolic.GE),
		symbolic.NewBinaryOperation(i, pLen, symbolic.LT),
		symbolic.NewBinaryOperation(j, qLen, symbolic.LT),
	} {
		assertCondition(t, tr, solver, condition)
	}

	tests := []struct {
		addressCondition symbolic.SymbolicExpression
		indexCondition   symbolic.SymbolicExpression
		want             symbolic.SymbolicExpression
	}{
		{eq(p, q), eq(i, j), seven},
		{eq(p, q), ne(i, j), old},
		{ne(p, q), eq(i, j), old},
		{ne(p, q), ne(i, j), old},
	}

	for _, tc := range tests {
		solver.Push()
		assertCondition(t, tr, solver, tc.addressCondition)
		assertCondition(t, tr, solver, tc.indexCondition)
		checkEntailed(t, tr, solver, eq(result, tc.want))
		solver.Pop()
	}
}

func TestArrayReferences(t *testing.T) {
	mem := NewSymbolicMemory()

	typ := types.Typ[types.Int]
	ptrType := types.NewPointer(typ)
	index := symbolic.NewIntConstant(0)

	a := mem.AllocateArray(ptrType, symbolic.NewIntConstant(3))
	input := mem.NewInputRef("input")

	fresh := mem.Allocate(typ)

	zero := mem.GetFromArray(a, ptrType, index)
	old := mem.GetFromArray(input, ptrType, index)

	mem.AssignToArray(a, ptrType, index, fresh)
	mem.AssignToArray(input, ptrType, index, fresh)

	current := mem.GetFromArray(a, ptrType, index)
	inputCurrent := mem.GetFromArray(input, ptrType, index)
	length := mem.GetArrayLength(input)

	tr, solver := newMemorySolver(t, mem)

	assertCondition(t, tr, solver, ne(input, symbolic.NewNullRef()))
	assertCondition(t, tr, solver,
		symbolic.NewBinaryOperation(length, index, symbolic.GT),
	)

	checkEntailed(t, tr, solver, eq(zero, symbolic.NewNullRef()))
	checkEntailed(t, tr, solver, ne(old, fresh))
	checkEntailed(t, tr, solver, eq(current, fresh))
	checkEntailed(t, tr, solver, eq(inputCurrent, fresh))
}
