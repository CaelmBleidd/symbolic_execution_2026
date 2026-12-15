package translator

import (
	"fmt"
	"testing"

	"symbolic-execution-course/internal/symbolic"

	"github.com/ebukreev/go-z3/z3"
)

func newTestTranslator(t *testing.T) (*Z3Translator, *z3.Context) {
	t.Helper()
	tr := NewZ3Translator()
	t.Cleanup(tr.Close)
	ctx, ok := tr.GetContext().(*z3.Context)
	if !ok || ctx == nil {
		t.Fatal("translator did not return a Z3 context")
	}
	return tr, ctx
}

func translate[T any](t *testing.T, tr *Z3Translator, expr symbolic.SymbolicExpression) T {
	t.Helper()
	value, err := tr.TranslateExpression(expr)
	if err != nil {
		t.Fatalf("TranslateExpression(%s): %v", expr, err)
	}
	result, ok := value.(T)
	if !ok {
		var expected T
		t.Fatalf("TranslateExpression(%s) returned %T, want %T", expr, value, expected)
	}
	return result
}

func intLit(ctx *z3.Context, n int64) z3.BV {
	return ctx.FromInt(
		n,
		ctx.BVSort(symbolic.MachineWordBits),
	).(z3.BV)
}

func intVar(ctx *z3.Context, name string) z3.BV {
	return ctx.BVConst(name, symbolic.MachineWordBits)
}

func checkSAT(t *testing.T, solver *z3.Solver, want bool) {
	t.Helper()
	sat, err := solver.Check()
	if err != nil {
		t.Fatalf("Z3 Check(): %v", err)
	}
	if sat != want {
		t.Fatalf("Z3 Check() = %v, want %v; constraints:\n%s", sat, want, solver)
	}
}

func checkEntailed(t *testing.T, solver *z3.Solver, expected z3.Bool) {
	t.Helper()
	checkSAT(t, solver, true)
	solver.Push()
	defer solver.Pop()
	solver.Assert(expected.Not())
	checkSAT(t, solver, false)
}

func TestTranslateVariablesAndConstants(t *testing.T) {
	tr, ctx := newTestTranslator(t)
	x := translate[z3.BV](t, tr, symbolic.NewSymbolicVariable("x", symbolic.IntType))
	flag := translate[z3.Bool](t, tr, symbolic.NewSymbolicVariable("flag", symbolic.BoolType))
	solver := z3.NewSolver(ctx)
	checkEntailed(t, solver, x.Eq(intVar(ctx, "x")))
	checkEntailed(t, solver, flag.Iff(ctx.BoolConst("flag")))
	for _, n := range []int64{0, 42, -17} {
		t.Run(fmt.Sprintf("int_%d", n), func(t *testing.T) {
			value := translate[z3.BV](t, tr, symbolic.NewIntConstant(n))
			got, literal, ok := value.AsInt64()
			if !literal || !ok || got != n {
				t.Fatalf("integer literal = %d, literal=%v, ok=%v; want %d", got, literal, ok, n)
			}
		})
	}
	for _, b := range []bool{true, false} {
		t.Run(fmt.Sprintf("bool_%t", b), func(t *testing.T) {
			value := translate[z3.Bool](t, tr, symbolic.NewBoolConstant(b))
			got, literal := value.AsBool()
			if !literal || got != b {
				t.Fatalf("boolean literal = %v, literal=%v; want %v", got, literal, b)
			}
		})
	}
}

func TestTranslateArithmetic(t *testing.T) {
	tests := []struct {
		name       string
		op         symbolic.BinaryOperator
		x, y, want int64
	}{
		{"addition", symbolic.ADD, 17, 5, 22},
		{"subtraction", symbolic.SUB, 5, 17, -12},
		{"multiplication", symbolic.MUL, -4, 5, -20},
		{"division", symbolic.DIV, 17, 5, 3},
		{"modulo", symbolic.MOD, 17, 5, 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tr, ctx := newTestTranslator(t)
			x := symbolic.NewSymbolicVariable("x", symbolic.IntType)
			y := symbolic.NewSymbolicVariable("y", symbolic.IntType)
			expr := symbolic.NewBinaryOperation(x, y, tc.op)
			value := translate[z3.BV](t, tr, expr)
			solver := z3.NewSolver(ctx)
			solver.Assert(intVar(ctx, "x").Eq(intLit(ctx, tc.x)))
			solver.Assert(intVar(ctx, "y").Eq(intLit(ctx, tc.y)))
			checkEntailed(t, solver, value.Eq(intLit(ctx, tc.want)))
		})
	}
}

func TestTranslateComparisons(t *testing.T) {
	// Test all three relations between operands: x < y, x == y, x > y.
	tests := []struct {
		name string
		op   symbolic.BinaryOperator
		want [3]bool
	}{
		{"eq", symbolic.EQ, [3]bool{false, true, false}},
		{"ne", symbolic.NE, [3]bool{true, false, true}},
		{"lt", symbolic.LT, [3]bool{true, false, false}},
		{"le", symbolic.LE, [3]bool{true, true, false}},
		{"gt", symbolic.GT, [3]bool{false, false, true}},
		{"ge", symbolic.GE, [3]bool{false, true, true}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tr, ctx := newTestTranslator(t)
			x := symbolic.NewSymbolicVariable("x", symbolic.IntType)
			y := symbolic.NewSymbolicVariable("y", symbolic.IntType)
			value := translate[z3.Bool](t, tr, symbolic.NewBinaryOperation(x, y, tc.op))
			for i, inputs := range [][2]int64{{2, 3}, {3, 3}, {3, 2}} {
				t.Run(fmt.Sprintf("%d_%d", inputs[0], inputs[1]), func(t *testing.T) {
					solver := z3.NewSolver(ctx)
					solver.Assert(intVar(ctx, "x").Eq(intLit(ctx, inputs[0])))
					solver.Assert(intVar(ctx, "y").Eq(intLit(ctx, inputs[1])))
					checkEntailed(t, solver, value.Iff(ctx.FromBool(tc.want[i])))
				})
			}
		})
	}
}

func TestTranslateLogicalOperations(t *testing.T) {
	tests := []struct {
		name  string
		op    symbolic.LogicalOperator
		arity int
		want  func([]bool) bool
	}{
		{"and", symbolic.AND, 3, func(v []bool) bool { return v[0] && v[1] && v[2] }},
		{"or", symbolic.OR, 3, func(v []bool) bool { return v[0] || v[1] || v[2] }},
		{"not", symbolic.NOT, 1, func(v []bool) bool { return !v[0] }},
		{"implies", symbolic.IMPLIES, 2, func(v []bool) bool { return !v[0] || v[1] }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tr, ctx := newTestTranslator(t)
			names := []string{"a", "b", "c"}[:tc.arity]
			operands := make([]symbolic.SymbolicExpression, tc.arity)
			for i, name := range names {
				operands[i] = symbolic.NewSymbolicVariable(name, symbolic.BoolType)
			}
			value := translate[z3.Bool](t, tr, symbolic.NewLogicalOperation(operands, tc.op))
			for mask := 0; mask < 1<<tc.arity; mask++ {
				inputs := make([]bool, tc.arity)
				for i := range inputs {
					inputs[i] = mask&(1<<i) != 0
				}
				t.Run(fmt.Sprint(inputs), func(t *testing.T) {
					solver := z3.NewSolver(ctx)
					for i, name := range names {
						solver.Assert(ctx.BoolConst(name).Iff(ctx.FromBool(inputs[i])))
					}
					checkEntailed(t, solver, value.Iff(ctx.FromBool(tc.want(inputs))))
				})
			}
		})
	}
}

func TestTranslateNestedConstraintsModel(t *testing.T) {
	tr, ctx := newTestTranslator(t)
	x := symbolic.NewSymbolicVariable("x", symbolic.IntType)
	y := symbolic.NewSymbolicVariable("y", symbolic.IntType)
	// (2*x + y == 11) && (y == x - 1). Unique solution: x=4, y=3.
	twiceX := symbolic.NewBinaryOperation(symbolic.NewIntConstant(2), x, symbolic.MUL)
	sum := symbolic.NewBinaryOperation(twiceX, y, symbolic.ADD)
	first := symbolic.NewBinaryOperation(sum, symbolic.NewIntConstant(11), symbolic.EQ)
	xMinusOne := symbolic.NewBinaryOperation(x, symbolic.NewIntConstant(1), symbolic.SUB)
	second := symbolic.NewBinaryOperation(y, xMinusOne, symbolic.EQ)
	expr := symbolic.NewLogicalOperation([]symbolic.SymbolicExpression{first, second}, symbolic.AND)

	solver := z3.NewSolver(ctx)
	solver.Assert(translate[z3.Bool](t, tr, expr))
	checkSAT(t, solver, true)
	model := solver.Model()
	for _, tc := range []struct {
		name string
		want int64
	}{{"x", 4}, {"y", 3}} {
		value, ok := model.Eval(intVar(ctx, tc.name), false).(z3.BV)
		if !ok {
			t.Fatalf("model has no integer value for %s", tc.name)
		}
		got, literal, fits := value.AsInt64()
		if !literal || !fits || got != tc.want {
			t.Errorf("model %s = %v, want %d", tc.name, value, tc.want)
		}
	}
}

func TestTranslateContradiction(t *testing.T) {
	tr, ctx := newTestTranslator(t)
	x := symbolic.NewSymbolicVariable("x", symbolic.IntType)
	zero := symbolic.NewIntConstant(0)
	positive := symbolic.NewBinaryOperation(x, zero, symbolic.GT)
	nonPositive := symbolic.NewBinaryOperation(x, zero, symbolic.LE)
	contradiction := symbolic.NewLogicalOperation([]symbolic.SymbolicExpression{positive, nonPositive}, symbolic.AND)
	solver := z3.NewSolver(ctx)
	solver.Assert(translate[z3.Bool](t, tr, contradiction))
	checkSAT(t, solver, false)
	// Negating the contradiction must be satisfiable.
	solver = z3.NewSolver(ctx)
	negated := symbolic.NewLogicalOperation([]symbolic.SymbolicExpression{contradiction}, symbolic.NOT)
	solver.Assert(translate[z3.Bool](t, tr, negated))
	checkSAT(t, solver, true)
}

func TestTranslatorVariableCacheAndReset(t *testing.T) {
	tr, ctx := newTestTranslator(t)
	x1 := translate[z3.BV](t, tr, symbolic.NewSymbolicVariable("x", symbolic.IntType))
	x2 := translate[z3.BV](t, tr, symbolic.NewSymbolicVariable("x", symbolic.IntType))
	y := translate[z3.BV](t, tr, symbolic.NewSymbolicVariable("y", symbolic.IntType))
	if len(tr.vars) != 2 {
		t.Fatalf("cache size = %d, want 2", len(tr.vars))
	}
	solver := z3.NewSolver(ctx)
	checkEntailed(t, solver, x1.Eq(x2))
	solver.Assert(x1.NE(y))
	checkSAT(t, solver, true)

	tr.Reset()
	if len(tr.vars) != 0 {
		t.Fatalf("cache size after Reset() = %d, want 0", len(tr.vars))
	}
	if tr.GetContext() != ctx {
		t.Fatal("Reset() unexpectedly replaced the context")
	}
	x3 := translate[z3.BV](t, tr, symbolic.NewSymbolicVariable("x", symbolic.IntType))
	if len(tr.vars) != 1 {
		t.Fatalf("cache size after new translation = %d, want 1", len(tr.vars))
	}
	checkEntailed(t, solver, x3.Eq(x1))
}
