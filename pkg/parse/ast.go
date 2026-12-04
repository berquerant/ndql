package parse

import "strings"

// Visitor receives Enter and Leave callbacks while traversing an ASTNode tree.
// If Enter returns skipChildren as true, the node's children are not visited,
// but Leave is still invoked for the node.
type Visitor interface {
	Enter(n ASTNode) (skipChildren bool)
	Leave(n ASTNode)
}

// ASTNode is implemented by every node in the SQL abstract syntax tree.
type ASTNode interface {
	Accept(v Visitor)
	NodeSpan() Span
}

// StmtNode is implemented by top-level SQL statement nodes.
type StmtNode interface {
	ASTNode
	stmtNode()
}

// ExprNode is implemented by SQL expression nodes.
type ExprNode interface {
	ASTNode
	exprNode()
}

// SelectStmt represents a SQL SELECT statement with optional FROM and WHERE clauses.
type SelectStmt struct {
	Fields []*SelectField `json:"fields"`
	From   *FromClause    `json:"from,omitempty"`
	Where  ExprNode       `json:"where,omitempty"`
	Span   Span           `json:"span"`
}

func (*SelectStmt) stmtNode() {}

// NodeSpan returns the source byte span of the statement.
func (s *SelectStmt) NodeSpan() Span { return s.Span }

// Accept traverses the SelectStmt and its child nodes.
func (s *SelectStmt) Accept(v Visitor) {
	if s == nil || v == nil {
		return
	}
	if !v.Enter(s) {
		for _, f := range s.Fields {
			if f != nil {
				f.Accept(v)
			}
		}
		if s.From != nil {
			s.From.Accept(v)
		}
		if s.Where != nil {
			s.Where.Accept(v)
		}
	}
	v.Leave(s)
}

// SelectField represents a single item in a SELECT projection list (`*` or `expr [AS alias]`).
type SelectField struct {
	Wildcard bool     `json:"wildcard,omitempty"`
	Expr     ExprNode `json:"expr,omitempty"`
	Alias    string   `json:"alias,omitempty"`
	RawText  string   `json:"raw_text,omitempty"`
	Span     Span     `json:"span"`
}

// NodeSpan returns the source byte span of the select field.
func (f *SelectField) NodeSpan() Span { return f.Span }

// Text returns the original source text of the field expression, used as the default output column name.
func (f *SelectField) Text() string { return f.RawText }

// Accept traverses the SelectField and its expression.
func (f *SelectField) Accept(v Visitor) {
	if f == nil || v == nil {
		return
	}
	if !v.Enter(f) {
		if f.Expr != nil {
			f.Expr.Accept(v)
		}
	}
	v.Leave(f)
}

// FromClause represents a `FROM (SELECT ...) [AS alias]` subquery source.
type FromClause struct {
	Subquery *SelectStmt `json:"subquery"`
	Alias    string      `json:"alias,omitempty"`
	Span     Span        `json:"span"`
}

// NodeSpan returns the source byte span of the FROM clause.
func (f *FromClause) NodeSpan() Span { return f.Span }

// Accept traverses the FromClause and its subquery.
func (f *FromClause) Accept(v Visitor) {
	if f == nil || v == nil {
		return
	}
	if !v.Enter(f) {
		if f.Subquery != nil {
			f.Subquery.Accept(v)
		}
	}
	v.Leave(f)
}

// ValueKind discriminates the literal type stored in a ValueExpr.
type ValueKind int

const (
	ValueNull ValueKind = iota
	ValueBool
	ValueInt
	ValueUint
	ValueFloat
	ValueString
)

var valueKindNames = map[ValueKind]string{
	ValueNull:   "NULL",
	ValueBool:   "BOOL",
	ValueInt:    "INT",
	ValueUint:   "UINT",
	ValueFloat:  "FLOAT",
	ValueString: "STRING",
}

// String returns a human-readable representation of the value kind.
func (k ValueKind) String() string {
	if s, ok := valueKindNames[k]; ok {
		return s
	}
	return "UNKNOWN"
}

// MarshalText encodes the value kind as its string name for text and JSON serialization.
func (k ValueKind) MarshalText() ([]byte, error) {
	return []byte(k.String()), nil
}

// ValueExpr represents a SQL literal value (NULL, boolean, integer, float, or string).
type ValueExpr struct {
	Kind     ValueKind `json:"kind"`
	BoolVal  bool      `json:"bool_val,omitempty"`
	IntVal   int64     `json:"int_val,omitempty"`
	UintVal  uint64    `json:"uint_val,omitempty"`
	FloatVal float64   `json:"float_val,omitempty"`
	StrVal   string    `json:"str_val,omitempty"`
	Span     Span      `json:"span"`
}

func (*ValueExpr) exprNode() {}

// NodeSpan returns the source byte span of the literal.
func (e *ValueExpr) NodeSpan() Span { return e.Span }

// Accept visits the ValueExpr leaf node.
func (e *ValueExpr) Accept(v Visitor) {
	if e == nil || v == nil {
		return
	}
	_ = v.Enter(e)
	v.Leave(e)
}

// ColumnNameExpr represents a column reference (`column` or `table.column`).
type ColumnNameExpr struct {
	Table string `json:"table,omitempty"`
	Name  string `json:"name"`
	Span  Span   `json:"span"`
}

func (*ColumnNameExpr) exprNode() {}

// NodeSpan returns the source byte span of the column reference.
func (e *ColumnNameExpr) NodeSpan() Span { return e.Span }

// Accept visits the ColumnNameExpr leaf node.
func (e *ColumnNameExpr) Accept(v Visitor) {
	if e == nil || v == nil {
		return
	}
	_ = v.Enter(e)
	v.Leave(e)
}

// ParenthesesExpr represents a parenthesized expression `(expr)`.
type ParenthesesExpr struct {
	Expr ExprNode `json:"expr"`
	Span Span     `json:"span"`
}

func (*ParenthesesExpr) exprNode() {}

// NodeSpan returns the source byte span of the parenthesized expression.
func (e *ParenthesesExpr) NodeSpan() Span { return e.Span }

// Accept traverses the ParenthesesExpr and its inner expression.
func (e *ParenthesesExpr) Accept(v Visitor) {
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

// UnaryOp identifies a unary prefix operator.
type UnaryOp int

const (
	UnaryMinus  UnaryOp = iota // -
	UnaryNot                   // NOT
	UnaryBitNot                // ~
)

var unaryOpNames = map[UnaryOp]string{
	UnaryMinus:  "-",
	UnaryNot:    "NOT",
	UnaryBitNot: "~",
}

// String returns a human-readable representation of the unary operator.
func (op UnaryOp) String() string {
	if s, ok := unaryOpNames[op]; ok {
		return s
	}
	return "UNKNOWN"
}

// MarshalText encodes the unary operator as its string name for text and JSON serialization.
func (op UnaryOp) MarshalText() ([]byte, error) {
	return []byte(op.String()), nil
}

// UnaryExpr represents a unary operation (`-expr`, `NOT expr`, `~expr`).
type UnaryExpr struct {
	Op   UnaryOp  `json:"op"`
	Expr ExprNode `json:"expr"`
	Span Span     `json:"span"`
}

func (*UnaryExpr) exprNode() {}

// NodeSpan returns the source byte span of the unary expression.
func (e *UnaryExpr) NodeSpan() Span { return e.Span }

// Accept traverses the UnaryExpr and its operand.
func (e *UnaryExpr) Accept(v Visitor) {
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

// BinaryOp identifies a binary infix operator.
type BinaryOp int

const (
	OpAnd BinaryOp = iota
	OpOr
	OpXor
	OpPlus
	OpMinus
	OpMul
	OpDiv
	OpMod
	OpLShift
	OpRShift
	OpEQ
	OpNE
	OpLT
	OpLE
	OpGT
	OpGE
)

var binaryOpNames = map[BinaryOp]string{
	OpAnd:    "AND",
	OpOr:     "OR",
	OpXor:    "XOR",
	OpPlus:   "+",
	OpMinus:  "-",
	OpMul:    "*",
	OpDiv:    "/",
	OpMod:    "%",
	OpLShift: "<<",
	OpRShift: ">>",
	OpEQ:     "=",
	OpNE:     "<>",
	OpLT:     "<",
	OpLE:     "<=",
	OpGT:     ">",
	OpGE:     ">=",
}

// String returns a human-readable representation of the binary operator.
func (op BinaryOp) String() string {
	if s, ok := binaryOpNames[op]; ok {
		return s
	}
	return "UNKNOWN"
}

// MarshalText encodes the binary operator as its string name for text and JSON serialization.
func (op BinaryOp) MarshalText() ([]byte, error) {
	return []byte(op.String()), nil
}

// BinaryExpr represents a binary infix operation (`left op right`).
type BinaryExpr struct {
	Op    BinaryOp `json:"op"`
	Left  ExprNode `json:"left"`
	Right ExprNode `json:"right"`
	Span  Span     `json:"span"`
}

func (*BinaryExpr) exprNode() {}

// NodeSpan returns the source byte span of the binary expression.
func (e *BinaryExpr) NodeSpan() Span { return e.Span }

// Accept traverses the BinaryExpr and its left and right operands.
func (e *BinaryExpr) Accept(v Visitor) {
	if e == nil || v == nil {
		return
	}
	if !v.Enter(e) {
		if e.Left != nil {
			e.Left.Accept(v)
		}
		if e.Right != nil {
			e.Right.Accept(v)
		}
	}
	v.Leave(e)
}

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
