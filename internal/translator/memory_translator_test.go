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

// array ops
func TestTranslateArrayVariable(t *testing.T) {
	tr, ctx := newTestTranslator(t)

	array := symbolic.NewArrayVariable(
		"A",
		symbolic.NewArraySort(
			symbolic.IntType,
			symbolic.ScalarSort(symbolic.IntType),
		),
	)

	actual := translate[z3.Array](t, tr, array)

	expected := ctx.Const(
		"A",
		ctx.ArraySort(
			ctx.BVSort(symbolic.MachineWordBits),
			ctx.BVSort(symbolic.MachineWordBits),
		),
	).(z3.Array)

	index := intLit(ctx, 3)

	actualValue := actual.Select(index).(z3.BV)
	expectedValue := expected.Select(index).(z3.BV)

	solver := z3.NewSolver(ctx)

	checkEntailed(
		t,
		solver,
		actualValue.Eq(expectedValue),
	)
}

func TestTranslateConstantArray(t *testing.T) {
	tr, ctx := newTestTranslator(t)

	array := symbolic.NewConstantArray(
		symbolic.IntType,
		symbolic.NewIntConstant(7),
	)

	i := symbolic.NewSymbolicVariable(
		"i",
		symbolic.IntType,
	)

	expr := symbolic.NewArraySelect(array, i)

	value := translate[z3.BV](t, tr, expr)

	solver := z3.NewSolver(ctx)

	checkEntailed(
		t,
		solver,
		value.Eq(intLit(ctx, 7)),
	)
}

func TestArraySelectAfterStore(t *testing.T) {
	tr, ctx := newTestTranslator(t)

	array := symbolic.NewConstantArray(
		symbolic.IntType,
		symbolic.NewIntConstant(0),
	)

	i := symbolic.NewIntConstant(2)
	value := symbolic.NewIntConstant(7)

	updated := symbolic.NewArrayStore(
		array,
		i,
		value,
	)

	selected := symbolic.NewArraySelect(updated, i)

	actual := translate[z3.BV](t, tr, selected)

	solver := z3.NewSolver(ctx)

	checkEntailed(
		t,
		solver,
		actual.Eq(intLit(ctx, 7)),
	)
}

func TestArrayStoreDifferentIndex(t *testing.T) {
	tr, ctx := newTestTranslator(t)

	array := symbolic.NewConstantArray(
		symbolic.IntType,
		symbolic.NewIntConstant(0),
	)

	updated := symbolic.NewArrayStore(
		array,
		symbolic.NewIntConstant(2),
		symbolic.NewIntConstant(7),
	)

	selected := symbolic.NewArraySelect(
		updated,
		symbolic.NewIntConstant(3),
	)

	actual := translate[z3.BV](t, tr, selected)

	solver := z3.NewSolver(ctx)

	checkEntailed(
		t,
		solver,
		actual.Eq(intLit(ctx, 0)),
	)
}

func TestArraySymbolicIndex(t *testing.T) {
	tr, ctx := newTestTranslator(t)

	array := symbolic.NewConstantArray(
		symbolic.IntType,
		symbolic.NewIntConstant(0),
	)

	i := symbolic.NewSymbolicVariable(
		"i", symbolic.IntType,
	)

	j := symbolic.NewSymbolicVariable(
		"j", symbolic.IntType,
	)

	updated := symbolic.NewArrayStore(
		array,
		i,
		symbolic.NewIntConstant(7),
	)

	selected := symbolic.NewArraySelect(updated, j)

	result := translate[z3.BV](t, tr, selected)

	equal := translate[z3.Bool](
		t,
		tr,
		symbolic.NewBinaryOperation(i, j, symbolic.EQ),
	)

	solver := z3.NewSolver(ctx)

	// i == j.
	solver.Push()
	solver.Assert(equal)

	checkEntailed(
		t,
		solver,
		result.Eq(intLit(ctx, 7)),
	)

	solver.Pop()

	// i != j.
	solver.Push()
	solver.Assert(equal.Not())

	checkEntailed(
		t,
		solver,
		result.Eq(intLit(ctx, 0)),
	)

	solver.Pop()
}

func TestArrayVersionIndependence(t *testing.T) {
	tr, ctx := newTestTranslator(t)

	a0 := symbolic.NewConstantArray(
		symbolic.IntType,
		symbolic.NewIntConstant(0),
	)

	index := symbolic.NewIntConstant(2)

	oldRead := symbolic.NewArraySelect(a0, index)

	a1 := symbolic.NewArrayStore(
		a0,
		index,
		symbolic.NewIntConstant(7),
	)

	a2 := symbolic.NewArrayStore(
		a1,
		index,
		symbolic.NewIntConstant(9),
	)

	tests := []struct {
		expr symbolic.SymbolicExpression
		want int64
	}{
		{oldRead, 0},
		{symbolic.NewArraySelect(a0, index), 0},
		{symbolic.NewArraySelect(a1, index), 7},
		{symbolic.NewArraySelect(a2, index), 9},
	}

	for _, tc := range tests {
		actual := translate[z3.BV](t, tr, tc.expr)

		solver := z3.NewSolver(ctx)

		checkEntailed(
			t,
			solver,
			actual.Eq(intLit(ctx, tc.want)),
		)
	}
}

func TestNestedArrayStore(t *testing.T) {
	tr, ctx := newTestTranslator(t)

	zeroRow := symbolic.NewConstantArray(
		symbolic.IntType,
		symbolic.NewIntConstant(0),
	)

	data := symbolic.NewConstantArray(
		symbolic.RefType,
		zeroRow,
	)

	p := symbolic.NewSymbolicRef("p")
	q := symbolic.NewSymbolicRef("q")

	i := symbolic.NewSymbolicVariable(
		"i", symbolic.IntType,
	)

	j := symbolic.NewSymbolicVariable(
		"j", symbolic.IntType,
	)

	// Data[p][i] = 7.
	row := symbolic.NewArraySelect(data, p)

	newRow := symbolic.NewArrayStore(
		row,
		i,
		symbolic.NewIntConstant(7),
	)

	newData := symbolic.NewArrayStore(
		data,
		p,
		newRow,
	)

	// result = Data[q][j].
	readRow := symbolic.NewArraySelect(newData, q)

	readValue := symbolic.NewArraySelect(readRow, j)

	result := translate[z3.BV](t, tr, readValue)

	sameArray := translate[z3.Bool](
		t,
		tr,
		symbolic.NewBinaryOperation(p, q, symbolic.EQ),
	)

	sameIndex := translate[z3.Bool](
		t,
		tr,
		symbolic.NewBinaryOperation(i, j, symbolic.EQ),
	)

	tests := []struct {
		name      string
		sameArray bool
		sameIndex bool
		want      int64
	}{
		{"same array and index", true, true, 7},
		{"same array different index", true, false, 0},
		{"different array same index", false, true, 0},
		{"different array and index", false, false, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			solver := z3.NewSolver(ctx)

			if tc.sameArray {
				solver.Assert(sameArray)
			} else {
				solver.Assert(sameArray.Not())
			}

			if tc.sameIndex {
				solver.Assert(sameIndex)
			} else {
				solver.Assert(sameIndex.Not())
			}

			checkEntailed(
				t,
				solver,
				result.Eq(intLit(ctx, tc.want)),
			)
		})
	}
}

func TestArrayReferenceElements(t *testing.T) {
	tr, ctx := newTestTranslator(t)

	array := symbolic.NewConstantArray(
		symbolic.IntType,
		symbolic.NewNullRef(),
	)

	p := symbolic.NewSymbolicRef("p")

	index := symbolic.NewIntConstant(2)

	updated := symbolic.NewArrayStore(
		array,
		index,
		p,
	)

	selected := symbolic.NewArraySelect(
		updated,
		index,
	)

	if selected.Type() != symbolic.RefType {
		t.Fatal("expected reference element")
	}

	ref := symbolic.NewRef(selected)

	equal := symbolic.NewBinaryOperation(
		ref,
		p,
		symbolic.EQ,
	)

	result := translate[z3.Bool](t, tr, equal)

	solver := z3.NewSolver(ctx)

	checkEntailed(t, solver, result)
}

func TestArrayBooleanElements(t *testing.T) {
	tr, ctx := newTestTranslator(t)

	array := symbolic.NewConstantArray(
		symbolic.IntType,
		symbolic.NewBoolConstant(false),
	)

	index := symbolic.NewIntConstant(1)

	updated := symbolic.NewArrayStore(
		array,
		index,
		symbolic.NewBoolConstant(true),
	)

	expr := symbolic.NewArraySelect(updated, index)

	result := translate[z3.Bool](t, tr, expr)

	solver := z3.NewSolver(ctx)

	checkEntailed(t, solver, result)
}

func TestArrayFloatElements(t *testing.T) {
	tr, ctx := newTestTranslator(t)

	array := symbolic.NewConstantArray(
		symbolic.IntType,
		symbolic.NewFloatConstant(
			0,
			symbolic.Float64Type,
		),
	)

	index := symbolic.NewIntConstant(1)

	value := symbolic.NewFloatConstant(
		1.5,
		symbolic.Float64Type,
	)

	updated := symbolic.NewArrayStore(
		array,
		index,
		value,
	)

	expr := symbolic.NewArraySelect(updated, index)

	actual := translate[z3.Float](t, tr, expr)
	expected := translate[z3.Float](t, tr, value)

	solver := z3.NewSolver(ctx)

	checkEntailed(t, solver, actual.Eq(expected))
}
