package translator

import "symbolic-execution-course/internal/symbolic"

func (zt *Z3Translator) VisitRef(expr *symbolic.Ref) interface{} {
	return expr.Address().Accept(zt)
}
