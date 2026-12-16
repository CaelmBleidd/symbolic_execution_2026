package translator

import (
	"testing"

	"symbolic-execution-course/internal/symbolic"

	"github.com/ebukreev/go-z3/z3"
)

func TestTranslateConcreteReference(t *testing.T) {
	tr, _ := newTestTranslator(t)

	for _, id := range []uint64{0, 1, 42, 1 << 63, ^uint64(0)} {
		value := translate[z3.BV](t, tr, symbolic.NewConcreteRef(id))
		got, literal, ok := value.AsUint64()

		if value.Sort().BVSize() != symbolic.RefBits {
			t.Fatal("incorrect reference bit width")
		}

		if !literal || !ok || got != id {
			t.Fatalf("reference = %d, want %d", got, id)
		}
	}
}

func TestTranslateReferenceEquality(t *testing.T) {
	tr, ctx := newTestTranslator(t)
	solver := z3.NewSolver(ctx)

	for _, op := range []symbolic.BinaryOperator{symbolic.EQ, symbolic.NE} {
		for _, right := range []uint64{1, 2} {
			p := symbolic.NewConcreteRef(1)
			q := symbolic.NewConcreteRef(right)

			want := right == 1
			if op == symbolic.NE {
				want = !want
			}

			expr := symbolic.NewBinaryOperation(p, q, op)
			value := translate[z3.Bool](t, tr, expr)

			checkEntailed(t, solver, value.Iff(ctx.FromBool(want)))
		}
	}
}

func TestSymbolicReferenceCanBeNil(t *testing.T) {
	tr, ctx := newTestTranslator(t)
	solver := z3.NewSolver(ctx)

	p := symbolic.NewSymbolicRef("p")
	expr := symbolic.NewBinaryOperation(p, symbolic.NewNullRef(), symbolic.EQ)
	isNil := translate[z3.Bool](t, tr, expr)

	for _, condition := range []z3.Bool{isNil, isNil.Not()} {
		solver.Push()
		solver.Assert(condition)
		checkSAT(t, solver, true)
		solver.Pop()
	}
}

func TestTranslateArrayVariable(t *testing.T) {
	tr, ctx := newTestTranslator(t)

	sort := symbolic.NewArraySort(symbolic.IntType, symbolic.ScalarSort(symbolic.IntType))
	array := symbolic.NewArrayVariable("A", sort)
	actual := translate[z3.Array](t, tr, array)

	expected := ctx.Const(
		"A",
		ctx.ArraySort(
			ctx.BVSort(symbolic.MachineWordBits),
			ctx.BVSort(symbolic.MachineWordBits),
		),
	).(z3.Array)

	index := intLit(ctx, 3)

	checkEntailed(t, z3.NewSolver(ctx),
		actual.Select(index).(z3.BV).Eq(expected.Select(index).(z3.BV)),
	)
}

func TestArrayReadWrite(t *testing.T) {
	tr, ctx := newTestTranslator(t)
	solver := z3.NewSolver(ctx)

	a0 := symbolic.NewConstantArray(symbolic.IntType, symbolic.NewIntConstant(0))
	i := symbolic.NewSymbolicVariable("i", symbolic.IntType)
	j := symbolic.NewSymbolicVariable("j", symbolic.IntType)

	oldRead := symbolic.NewArraySelect(a0, j)

	a1 := symbolic.NewArrayStore(a0, i, symbolic.NewIntConstant(7))
	a2 := symbolic.NewArrayStore(a1, i, symbolic.NewIntConstant(9))

	before := translate[z3.BV](t, tr, oldRead)
	after := translate[z3.BV](t, tr, symbolic.NewArraySelect(a1, j))
	last := translate[z3.BV](t, tr, symbolic.NewArraySelect(a2, j))

	equal := translate[z3.Bool](t, tr,
		symbolic.NewBinaryOperation(i, j, symbolic.EQ),
	)

	checkEntailed(t, solver, before.Eq(intLit(ctx, 0)))

	solver.Push()
	solver.Assert(equal)
	checkEntailed(t, solver, after.Eq(intLit(ctx, 7)))
	checkEntailed(t, solver, last.Eq(intLit(ctx, 9)))
	solver.Pop()

	solver.Push()
	solver.Assert(equal.Not())
	checkEntailed(t, solver, after.Eq(intLit(ctx, 0)))
	checkEntailed(t, solver, last.Eq(intLit(ctx, 0)))
	solver.Pop()
}

func TestArrayElementTypes(t *testing.T) {
	tr, ctx := newTestTranslator(t)
	solver := z3.NewSolver(ctx)
	i := symbolic.NewIntConstant(1)

	refs := symbolic.NewConstantArray(symbolic.IntType, symbolic.NewNullRef())
	p := symbolic.NewSymbolicRef("p")
	refsUpdated := symbolic.NewArrayStore(refs, i, p)
	ref := symbolic.NewRef(symbolic.NewArraySelect(refsUpdated, i))

	checkEntailed(t, solver, translate[z3.Bool](t, tr,
		symbolic.NewBinaryOperation(ref, p, symbolic.EQ),
	))

	flags := symbolic.NewConstantArray(symbolic.IntType, symbolic.NewBoolConstant(false))
	flagsUpdated := symbolic.NewArrayStore(flags, i, symbolic.NewBoolConstant(true))

	checkEntailed(t, solver, translate[z3.Bool](t, tr,
		symbolic.NewArraySelect(flagsUpdated, i),
	))

	floats := symbolic.NewConstantArray(symbolic.IntType, symbolic.NewFloatConstant(0, symbolic.Float64Type))
	value := symbolic.NewFloatConstant(1.5, symbolic.Float64Type)
	floatsUpdated := symbolic.NewArrayStore(floats, i, value)

	actual := translate[z3.Float](t, tr, symbolic.NewArraySelect(floatsUpdated, i))
	expected := translate[z3.Float](t, tr, value)

	checkEntailed(t, solver, actual.Eq(expected))
}
