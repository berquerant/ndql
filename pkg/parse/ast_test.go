package parse

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type traceVisitor struct {
	events   []string
	skipType string
}

func (v *traceVisitor) Enter(n ASTNode) bool {
	t := fmt.Sprintf("%T", n)
	v.events = append(v.events, "enter:"+t)
	return v.skipType != "" && t == v.skipType
}

func (v *traceVisitor) Leave(n ASTNode) {
	v.events = append(v.events, fmt.Sprintf("leave:%T", n))
}

func TestLookupKeyword(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  tokenType
	}{
		{"select", tokenSelect},
		{"SELECT", tokenSelect},
		{"Select", tokenSelect},
		{"from", tokenFrom},
		{"WHERE", tokenWhere},
		{"as", tokenAs},
		{"and", tokenAnd},
		{"or", tokenOr},
		{"xor", tokenXor},
		{"not", tokenNot},
		{"is", tokenIs},
		{"in", tokenIn},
		{"between", tokenBetween},
		{"like", tokenLike},
		{"regexp", tokenRegexp},
		{"rlike", tokenRegexp},
		{"case", tokenCase},
		{"when", tokenWhen},
		{"then", tokenThen},
		{"else", tokenElse},
		{"end", tokenEnd},
		{"null", tokenNull},
		{"true", tokenTrue},
		{"false", tokenFalse},
		// Built-in function names that must remain identifiers.
		{"if", tokenIdent},
		{"replace", tokenIdent},
		{"trim", tokenIdent},
		{"format", tokenIdent},
		{"k1", tokenIdent},
	} {
		assert.Equal(t, tc.want, lookupKeyword(tc.input), "input=%q", tc.input)
	}
}

func TestEnumStringAndMarshalText(t *testing.T) {
	for tok := tokenIllegal; tok <= tokenFalse; tok++ {
		assert.NotEqual(t, "UNKNOWN", tok.String(), "token=%d", tok)
	}
	assert.Equal(t, "SELECT", tokenSelect.String())
	assert.Equal(t, "UNKNOWN", tokenType(9999).String())

	for k := ValueNull; k <= ValueString; k++ {
		assert.NotEqual(t, "UNKNOWN", k.String(), "valueKind=%d", k)
		b, err := k.MarshalText()
		require.NoError(t, err)
		assert.Equal(t, k.String(), string(b))
	}
	assert.Equal(t, "STRING", ValueString.String())
	assert.Equal(t, "UNKNOWN", ValueKind(9999).String())

	for op := UnaryMinus; op <= UnaryBitNot; op++ {
		assert.NotEqual(t, "UNKNOWN", op.String(), "unaryOp=%d", op)
		b, err := op.MarshalText()
		require.NoError(t, err)
		assert.Equal(t, op.String(), string(b))
	}
	assert.Equal(t, "NOT", UnaryNot.String())
	assert.Equal(t, "UNKNOWN", UnaryOp(9999).String())

	for op := OpAnd; op <= OpGE; op++ {
		assert.NotEqual(t, "UNKNOWN", op.String(), "binaryOp=%d", op)
		b, err := op.MarshalText()
		require.NoError(t, err)
		assert.Equal(t, op.String(), string(b))
	}
	assert.Equal(t, "XOR", OpXor.String())
	assert.Equal(t, "UNKNOWN", BinaryOp(9999).String())
}

func TestASTAcceptAndJSON(t *testing.T) {
	stmt := &SelectStmt{
		Span: Span{Start: 0, End: 100},
		Fields: []*SelectField{
			{Wildcard: true, RawText: "*", Span: Span{Start: 7, End: 8}},
			{
				Alias:   "res",
				RawText: "IF(k1, 1, 2)",
				Span:    Span{Start: 10, End: 29},
				Expr: &FuncCallExpr{
					Name: "IF",
					Args: []ExprNode{
						&ColumnNameExpr{Table: "t1", Name: "k1"},
						&ValueExpr{Kind: ValueInt, IntVal: 1},
						&ParenthesesExpr{
							Expr: &UnaryExpr{
								Op:   UnaryMinus,
								Expr: &ValueExpr{Kind: ValueInt, IntVal: 2},
							},
						},
					},
				},
			},
		},
		From: &FromClause{
			Alias: "t1",
			Subquery: &SelectStmt{
				Fields: []*SelectField{{Wildcard: true}},
			},
		},
		Where: &BinaryExpr{
			Op: OpAnd,
			Left: &CaseExpr{
				Value: &ColumnNameExpr{Name: "k1"},
				WhenClauses: []*WhenClause{
					{
						Expr:   &ValueExpr{Kind: ValueInt, IntVal: 1},
						Result: &IsNullExpr{Expr: &ColumnNameExpr{Name: "k2"}, Not: true},
					},
				},
				Else: &IsTruthExpr{Expr: &ColumnNameExpr{Name: "k3"}, True: true},
			},
			Right: &BinaryExpr{
				Op: OpOr,
				Left: &BetweenExpr{
					Expr:  &ColumnNameExpr{Name: "k1"},
					Left:  &ValueExpr{Kind: ValueInt, IntVal: 0},
					Right: &ValueExpr{Kind: ValueInt, IntVal: 10},
				},
				Right: &BinaryExpr{
					Op: OpOr,
					Left: &InExpr{
						Expr: &ColumnNameExpr{Name: "k1"},
						List: []ExprNode{&ValueExpr{Kind: ValueInt, IntVal: 1}},
					},
					Right: &BinaryExpr{
						Op: OpOr,
						Left: &LikeExpr{
							Expr:    &ColumnNameExpr{Name: "k1"},
							Pattern: &ValueExpr{Kind: ValueString, StrVal: "a%"},
						},
						Right: &RegexpExpr{
							Expr:    &ColumnNameExpr{Name: "k1"},
							Pattern: &ValueExpr{Kind: ValueString, StrVal: "^a"},
						},
					},
				},
			},
		},
	}

	// Verify traversal visits all nodes and balances Enter/Leave.
	v := &traceVisitor{}
	stmt.Accept(v)
	require.NotEmpty(t, v.events)
	assert.Equal(t, "enter:*parse.SelectStmt", v.events[0])
	assert.Equal(t, "leave:*parse.SelectStmt", v.events[len(v.events)-1])
	assert.Equal(t, 0, len(v.events)%2)

	// Verify skipChildren skips subtree while still invoking Leave.
	vSkip := &traceVisitor{skipType: "*parse.SelectStmt"}
	stmt.Accept(vSkip)
	assert.Equal(t, []string{"enter:*parse.SelectStmt", "leave:*parse.SelectStmt"}, vSkip.events)

	// Verify helper methods.
	assert.Equal(t, Span{Start: 0, End: 100}, stmt.NodeSpan())
	assert.Equal(t, "IF(k1, 1, 2)", stmt.Fields[1].Text())
	fn := stmt.Fields[1].Expr.(*FuncCallExpr)
	assert.Equal(t, "if", fn.LowerName())

	// Verify JSON serialization for DumpModeVerbose compatibility.
	b, err := json.Marshal(stmt)
	require.NoError(t, err)
	assert.Contains(t, string(b), `"raw_text":"IF(k1, 1, 2)"`)
	assert.Contains(t, string(b), `"kind":"INT"`)
	assert.Contains(t, string(b), `"op":"AND"`)
	assert.Contains(t, string(b), `"op":"-"`)
}

func TestASTAcceptNilSafety(t *testing.T) {
	v := &traceVisitor{}
	var (
		s   *SelectStmt
		sf  *SelectField
		fc  *FromClause
		ve  *ValueExpr
		ce  *ColumnNameExpr
		pe  *ParenthesesExpr
		ue  *UnaryExpr
		be  *BinaryExpr
		in  *IsNullExpr
		it  *IsTruthExpr
		bt  *BetweenExpr
		ine *InExpr
		le  *LikeExpr
		re  *RegexpExpr
		wc  *WhenClause
		ca  *CaseExpr
		fn  *FuncCallExpr
	)
	for _, n := range []ASTNode{s, sf, fc, ve, ce, pe, ue, be, in, it, bt, ine, le, re, wc, ca, fn} {
		n.Accept(v)
	}
	assert.Empty(t, v.events)

	// Verify non-nil nodes tolerate a nil Visitor without panicking.
	for _, n := range []ASTNode{
		&SelectStmt{},
		&SelectField{},
		&FromClause{},
		&ValueExpr{},
		&ColumnNameExpr{},
		&ParenthesesExpr{},
		&UnaryExpr{},
		&BinaryExpr{},
		&IsNullExpr{},
		&IsTruthExpr{},
		&BetweenExpr{},
		&InExpr{},
		&LikeExpr{},
		&RegexpExpr{},
		&WhenClause{},
		&CaseExpr{},
		&FuncCallExpr{},
	} {
		n.Accept(nil)
	}
}
