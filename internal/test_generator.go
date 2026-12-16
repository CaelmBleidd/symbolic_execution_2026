package internal

import (
	"fmt"
	"go/format"
	"math"
	"os"
	"path/filepath"
	"strings"
	"symbolic-execution-course/internal/symbolic"
	"symbolic-execution-course/internal/translator"

	ssabuilder "symbolic-execution-course/internal/ssa"

	"github.com/ebukreev/go-z3/z3"
)

type testCase struct {
	args   []symbolic.SymbolicExpression
	result symbolic.SymbolicExpression
	panics bool
}

// current test generator uses DefaultTestAnalysisConfig with MaxTotalSteps=200
func GenerateTestFile(sourceFile string) string {
	sourceFile, err := filepath.Abs(sourceFile)
	if err != nil {
		panic(err)
	}

	builder := ssabuilder.NewBuilder()

	pkg, err := builder.LoadPackage(filepath.Dir(sourceFile))
	if err != nil {
		panic(err)
	}

	var code strings.Builder

	fmt.Fprintf(&code, "package %s\n\n", pkg.Pkg.Name())
	code.WriteString("import \"testing\"\n\n")

	for _, fn := range ssabuilder.PackageFunctions(pkg) {
		if pkg.Prog.Fset.Position(fn.Pos()).Filename != sourceFile {
			continue
		}

		states := AnalyseFunction(fn, DefaultTestAnalysisConfig())

		index := 0

		for _, state := range states {
			if state.Status != StatusReturned &&
				state.Status != StatusError {
				continue
			}

			tc, err := collectTestCase(state)
			if err != nil {
				panic(err)
			}

			code.WriteString(renderTestCase(fn.Name(), index, tc))
			index++
		}

		fmt.Printf("%s: generated %d tests\n", fn.Name(), index)
	}

	formatted, err := format.Source([]byte(code.String()))
	if err != nil {
		panic(err)
	}

	testFile := strings.TrimSuffix(sourceFile, ".go") + "_test.go"

	if err := os.WriteFile(testFile, formatted, 0644); err != nil {
		panic(err)
	}

	return testFile
}

func collectTestCase(state Interpreter) (testCase, error) {
	if state.Status != StatusReturned && state.Status != StatusError {
		return testCase{}, fmt.Errorf("incomplete execution: %s", state.Status)
	}

	tr := state.Analyser.Z3Translator
	ctx := tr.GetContext().(*z3.Context)
	solver := z3.NewSolver(ctx)

	condition, err := tr.TranslateExpression(state.PathCondition)
	if err != nil {
		return testCase{}, err
	}

	solver.Assert(condition.(z3.Bool))

	sat, err := solver.Check()
	if err != nil {
		return testCase{}, err
	}
	if !sat {
		return testCase{}, fmt.Errorf("unsatisfiable path condition")
	}

	model := solver.Model()
	frame := state.CallStack[0]

	tc := testCase{
		args:   make([]symbolic.SymbolicExpression, len(frame.Function.Params)),
		panics: state.Status == StatusError,
	}

	for i := range frame.Function.Params {
		arg := frame.LocalMemory[parameterKey(i)]

		tc.args[i], err = modelValue(tr, model, arg)
		if err != nil {
			return testCase{}, err
		}
	}

	if !tc.panics && frame.ReturnValue != nil {
		tc.result, err = modelValue(tr, model, frame.ReturnValue)
		if err != nil {
			return testCase{}, err
		}
	}

	return tc, nil
}

func modelValue(tr *translator.Z3Translator, model *z3.Model, expr symbolic.SymbolicExpression) (symbolic.SymbolicExpression, error) {
	translated, err := tr.TranslateExpression(expr)
	if err != nil {
		return nil, err
	}

	value := model.Eval(translated.(z3.Value), true)

	switch v := value.(type) {
	case z3.BV:
		if expr.Type().IsInteger() {
			bits, literal, ok := v.AsUint64()

			if literal && ok {
				return symbolic.NewMachineIntConstant(bits, expr.Type()), nil
			}
		}

	case z3.Bool:
		b, literal := v.AsBool()
		if literal {
			return symbolic.NewBoolConstant(b), nil
		}

	case z3.Float:
		number, literal := v.AsBigFloat()
		if literal {
			if number == nil {
				return symbolic.NewFloatConstant(math.NaN(), expr.Type()), nil
			}

			f, _ := number.Float64()
			return symbolic.NewFloatConstant(f, expr.Type()), nil
		}
	}

	return nil, fmt.Errorf("cannot evaluate %s in model", expr)
}

func renderTestCase(functionName string, index int, tc testCase) string {
	args := make([]string, len(tc.args))

	for i, arg := range tc.args {
		args[i] = arg.String()
	}

	call := functionName + "(" + strings.Join(args, ", ") + ")"

	var body string

	switch {
	case tc.panics:
		body = fmt.Sprintf(`
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()

	%s
`, call)

	case tc.result == nil:
		body = fmt.Sprintf("\t%s\n", call)

	default:
		want := tc.result.String()

		body = fmt.Sprintf(`
	if got := %s; got != %s {
		t.Fatalf("got %%v, want %s", got)
	}
`, call, want, want)
	}

	return fmt.Sprintf(
		"func TestGenerated_%s_%d(t *testing.T) {\n%s}\n\n",
		functionName, index, body,
	)
}
