package symbolic

import "testing"

func TestArraySortEquality(t *testing.T) {
	a := NewArraySort(
		RefType,
		NewArraySort(IntType, ScalarSort(IntType)),
	)

	b := NewArraySort(
		RefType,
		NewArraySort(IntType, ScalarSort(IntType)),
	)

	c := NewArraySort(
		RefType,
		NewArraySort(IntType, ScalarSort(BoolType)),
	)

	if !a.Equal(b) {
		t.Error("identical sorts must be equal")
	}

	if a.Equal(c) {
		t.Error("different element sorts must not be equal")
	}

	want := "Array(ref, Array(int, int))"

	if a.String() != want {
		t.Errorf("sort = %s, want %s", a, want)
	}
}

func TestArrayExpressions(t *testing.T) {
	sort := NewArraySort(
		IntType,
		ScalarSort(IntType),
	)

	array := NewArrayVariable("A", sort)
	index := NewIntConstant(2)
	value := NewIntConstant(7)

	tests := []struct {
		expr       SymbolicExpression
		wantType   ExpressionType
		wantString string
	}{
		{
			array,
			ArrayType,
			"A",
		},
		{
			NewConstantArray(IntType, value),
			ArrayType,
			"const_array(int, 7)",
		},
		{
			NewArraySelect(array, index),
			IntType,
			"select(A, 2)",
		},
		{
			NewArrayStore(array, index, value),
			ArrayType,
			"store(A, 2, 7)",
		},
	}

	for _, tc := range tests {
		if tc.expr.Type() != tc.wantType {
			t.Errorf(
				"Type() = %s, want %s",
				tc.expr.Type(),
				tc.wantType,
			)
		}

		if tc.expr.String() != tc.wantString {
			t.Errorf(
				"String() = %s, want %s",
				tc.expr.String(),
				tc.wantString,
			)
		}
	}
}
func TestNestedArraySelectType(t *testing.T) {
	innerSort := NewArraySort(
		IntType,
		ScalarSort(IntType),
	)

	array := NewArrayVariable(
		"Data",
		NewArraySort(RefType, innerSort),
	)

	p := NewSymbolicRef("p")
	i := NewSymbolicVariable("i", IntType)

	row := NewArraySelect(array, p)

	if row.Type() != ArrayType {
		t.Fatal("first select must return an array")
	}

	if !row.Sort().Equal(innerSort) {
		t.Error("incorrect inner array sort")
	}

	value := NewArraySelect(row, i)

	if value.Type() != IntType {
		t.Error("second select must return int")
	}
}

func TestArrayRejectsInvalidOperations(t *testing.T) {
	array := NewArrayVariable(
		"A",
		NewArraySort(
			RefType,
			ScalarSort(IntType),
		),
	)

	p := NewSymbolicRef("p")
	one := NewIntConstant(1)
	flag := NewBoolConstant(true)

	// incorrect index type
	mustPanic(t, func() {
		NewArraySelect(array, one)
	})

	// incorrect value type
	mustPanic(t, func() {
		NewArrayStore(array, p, flag)
	})

	mustPanic(t, func() {
		NewArraySelect(one, p)
	})

	mustPanic(t, func() {
		NewArrayStore(one, p, one)
	})
}

func TestNestedArrayRejectsInvalidElementSort(t *testing.T) {
	intArray := NewConstantArray(
		IntType,
		NewIntConstant(0),
	)

	boolArray := NewConstantArray(
		IntType,
		NewBoolConstant(false),
	)

	data := NewConstantArray(
		RefType,
		intArray,
	)

	p := NewSymbolicRef("p")

	mustPanic(t, func() {
		NewArrayStore(data, p, boolArray)
	})
}
