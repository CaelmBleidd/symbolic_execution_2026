package translator

import (
	"testing"

	"symbolic-execution-course/internal/symbolic"

	"github.com/ebukreev/go-z3/z3"
)

func TestStringInterner(t *testing.T) {
	si := NewStringInterner()

	if si.Intern("") != 0 {
		t.Fatal("empty string must have ID 0")
	}

	alice := si.Intern("Alice")
	bob := si.Intern("Bob")

	if alice == bob {
		t.Fatal("different strings must have different IDs")
	}

	if si.Intern("Alice") != alice {
		t.Fatal("same string must have the same ID")
	}

	value, ok := si.Lookup(alice)

	if !ok || value != "Alice" {
		t.Fatal("incorrect reverse lookup")
	}
}

func TestTranslateStringEquality(t *testing.T) {
	tr, ctx := newTestTranslator(t)

	tests := []struct {
		left, right string
		want        bool
	}{
		{"Alice", "Alice", true},
		{"Alice", "Bob", false},
		{"", "", true},
		{"", "Alice", false},
	}

	for _, tc := range tests {
		expr := symbolic.NewBinaryOperation(
			symbolic.NewStringConstant(tc.left),
			symbolic.NewStringConstant(tc.right),
			symbolic.EQ,
		)

		actual := translate[z3.Bool](t, tr, expr)

		solver := z3.NewSolver(ctx)

		checkEntailed(
			t,
			solver,
			actual.Iff(ctx.FromBool(tc.want)),
		)
	}
}

func TestTranslateRefAddress(t *testing.T) {
	tr, _ := newTestTranslator(t)

	const id uint64 = 1 << 63

	expr := symbolic.NewRefAddress(
		symbolic.NewConcreteRef(id),
	)

	if expr.Type() != symbolic.Uint64Type {
		t.Fatal("reference address must have uint64 type")
	}

	value := translate[z3.BV](t, tr, expr)

	got, literal, ok := value.AsUint64()

	if !literal || !ok || got != id {
		t.Fatalf("address = %d, want %d", got, id)
	}
}
