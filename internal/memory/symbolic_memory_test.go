package memory

import (
	"fmt"
	"go/token"
	"go/types"
	"symbolic-execution-course/internal/symbolic"
	"symbolic-execution-course/internal/translator"
	"testing"

	"github.com/ebukreev/go-z3/z3"
)

func structOf(fieldTypes ...types.Type) *types.Struct {
	fields := make([]*types.Var, len(fieldTypes))

	for i, tpe := range fieldTypes {
		fields[i] = types.NewField(
			token.NoPos,
			nil,
			fmt.Sprintf("F%d", i),
			tpe,
			false,
		)
	}

	return types.NewStruct(fields, nil)
}

func newMemorySolver(t *testing.T, mem Memory) (*translator.Z3Translator, *z3.Solver) {
	t.Helper()

	tr := translator.NewZ3Translator()
	t.Cleanup(tr.Close)

	ctx := tr.GetContext().(*z3.Context)
	solver := z3.NewSolver(ctx)

	for _, condition := range mem.Constraints() {
		assertCondition(t, tr, solver, condition)
	}

	return tr, solver
}

func assertCondition(
	t *testing.T,
	tr *translator.Z3Translator,
	solver *z3.Solver,
	expr symbolic.SymbolicExpression,
) {
	t.Helper()

	value, err := tr.TranslateExpression(expr)
	if err != nil {
		t.Fatal(err)
	}

	condition, ok := value.(z3.Bool)
	if !ok {
		t.Fatalf("expected z3.Bool, got %T", value)
	}

	solver.Assert(condition)
}

func checkSAT(t *testing.T, solver *z3.Solver, want bool) {
	t.Helper()

	sat, err := solver.Check()
	if err != nil {
		t.Fatal(err)
	}

	if sat != want {
		t.Fatalf(
			"SAT = %v, want %v\n%s",
			sat,
			want,
			solver,
		)
	}
}

func checkEntailed(
	t *testing.T,
	tr *translator.Z3Translator,
	solver *z3.Solver,
	expr symbolic.SymbolicExpression,
) {
	t.Helper()

	checkSAT(t, solver, true)

	solver.Push()
	defer solver.Pop()

	assertCondition(
		t,
		tr,
		solver,
		symbolic.NewLogicalOperation(
			[]symbolic.SymbolicExpression{expr},
			symbolic.NOT,
		),
	)

	checkSAT(t, solver, false)
}

func eq(
	left, right symbolic.SymbolicExpression,
) symbolic.SymbolicExpression {
	return symbolic.NewBinaryOperation(
		left, right, symbolic.EQ,
	)
}

func ne(
	left, right symbolic.SymbolicExpression,
) symbolic.SymbolicExpression {
	return symbolic.NewBinaryOperation(
		left, right, symbolic.NE,
	)
}

func TestAllocateDefaultValues(t *testing.T) {
	mem := NewSymbolicMemory()

	tpe := structOf(
		types.Typ[types.Int],
		types.Typ[types.Bool],
		types.Typ[types.Float64],
		types.Typ[types.String],
		types.NewPointer(types.Typ[types.Int]),
	)

	p := mem.Allocate(tpe)

	number := mem.GetFieldValue(p, tpe, 0)
	flag := mem.GetFieldValue(p, tpe, 1)
	weight := mem.GetFieldValue(p, tpe, 2)
	name := mem.GetFieldValue(p, tpe, 3)
	ptr := mem.GetFieldValue(p, tpe, 4)

	tr, solver := newMemorySolver(t, mem)

	checkEntailed(
		t, tr, solver,
		eq(number, symbolic.NewIntConstant(0)),
	)

	checkEntailed(
		t, tr, solver,
		symbolic.NewLogicalOperation(
			[]symbolic.SymbolicExpression{flag},
			symbolic.NOT,
		),
	)

	checkEntailed(
		t, tr, solver,
		eq(
			weight,
			symbolic.NewFloatConstant(
				0,
				symbolic.Float64Type,
			),
		),
	)

	checkEntailed(
		t, tr, solver,
		eq(name, symbolic.NewStringConstant("")),
	)

	checkEntailed(
		t, tr, solver,
		eq(ptr, symbolic.NewNullRef()),
	)
}

func TestFieldReadWrite(t *testing.T) {
	mem := NewSymbolicMemory()

	tpe := structOf(
		types.Typ[types.String],
		types.Typ[types.Int],
	)

	p := mem.Allocate(tpe)

	mem.AssignField(
		p, tpe, 0,
		symbolic.NewStringConstant("Alice"),
	)

	mem.AssignField(
		p, tpe, 1,
		symbolic.NewIntConstant(25),
	)

	name := mem.GetFieldValue(p, tpe, 0)
	age := mem.GetFieldValue(p, tpe, 1)

	tr, solver := newMemorySolver(t, mem)

	checkEntailed(
		t, tr, solver,
		eq(name, symbolic.NewStringConstant("Alice")),
	)

	checkEntailed(
		t, tr, solver,
		eq(age, symbolic.NewIntConstant(25)),
	)
}

func TestFieldIndependence(t *testing.T) {
	mem := NewSymbolicMemory()

	tpe := structOf(
		types.Typ[types.Int],
		types.Typ[types.Int],
	)

	p := mem.Allocate(tpe)
	q := mem.Allocate(tpe)

	mem.AssignField(
		p, tpe, 0,
		symbolic.NewIntConstant(10),
	)

	pFirst := mem.GetFieldValue(p, tpe, 0)
	pSecond := mem.GetFieldValue(p, tpe, 1)
	qFirst := mem.GetFieldValue(q, tpe, 0)

	tr, solver := newMemorySolver(t, mem)

	checkEntailed(
		t, tr, solver,
		eq(pFirst, symbolic.NewIntConstant(10)),
	)

	checkEntailed(
		t, tr, solver,
		eq(pSecond, symbolic.NewIntConstant(0)),
	)

	checkEntailed(
		t, tr, solver,
		eq(qFirst, symbolic.NewIntConstant(0)),
	)
}

func TestRegionIdentity(t *testing.T) {
	mem := NewSymbolicMemory()

	a := types.NewNamed(
		types.NewTypeName(
			token.NoPos, nil, "A", nil,
		),
		structOf(types.Typ[types.Int]),
		nil,
	)

	b := types.NewNamed(
		types.NewTypeName(
			token.NoPos, nil, "B", nil,
		),
		structOf(types.Typ[types.Int]),
		nil,
	)

	mem.Allocate(a)
	mem.Allocate(a)
	mem.Allocate(b)

	if len(mem.regions) != 2 {
		t.Fatalf(
			"expected 2 regions, got %d",
			len(mem.regions),
		)
	}
}

func TestFreshAllocation(t *testing.T) {
	mem := NewSymbolicMemory()

	p := mem.NewInputRef("p")

	q := mem.Allocate(types.Typ[types.Int])
	r := mem.Allocate(types.Typ[types.Int])

	tr, solver := newMemorySolver(t, mem)

	checkEntailed(t, tr, solver, ne(p, q))
	checkEntailed(t, tr, solver, ne(p, r))
	checkEntailed(t, tr, solver, ne(q, r))

	checkEntailed(
		t, tr, solver,
		ne(q, symbolic.NewNullRef()),
	)
}

func TestInputObjectFieldIsSymbolic(t *testing.T) {
	mem := NewSymbolicMemory()

	tpe := structOf(types.Typ[types.Int])

	p := mem.NewInputRef("p")

	value := mem.GetFieldValue(p, tpe, 0)

	tr, solver := newMemorySolver(t, mem)

	assertCondition(
		t, tr, solver,
		ne(p, symbolic.NewNullRef()),
	)

	for _, n := range []int64{0, 10, -5} {
		solver.Push()

		assertCondition(
			t, tr, solver,
			eq(value, symbolic.NewIntConstant(n)),
		)

		checkSAT(t, solver, true)

		solver.Pop()
	}
}

func TestInputReferenceFieldFreshness(t *testing.T) {
	mem := NewSymbolicMemory()

	tpe := structOf(
		types.NewPointer(types.Typ[types.Int]),
	)

	p := mem.NewInputRef("p")

	fresh := mem.Allocate(types.Typ[types.Int])

	oldValue := mem.GetFieldValue(p, tpe, 0)

	mem.AssignField(
		p, tpe, 0,
		fresh,
	)

	newValue := mem.GetFieldValue(p, tpe, 0)

	tr, solver := newMemorySolver(t, mem)

	assertCondition(
		t, tr, solver,
		ne(p, symbolic.NewNullRef()),
	)

	checkEntailed(
		t, tr, solver,
		ne(oldValue, fresh),
	)

	checkEntailed(
		t, tr, solver,
		eq(newValue, fresh),
	)
}

func TestFieldAliasing(t *testing.T) {
	mem := NewSymbolicMemory()

	tpe := structOf(types.Typ[types.Int])

	p := mem.NewInputRef("p")
	q := mem.NewInputRef("q")

	mem.AssignField(
		q, tpe, 0,
		symbolic.NewIntConstant(5),
	)

	mem.AssignField(
		p, tpe, 0,
		symbolic.NewIntConstant(2),
	)

	result := mem.GetFieldValue(q, tpe, 0)

	tr, solver := newMemorySolver(t, mem)

	assertCondition(
		t, tr, solver,
		ne(p, symbolic.NewNullRef()),
	)

	assertCondition(
		t, tr, solver,
		ne(q, symbolic.NewNullRef()),
	)

	// p and q refer to the same object.
	solver.Push()

	assertCondition(t, tr, solver, eq(p, q))

	checkEntailed(
		t, tr, solver,
		eq(result, symbolic.NewIntConstant(2)),
	)

	solver.Pop()

	// p and q refer to different objects.
	solver.Push()

	assertCondition(t, tr, solver, ne(p, q))

	checkEntailed(
		t, tr, solver,
		eq(result, symbolic.NewIntConstant(5)),
	)

	solver.Pop()
}

func TestMemoryClone(t *testing.T) {
	mem := NewSymbolicMemory()
	tpe := types.Typ[types.Int]

	p := mem.Allocate(tpe)

	a := mem.AllocateArray(
		tpe, symbolic.NewIntConstant(5),
	)
	index := symbolic.NewIntConstant(0)

	clone := mem.Clone()

	clone.AssignField(
		p, tpe, 0, symbolic.NewIntConstant(10),
	)
	clone.AssignToArray(
		a, tpe, index, symbolic.NewIntConstant(20),
	)

	tr, solver := newMemorySolver(t, mem)

	checkEntailed(t, tr, solver,
		eq(mem.GetFieldValue(p, tpe, 0),
			symbolic.NewIntConstant(0)),
	)

	checkEntailed(t, tr, solver,
		eq(mem.GetFromArray(a, tpe, index),
			symbolic.NewIntConstant(0)),
	)

	tr2, solver2 := newMemorySolver(t, clone)

	checkEntailed(t, tr2, solver2,
		eq(clone.GetFieldValue(p, tpe, 0),
			symbolic.NewIntConstant(10)),
	)

	checkEntailed(t, tr2, solver2,
		eq(clone.GetFromArray(a, tpe, index),
			symbolic.NewIntConstant(20)),
	)
}
