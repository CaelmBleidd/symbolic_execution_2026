package translator

import (
	"testing"

	"symbolic-execution-course/internal/symbolic"

	"github.com/ebukreev/go-z3/z3"
)

func TestTranslateConcreteReference(t *testing.T) {
	tr, _ := newTestTranslator(t)

	ids := []uint64{
		0,
		1,
		42,
		1 << 63,
		^uint64(0),
	}

	for _, id := range ids {
		ref := symbolic.NewConcreteRef(id)

		value := translate[z3.BV](t, tr, ref)

		if value.Sort().BVSize() != symbolic.RefBits {
			t.Fatal("incorrect reference bit width")
		}

		got, literal, ok := value.AsUint64()

		if !literal || !ok || got != id {
			t.Fatalf(
				"reference = %d, want %d",
				got,
				id,
			)
		}
	}
}

func TestTranslateNullReference(t *testing.T) {
	tr, ctx := newTestTranslator(t)

	value := translate[z3.BV](
		t, tr, symbolic.NewNullRef(),
	)

	solver := z3.NewSolver(ctx)

	checkEntailed(
		t,
		solver,
		value.Eq(intLit(ctx, 0)),
	)
}

func TestTranslateReferenceEquality(t *testing.T) {
	tr, ctx := newTestTranslator(t)

	tests := []struct {
		left, right uint64
		op          symbolic.BinaryOperator
		want        bool
	}{
		{1, 1, symbolic.EQ, true},
		{1, 2, symbolic.EQ, false},
		{1, 1, symbolic.NE, false},
		{1, 2, symbolic.NE, true},
		{0, 0, symbolic.EQ, true},
		{1, 0, symbolic.NE, true},
	}

	for _, tc := range tests {
		expr := symbolic.NewBinaryOperation(
			symbolic.NewConcreteRef(tc.left),
			symbolic.NewConcreteRef(tc.right),
			tc.op,
		)

		value := translate[z3.Bool](t, tr, expr)

		solver := z3.NewSolver(ctx)

		checkEntailed(
			t,
			solver,
			value.Iff(ctx.FromBool(tc.want)),
		)
	}
}

func TestSymbolicReferenceAliasing(t *testing.T) {
	tr, ctx := newTestTranslator(t)

	p := symbolic.NewSymbolicRef("p")
	q := symbolic.NewSymbolicRef("q")

	equal := translate[z3.Bool](
		t,
		tr,
		symbolic.NewBinaryOperation(
			p, q, symbolic.EQ,
		),
	)

	notEqual := translate[z3.Bool](
		t,
		tr,
		symbolic.NewBinaryOperation(
			p, q, symbolic.NE,
		),
	)

	pNotNil := translate[z3.Bool](
		t,
		tr,
		symbolic.NewBinaryOperation(
			p, symbolic.NewNullRef(), symbolic.NE,
		),
	)

	qNotNil := translate[z3.Bool](
		t,
		tr,
		symbolic.NewBinaryOperation(
			q, symbolic.NewNullRef(), symbolic.NE,
		),
	)

	solver := z3.NewSolver(ctx)

	solver.Assert(pNotNil)
	solver.Assert(qNotNil)

	// References can point to the same object.
	solver.Push()
	solver.Assert(equal)
	checkSAT(t, solver, true)
	solver.Pop()

	// References can point to different objects.
	solver.Push()
	solver.Assert(notEqual)
	checkSAT(t, solver, true)
	solver.Pop()

	// References cannot be equal and different
	// simultaneously.
	solver.Push()
	solver.Assert(equal)
	solver.Assert(notEqual)
	checkSAT(t, solver, false)
	solver.Pop()
}

func TestSymbolicReferenceCanBeNil(t *testing.T) {
	tr, ctx := newTestTranslator(t)

	p := symbolic.NewSymbolicRef("p")

	isNil := translate[z3.Bool](
		t,
		tr,
		symbolic.NewBinaryOperation(
			p,
			symbolic.NewNullRef(),
			symbolic.EQ,
		),
	)

	solver := z3.NewSolver(ctx)

	solver.Push()
	solver.Assert(isNil)
	checkSAT(t, solver, true)
	solver.Pop()

	solver.Push()
	solver.Assert(isNil.Not())
	checkSAT(t, solver, true)
	solver.Pop()
}
