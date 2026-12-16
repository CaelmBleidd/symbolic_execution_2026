package internal

import (
	"go/format"
	"strings"
	"testing"

	"symbolic-execution-course/internal/symbolic"
)

func TestCollectTestCase(t *testing.T) {
	source := `
package main

func foo(x int, flag bool, y float64, unused bool) float64 {
	if x == -7 && flag && y == 1.5 {
		return y + 1.5
	}
	panic("bad input")
}
`

	var returned, panics int

	for _, state := range Analyse(source, "foo") {
		tc, err := collectTestCase(state)
		if err != nil {
			t.Fatal(err)
		}

		x := tc.args[0].(*symbolic.IntConstant).SignedValue()
		flag := tc.args[1].(*symbolic.BoolConstant).Value
		y := tc.args[2].(*symbolic.FloatConstant).Value

		if _, ok := tc.args[3].(*symbolic.BoolConstant); !ok {
			t.Fatal("missing unconstrained parameter")
		}

		wantReturn := x == -7 && flag && y == 1.5

		if tc.panics == wantReturn {
			t.Fatal("incorrect execution result")
		}

		if tc.panics {
			panics++
			continue
		}

		returned++

		result := tc.result.(*symbolic.FloatConstant).Value
		if result != 3 {
			t.Fatalf("result = %v, want 3", result)
		}
	}

	if returned != 1 || panics != 3 {
		t.Fatalf("returned = %d, panics = %d", returned, panics)
	}
}

func TestRenderTestCase(t *testing.T) {
	tc := testCase{
		args: []symbolic.SymbolicExpression{
			symbolic.NewIntConstant(11),
		},
		result: symbolic.NewIntConstant(12),
	}

	code := renderTestCase("foo", 0, tc)

	if !strings.Contains(code, "foo(11); got != 12") {
		t.Fatalf("unexpected generated code:\n%s", code)
	}

	if _, err := format.Source([]byte("package main\n" + code)); err != nil {
		t.Fatal(err)
	}
}
