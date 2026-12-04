package parse_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/berquerant/ndql/pkg/parse"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type traceVisitor struct {
	events   []string
	skipType string
}

func (v *traceVisitor) Enter(n parse.ASTNode) bool {
	t := fmt.Sprintf("%T", n)
	v.events = append(v.events, "enter:"+t)
	return v.skipType != "" && t == v.skipType
}

func (v *traceVisitor) Leave(n parse.ASTNode) {
	v.events = append(v.events, fmt.Sprintf("leave:%T", n))
}

func TestLookupKeyword(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  parse.TokenType
	}{
		{"select", parse.TokenSelect},
		{"SELECT", parse.TokenSelect},
		{"Select", parse.TokenSelect},
		{"from", parse.TokenFrom},
		{"WHERE", parse.TokenWhere},
		{"as", parse.TokenAs},
		{"and", parse.TokenAnd},
		{"or", parse.TokenOr},
		{"xor", parse.TokenXor},
		{"not", parse.TokenNot},
		{"is", parse.TokenIs},
		{"in", parse.TokenIn},
		{"between", parse.TokenBetween},
		{"like", parse.TokenLike},
		{"regexp", parse.TokenRegexp},
		{"rlike", parse.TokenRegexp},
		{"case", parse.TokenCase},
		{"when", parse.TokenWhen},
		{"then", parse.TokenThen},
		{"else", parse.TokenElse},
		{"end", parse.TokenEnd},
		{"null", parse.TokenNull},
		{"true", parse.TokenTrue},
		{"false", parse.TokenFalse},
		// Built-in function names that must remain identifiers.
		{"if", parse.TokenIdent},
		{"replace", parse.TokenIdent},
		{"trim", parse.TokenIdent},
		{"format", parse.TokenIdent},
		{"k1", parse.TokenIdent},
	} {
		assert.Equal(t, tc.want, parse.LookupKeyword(tc.input), "input=%q", tc.input)
	}
}

func TestEnumStringAndMarshalText(t *testing.T) {
	for tok := parse.TokenIllegal; tok <= parse.TokenFalse; tok++ {
		assert.NotEqual(t, "UNKNOWN", tok.String(), "token=%d", tok)
		b, err := tok.MarshalText()
		require.NoError(t, err)
		assert.Equal(t, tok.String(), string(b))
	}
	assert.Equal(t, "SELECT", parse.TokenSelect.String())
	assert.Equal(t, "UNKNOWN", parse.TokenType(9999).String())

	for k := parse.ValueNull; k <= parse.ValueString; k++ {
		assert.NotEqual(t, "UNKNOWN", k.String(), "valueKind=%d", k)
		b, err := k.MarshalText()
		require.NoError(t, err)
		assert.Equal(t, k.String(), string(b))
	}
	assert.Equal(t, "STRING", parse.ValueString.String())
	assert.Equal(t, "UNKNOWN", parse.ValueKind(9999).String())

	for op := parse.UnaryMinus; op <= parse.UnaryBitNot; op++ {
		assert.NotEqual(t, "UNKNOWN", op.String(), "unaryOp=%d", op)
		b, err := op.MarshalText()
		require.NoError(t, err)
		assert.Equal(t, op.String(), string(b))
	}
	assert.Equal(t, "NOT", parse.UnaryNot.String())
	assert.Equal(t, "UNKNOWN", parse.UnaryOp(9999).String())

	for op := parse.OpAnd; op <= parse.OpGE; op++ {
		assert.NotEqual(t, "UNKNOWN", op.String(), "binaryOp=%d", op)
		b, err := op.MarshalText()
		require.NoError(t, err)
		assert.Equal(t, op.String(), string(b))
	}
	assert.Equal(t, "XOR", parse.OpXor.String())
	assert.Equal(t, "UNKNOWN", parse.BinaryOp(9999).String())
}

func TestASTAcceptAndJSON(t *testing.T) {
	stmt := &parse.SelectStmt{
		Span: parse.Span{Start: 0, End: 100},
		Fields: []*parse.SelectField{
			{Wildcard: true, RawText: "*", Span: parse.Span{Start: 7, End: 8}},
			{
				Alias:   "res",
				RawText: "IF(k1, 1, 2)",
				Span:    parse.Span{Start: 10, End: 29},
				Expr: &parse.FuncCallExpr{
					Name: "IF",
					Args: []parse.ExprNode{
						&parse.ColumnNameExpr{Table: "t1", Name: "k1"},
						&parse.ValueExpr{Kind: parse.ValueInt, IntVal: 1},
						&parse.ParenthesesExpr{
							Expr: &parse.UnaryExpr{
								Op:   parse.UnaryMinus,
								Expr: &parse.ValueExpr{Kind: parse.ValueInt, IntVal: 2},
							},
						},
					},
				},
			},
		},
		From: &parse.FromClause{
			Alias: "t1",
			Subquery: &parse.SelectStmt{
				Fields: []*parse.SelectField{{Wildcard: true}},
			},
		},
		Where: &parse.BinaryExpr{
			Op: parse.OpAnd,
			Left: &parse.CaseExpr{
				Value: &parse.ColumnNameExpr{Name: "k1"},
				WhenClauses: []*parse.WhenClause{
					{
						Expr:   &parse.ValueExpr{Kind: parse.ValueInt, IntVal: 1},
						Result: &parse.IsNullExpr{Expr: &parse.ColumnNameExpr{Name: "k2"}, Not: true},
					},
				},
				Else: &parse.IsTruthExpr{Expr: &parse.ColumnNameExpr{Name: "k3"}, True: true},
			},
			Right: &parse.BinaryExpr{
				Op: parse.OpOr,
				Left: &parse.BetweenExpr{
					Expr:  &parse.ColumnNameExpr{Name: "k1"},
					Left:  &parse.ValueExpr{Kind: parse.ValueInt, IntVal: 0},
					Right: &parse.ValueExpr{Kind: parse.ValueInt, IntVal: 10},
				},
				Right: &parse.BinaryExpr{
					Op: parse.OpOr,
					Left: &parse.InExpr{
						Expr: &parse.ColumnNameExpr{Name: "k1"},
						List: []parse.ExprNode{&parse.ValueExpr{Kind: parse.ValueInt, IntVal: 1}},
					},
					Right: &parse.BinaryExpr{
						Op: parse.OpOr,
						Left: &parse.LikeExpr{
							Expr:    &parse.ColumnNameExpr{Name: "k1"},
							Pattern: &parse.ValueExpr{Kind: parse.ValueString, StrVal: "a%"},
						},
						Right: &parse.RegexpExpr{
							Expr:    &parse.ColumnNameExpr{Name: "k1"},
							Pattern: &parse.ValueExpr{Kind: parse.ValueString, StrVal: "^a"},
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
	assert.Equal(t, parse.Span{Start: 0, End: 100}, stmt.NodeSpan())
	assert.Equal(t, "IF(k1, 1, 2)", stmt.Fields[1].Text())
	fn := stmt.Fields[1].Expr.(*parse.FuncCallExpr)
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
		s   *parse.SelectStmt
		sf  *parse.SelectField
		fc  *parse.FromClause
		ve  *parse.ValueExpr
		ce  *parse.ColumnNameExpr
		pe  *parse.ParenthesesExpr
		ue  *parse.UnaryExpr
		be  *parse.BinaryExpr
		in  *parse.IsNullExpr
		it  *parse.IsTruthExpr
		bt  *parse.BetweenExpr
		ine *parse.InExpr
		le  *parse.LikeExpr
		re  *parse.RegexpExpr
		wc  *parse.WhenClause
		ca  *parse.CaseExpr
		fn  *parse.FuncCallExpr
	)
	for _, n := range []parse.ASTNode{s, sf, fc, ve, ce, pe, ue, be, in, it, bt, ine, le, re, wc, ca, fn} {
		n.Accept(v)
	}
	assert.Empty(t, v.events)

	// Verify non-nil nodes tolerate a nil Visitor without panicking.
	for _, n := range []parse.ASTNode{
		&parse.SelectStmt{},
		&parse.SelectField{},
		&parse.FromClause{},
		&parse.ValueExpr{},
		&parse.ColumnNameExpr{},
		&parse.ParenthesesExpr{},
		&parse.UnaryExpr{},
		&parse.BinaryExpr{},
		&parse.IsNullExpr{},
		&parse.IsTruthExpr{},
		&parse.BetweenExpr{},
		&parse.InExpr{},
		&parse.LikeExpr{},
		&parse.RegexpExpr{},
		&parse.WhenClause{},
		&parse.CaseExpr{},
		&parse.FuncCallExpr{},
	} {
		n.Accept(nil)
	}
}
