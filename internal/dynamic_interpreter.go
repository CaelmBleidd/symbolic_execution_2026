package internal

import (
	"fmt"

	"golang.org/x/tools/go/ssa"
)

func (interpreter *Interpreter) interpretDynamically(element ssa.Instruction) []Interpreter {
	interpreter.Steps++

	switch instr := element.(type) {

	case *ssa.BinOp:
		return interpreter.interpretBinaryOperation(instr)

	case *ssa.UnOp:
		return interpreter.interpretUnaryOperation(instr)

	case *ssa.If:
		return interpreter.interptretIf(instr)

	case *ssa.Jump:
		interpreter.jump(instr.Block().Succs[0])

		return []Interpreter{*interpreter}

	case *ssa.Phi:
		return interpreter.interpretPhi(instr)

	case *ssa.Return:
		return interpreter.interpretReturn(instr)

	case *ssa.Convert:
		return interpreter.interpretConvert(instr)

	case *ssa.ChangeType:
		return interpreter.interpretChangeType(instr)

	case *ssa.MakeInterface:
		return interpreter.interpretMakeInterface(instr)

	case *ssa.Panic:
		return interpreter.stop(StatusError, "explicit panic")

	default:
		return interpreter.stop(
			StatusUnsupported,
			fmt.Sprintf("unsupported instruction: %T", instr),
		)
	}
}
