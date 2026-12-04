package parse

import "strings"

// IsNullExpr represents `expr IS [NOT] NULL`.
type IsNullExpr struct {
	Expr ExprNode `json:"expr"`
	Not  bool     `json:"not,omitempty"`
	Span Span     `json:"span"`
}

func (*IsNullExpr) exprNode() {}

// NodeSpan returns the source byte span of the IS NULL expression.
func (e *IsNullExpr) NodeSpan() Span { return e.Span }

// Accept traverses the IsNullExpr and its operand.
func (e *IsNullExpr) Accept(v Visitor) {
	if e == nil || v == nil {
		return
	}
	if !v.Enter(e) {
		if e.Expr != nil {
			e.Expr.Accept(v)
		}
	}
	v.Leave(e)
}

// IsTruthExpr represents `expr IS [NOT] TRUE` or `expr IS [NOT] FALSE`.
type IsTruthExpr struct {
	Expr ExprNode `json:"expr"`
	Not  bool     `json:"not,omitempty"`
	True bool     `json:"true"`
	Span Span     `json:"span"`
}

func (*IsTruthExpr) exprNode() {}

// NodeSpan returns the source byte span of the IS TRUE/FALSE expression.
func (e *IsTruthExpr) NodeSpan() Span { return e.Span }

// Accept traverses the IsTruthExpr and its operand.
func (e *IsTruthExpr) Accept(v Visitor) {
	if e == nil || v == nil {
		return
	}
	if !v.Enter(e) {
		if e.Expr != nil {
			e.Expr.Accept(v)
		}
	}
	v.Leave(e)
}

// BetweenExpr represents `expr [NOT] BETWEEN left AND right`.
type BetweenExpr struct {
	Expr  ExprNode `json:"expr"`
	Left  ExprNode `json:"left"`
	Right ExprNode `json:"right"`
	Not   bool     `json:"not,omitempty"`
	Span  Span     `json:"span"`
}

func (*BetweenExpr) exprNode() {}

// NodeSpan returns the source byte span of the BETWEEN expression.
func (e *BetweenExpr) NodeSpan() Span { return e.Span }

// Accept traverses the BetweenExpr and its target and bound expressions.
func (e *BetweenExpr) Accept(v Visitor) {
	if e == nil || v == nil {
		return
	}
	if !v.Enter(e) {
		if e.Expr != nil {
			e.Expr.Accept(v)
		}
		if e.Left != nil {
			e.Left.Accept(v)
		}
		if e.Right != nil {
			e.Right.Accept(v)
		}
	}
	v.Leave(e)
}

// InExpr represents `expr [NOT] IN (list...)`.
type InExpr struct {
	Expr ExprNode   `json:"expr"`
	List []ExprNode `json:"list"`
	Not  bool       `json:"not,omitempty"`
	Span Span       `json:"span"`
}

func (*InExpr) exprNode() {}

// NodeSpan returns the source byte span of the IN expression.
func (e *InExpr) NodeSpan() Span { return e.Span }

// Accept traverses the InExpr, its target expression, and each list item.
func (e *InExpr) Accept(v Visitor) {
	if e == nil || v == nil {
		return
	}
	if !v.Enter(e) {
		if e.Expr != nil {
			e.Expr.Accept(v)
		}
		for _, item := range e.List {
			if item != nil {
				item.Accept(v)
			}
		}
	}
	v.Leave(e)
}

// LikeExpr represents `expr [NOT] LIKE pattern`.
type LikeExpr struct {
	Expr    ExprNode `json:"expr"`
	Pattern ExprNode `json:"pattern"`
	Not     bool     `json:"not,omitempty"`
	Span    Span     `json:"span"`
}

func (*LikeExpr) exprNode() {}

// NodeSpan returns the source byte span of the LIKE expression.
func (e *LikeExpr) NodeSpan() Span { return e.Span }

// Accept traverses the LikeExpr, its target expression, and its pattern.
func (e *LikeExpr) Accept(v Visitor) {
	if e == nil || v == nil {
		return
	}
	if !v.Enter(e) {
		if e.Expr != nil {
			e.Expr.Accept(v)
		}
		if e.Pattern != nil {
			e.Pattern.Accept(v)
		}
	}
	v.Leave(e)
}

// RegexpExpr represents `expr [NOT] REGEXP pattern` (or `RLIKE`).
type RegexpExpr struct {
	Expr    ExprNode `json:"expr"`
	Pattern ExprNode `json:"pattern"`
	Not     bool     `json:"not,omitempty"`
	Span    Span     `json:"span"`
}

func (*RegexpExpr) exprNode() {}

// NodeSpan returns the source byte span of the REGEXP expression.
func (e *RegexpExpr) NodeSpan() Span { return e.Span }

// Accept traverses the RegexpExpr, its target expression, and its pattern.
func (e *RegexpExpr) Accept(v Visitor) {
	if e == nil || v == nil {
		return
	}
	if !v.Enter(e) {
		if e.Expr != nil {
			e.Expr.Accept(v)
		}
		if e.Pattern != nil {
			e.Pattern.Accept(v)
		}
	}
	v.Leave(e)
}

// WhenClause represents a single `WHEN expr THEN result` branch inside a CaseExpr.
type WhenClause struct {
	Expr   ExprNode `json:"expr"`
	Result ExprNode `json:"result"`
	Span   Span     `json:"span"`
}

// NodeSpan returns the source byte span of the WHEN clause.
func (w *WhenClause) NodeSpan() Span { return w.Span }

// Accept traverses the WhenClause and its condition and result expressions.
func (w *WhenClause) Accept(v Visitor) {
	if w == nil || v == nil {
		return
	}
	if !v.Enter(w) {
		if w.Expr != nil {
			w.Expr.Accept(v)
		}
		if w.Result != nil {
			w.Result.Accept(v)
		}
	}
	v.Leave(w)
}

// CaseExpr represents `CASE [value] WHEN ... THEN ... [ELSE ...] END`.
type CaseExpr struct {
	Value       ExprNode      `json:"value,omitempty"`
	WhenClauses []*WhenClause `json:"when_clauses"`
	Else        ExprNode      `json:"else,omitempty"`
	Span        Span          `json:"span"`
}

func (*CaseExpr) exprNode() {}

// NodeSpan returns the source byte span of the CASE expression.
func (e *CaseExpr) NodeSpan() Span { return e.Span }

// Accept traverses the CaseExpr, its optional switch value, WHEN clauses, and optional ELSE expression.
func (e *CaseExpr) Accept(v Visitor) {
	if e == nil || v == nil {
		return
	}
	if !v.Enter(e) {
		if e.Value != nil {
			e.Value.Accept(v)
		}
		for _, w := range e.WhenClauses {
			if w != nil {
				w.Accept(v)
			}
		}
		if e.Else != nil {
			e.Else.Accept(v)
		}
	}
	v.Leave(e)
}

// FuncCallExpr represents a SQL function invocation `name(args...)`.
type FuncCallExpr struct {
	Name string     `json:"name"`
	Args []ExprNode `json:"args,omitempty"`
	Span Span       `json:"span"`
}

func (*FuncCallExpr) exprNode() {}

// NodeSpan returns the source byte span of the function call.
func (e *FuncCallExpr) NodeSpan() Span { return e.Span }

// LowerName returns the lowercase function name for case-insensitive dispatch.
func (e *FuncCallExpr) LowerName() string { return strings.ToLower(e.Name) }

// Accept traverses the FuncCallExpr and each argument expression.
func (e *FuncCallExpr) Accept(v Visitor) {
	if e == nil || v == nil {
		return
	}
	if !v.Enter(e) {
		for _, arg := range e.Args {
			if arg != nil {
				arg.Accept(v)
			}
		}
	}
	v.Leave(e)
}
