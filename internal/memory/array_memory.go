package memory

import (
	"go/types"
	"symbolic-execution-course/internal/symbolic"
)

func (mem *SymbolicMemory) AllocateArray(elementType types.Type, length symbolic.SymbolicExpression) *symbolic.Ref {
	if length == nil || length.Type() != symbolic.IntType {
		panic("array length must have IntType")
	}

	row := symbolic.NewConstantArray(
		symbolic.IntType,
		zeroValue(scalarType(elementType)),
	)

	ref := mem.allocateRef()

	key, data := mem.arrayDataRegion(elementType)
	data.current = symbolic.NewArrayStore(data.current, ref, row)
	mem.regions[key] = data

	key, lengths := mem.arrayLengthRegion()
	lengths.current = symbolic.NewArrayStore(lengths.current, ref, length)
	mem.regions[key] = lengths

	// successfull allocation constraint
	mem.constraints = append(mem.constraints,
		symbolic.NewBinaryOperation(length, symbolic.NewIntConstant(0), symbolic.GE),
	)

	return ref
}

func (mem *SymbolicMemory) AssignToArray(ref *symbolic.Ref, elementType types.Type, index, value symbolic.SymbolicExpression) {
	key, r := mem.arrayDataRegion(elementType)

	row := symbolic.NewArraySelect(r.current, ref)

	updatedRow := symbolic.NewArrayStore(row, index, value)

	r.current = symbolic.NewArrayStore(r.current, ref, updatedRow)
	mem.regions[key] = r
}

func (mem *SymbolicMemory) GetFromArray(ref *symbolic.Ref, elementType types.Type, index symbolic.SymbolicExpression) symbolic.SymbolicExpression {
	_, r := mem.arrayDataRegion(elementType)

	row := symbolic.NewArraySelect(r.current, ref)
	value := symbolic.NewArraySelect(row, index)

	if value.Type() == symbolic.RefType {
		initialRow := symbolic.NewArraySelect(r.initial, ref)
		mem.addInputRefConstraint(symbolic.NewArraySelect(initialRow, index))

		return symbolic.NewRef(value)
	}

	return value
}

func (mem *SymbolicMemory) GetArrayLength(ref *symbolic.Ref) symbolic.SymbolicExpression {
	_, r := mem.arrayLengthRegion()

	length := symbolic.NewArraySelect(r.current, ref)

	mem.constraints = append(mem.constraints,
		symbolic.NewBinaryOperation(length, symbolic.NewIntConstant(0), symbolic.GE),
	)

	return length
}
