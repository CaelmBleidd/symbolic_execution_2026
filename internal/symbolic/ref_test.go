package symbolic

import "testing"

func TestReferenceTypesAndStrings(t *testing.T) {
	tests := []struct {
		name       string
		ref        *Ref
		wantString string
	}{
		{"null", NewNullRef(), "nil"},
		{"concrete", NewConcreteRef(42), "ref(42)"},
		{"symbolic", NewSymbolicRef("p"), "ref(p)"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.ref.Type() != RefType {
				t.Errorf("expected RefType, got %s",
					tc.ref.Type())
			}

			if tc.ref.String() != tc.wantString {
				t.Errorf("String() = %s, want %s",
					tc.ref.String(),
					tc.wantString)
			}
		})
	}

	if RefType.IsInteger() || RefType.IsNumeric() {
		t.Error("reference must not be a numeric type")
	}
}

func TestReferenceComparison(t *testing.T) {
	p := NewSymbolicRef("p")
	q := NewSymbolicRef("q")

	equal := NewBinaryOperation(p, q, EQ)
	notEqual := NewBinaryOperation(p, q, NE)

	if equal.Type() != BoolType {
		t.Error("reference equality must return bool")
	}

	if notEqual.Type() != BoolType {
		t.Error("reference inequality must return bool")
	}
}

func TestReferenceRejectsInvalidOperations(t *testing.T) {
	p := NewSymbolicRef("p")
	q := NewSymbolicRef("q")

	operators := []BinaryOperator{
		ADD, SUB, MUL, DIV, MOD,
		LT, LE, GT, GE,
		BITAND, BITOR, BITXOR, BITANDNOT,
		SHL, SHR,
	}

	for _, op := range operators {
		t.Run(op.String(), func(t *testing.T) {
			mustPanic(t, func() {
				NewBinaryOperation(p, q, op)
			})
		})
	}

	mustPanic(t, func() {
		NewBinaryOperation(p, NewIntConstant(1), EQ)
	})

	mustPanic(t, func() {
		NewBinaryOperation(
			p,
			NewMachineIntConstant(1, Uint64Type),
			EQ,
		)
	})
}

func TestReferenceRejectsInvalidAddress(t *testing.T) {
	mustPanic(t, func() {
		NewRef(nil)
	})

	mustPanic(t, func() {
		NewRef(NewBoolConstant(true))
	})

	mustPanic(t, func() {
		NewRef(NewIntConstant(42))
	})
}
