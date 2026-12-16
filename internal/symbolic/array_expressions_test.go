package symbolic

import "testing"

func TestArraySortEquality(t *testing.T) {
	a := NewArraySort(RefType, NewArraySort(IntType, ScalarSort(IntType)))
	b := NewArraySort(RefType, NewArraySort(IntType, ScalarSort(IntType)))
	c := NewArraySort(RefType, NewArraySort(IntType, ScalarSort(BoolType)))

	if !a.Equal(b) || a.Equal(c) {
		t.Fatal("incorrect sort equality")
	}

	if a.String() != "Array(ref, Array(int, int))" {
		t.Fatalf("incorrect sort string: %s", a)
	}
}

func TestArrayExpressions(t *testing.T) {
	array := NewArrayVariable("A", NewArraySort(IntType, ScalarSort(IntType)))
	index := NewIntConstant(2)
	value := NewIntConstant(7)

	tests := []struct {
		expr       SymbolicExpression
		wantType   ExpressionType
		wantString string
	}{
		{array, ArrayType, "A"},
		{NewConstantArray(IntType, value), ArrayType, "const_array(int, 7)"},
		{NewArraySelect(array, index), IntType, "select(A, 2)"},
		{NewArrayStore(array, index, value), ArrayType, "store(A, 2, 7)"},
	}

	for _, tc := range tests {
		if tc.expr.Type() != tc.wantType || tc.expr.String() != tc.wantString {
			t.Errorf("incorrect expression: %s, type: %s", tc.expr, tc.expr.Type())
		}
	}
}

func TestNestedArraySelectType(t *testing.T) {
	innerSort := NewArraySort(IntType, ScalarSort(IntType))
	array := NewArrayVariable("Data", NewArraySort(RefType, innerSort))

	p := NewSymbolicRef("p")
	i := NewSymbolicVariable("i", IntType)

	row := NewArraySelect(array, p)

	if row.Type() != ArrayType || !row.Sort().Equal(innerSort) {
		t.Fatal("incorrect row sort")
	}

	if NewArraySelect(row, i).Type() != IntType {
		t.Fatal("incorrect element type")
	}
}

func TestArrayRejectsInvalidOperations(t *testing.T) {
	array := NewArrayVariable("A", NewArraySort(RefType, ScalarSort(IntType)))
	p := NewSymbolicRef("p")
	one := NewIntConstant(1)
	flag := NewBoolConstant(true)

	mustPanic(t, func() { NewArraySelect(array, one) })
	mustPanic(t, func() { NewArrayStore(array, p, flag) })
	mustPanic(t, func() { NewArraySelect(one, p) })
	mustPanic(t, func() { NewArrayStore(one, p, one) })

	intArray := NewConstantArray(IntType, NewIntConstant(0))
	boolArray := NewConstantArray(IntType, flag)
	data := NewConstantArray(RefType, intArray)

	mustPanic(t, func() { NewArrayStore(data, p, boolArray) })
}
