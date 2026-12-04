package parse_test

import (
	"math"
	"strings"
	"testing"

	"github.com/berquerant/ndql/pkg/parse"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func parseOneSelect(t *testing.T, query string) *parse.SelectStmt {
	t.Helper()
	stmts, err := parse.ParseSQL(query)
	require.NoError(t, err, "query=%q", query)
	require.Len(t, stmts, 1, "query=%q", query)
	sel, ok := stmts[0].(*parse.SelectStmt)
	require.True(t, ok, "expected *parse.SelectStmt")
	return sel
}

func TestParseSQLSelectBasics(t *testing.T) {
	t.Run("select star without from", func(t *testing.T) {
		sel := parseOneSelect(t, "select *")
		require.Len(t, sel.Fields, 1)
		assert.True(t, sel.Fields[0].Wildcard)
		assert.Equal(t, "*", sel.Fields[0].Text())
		assert.Nil(t, sel.From)
		assert.Nil(t, sel.Where)
	})

	t.Run("select star with where and no from", func(t *testing.T) {
		sel := parseOneSelect(t, "select * where k1 > 0")
		require.Len(t, sel.Fields, 1)
		assert.True(t, sel.Fields[0].Wildcard)
		assert.Nil(t, sel.From)
		bin, ok := sel.Where.(*parse.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.OpGT, bin.Op)
	})

	t.Run("from subquery with and without alias", func(t *testing.T) {
		sel := parseOneSelect(t, "select t1.k1 as k10 from (select *) as t1")
		require.Len(t, sel.Fields, 1)
		assert.Equal(t, "k10", sel.Fields[0].Alias)
		col, ok := sel.Fields[0].Expr.(*parse.ColumnNameExpr)
		require.True(t, ok)
		assert.Equal(t, "t1", col.Table)
		assert.Equal(t, "k1", col.Name)
		require.NotNil(t, sel.From)
		assert.Equal(t, "t1", sel.From.Alias)
		require.NotNil(t, sel.From.Subquery)

		selNoAlias := parseOneSelect(t, "select * from (select k1)")
		require.NotNil(t, selNoAlias.From)
		assert.Empty(t, selNoAlias.From.Alias)

		selBareAlias := parseOneSelect(t, "select k1 a from (select k1) t1")
		assert.Equal(t, "a", selBareAlias.Fields[0].Alias)
		assert.Equal(t, "t1", selBareAlias.From.Alias)

		selNested := parseOneSelect(t, "select * from (select k1 from (select *) as inner_t) as outer_t")
		require.NotNil(t, selNested.From)
		assert.Equal(t, "outer_t", selNested.From.Alias)
		require.NotNil(t, selNested.From.Subquery.From)
		assert.Equal(t, "inner_t", selNested.From.Subquery.From.Alias)
	})

	t.Run("multiple statements and empty statements", func(t *testing.T) {
		stmts, err := parse.ParseSQL("; select 1; select 2 ; ;")
		require.NoError(t, err)
		require.Len(t, stmts, 2)

		empty, err := parse.ParseSQL("  -- comment only\n ; ")
		require.NoError(t, err)
		assert.Empty(t, empty)
	})

	t.Run("select field raw text", func(t *testing.T) {
		sel := parseOneSelect(t, `select k1 regexp 'foo', k1 like 'fo.' as k2`)
		require.Len(t, sel.Fields, 2)
		assert.Equal(t, `k1 regexp 'foo'`, sel.Fields[0].Text())
		assert.Empty(t, sel.Fields[0].Alias)
		assert.Equal(t, `k1 like 'fo.'`, sel.Fields[1].Text())
		assert.Equal(t, "k2", sel.Fields[1].Alias)
	})
}

func TestParseSQLPrecedence(t *testing.T) {
	t.Run("arithmetic precedence", func(t *testing.T) {
		// 1 + 2 * 3 -> 1 + (2 * 3)
		sel := parseOneSelect(t, "select 1 + 2 * 3")
		add, ok := sel.Fields[0].Expr.(*parse.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.OpPlus, add.Op)
		mul, ok := add.Right.(*parse.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.OpMul, mul.Op)
	})

	t.Run("logical precedence OR < XOR < AND", func(t *testing.T) {
		// a OR b XOR c AND d -> a OR (b XOR (c AND d))
		sel := parseOneSelect(t, "select a or b xor c and d")
		orExpr, ok := sel.Fields[0].Expr.(*parse.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.OpOr, orExpr.Op)
		xorExpr, ok := orExpr.Right.(*parse.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.OpXor, xorExpr.Op)
		andExpr, ok := xorExpr.Right.(*parse.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.OpAnd, andExpr.Op)
	})

	t.Run("NOT precedence between AND and comparison", func(t *testing.T) {
		// NOT a = 1 AND b -> (NOT (a = 1)) AND b
		sel := parseOneSelect(t, "select not a = 1 and b")
		andExpr, ok := sel.Fields[0].Expr.(*parse.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.OpAnd, andExpr.Op)
		notExpr, ok := andExpr.Left.(*parse.UnaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.UnaryNot, notExpr.Op)
		eqExpr, ok := notExpr.Expr.(*parse.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.OpEQ, eqExpr.Op)
	})

	t.Run("BETWEEN AND does not swallow outer logical AND", func(t *testing.T) {
		sel := parseOneSelect(t, "select k1 between 1 + 1 and 2 * 3 and k2 > 0")
		andExpr, ok := sel.Fields[0].Expr.(*parse.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.OpAnd, andExpr.Op)
		bt, ok := andExpr.Left.(*parse.BetweenExpr)
		require.True(t, ok)
		assert.False(t, bt.Not)
		assert.IsType(t, &parse.BinaryExpr{}, bt.Left)
		assert.IsType(t, &parse.BinaryExpr{}, bt.Right)
		gt, ok := andExpr.Right.(*parse.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.OpGT, gt.Op)
	})

	t.Run("unary minus binds tighter than add and shift", func(t *testing.T) {
		sel := parseOneSelect(t, "select -k1 + 2, ~k1 << 1")
		add, ok := sel.Fields[0].Expr.(*parse.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.OpPlus, add.Op)
		assert.IsType(t, &parse.UnaryExpr{}, add.Left)

		sh, ok := sel.Fields[1].Expr.(*parse.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.OpLShift, sh.Op)
		assert.IsType(t, &parse.UnaryExpr{}, sh.Left)
	})

	t.Run("chained unary operators", func(t *testing.T) {
		sel := parseOneSelect(t, "select not not k1, --k1")
		outerNot, ok := sel.Fields[0].Expr.(*parse.UnaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.UnaryNot, outerNot.Op)
		innerNot, ok := outerNot.Expr.(*parse.UnaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.UnaryNot, innerNot.Op)

		outerMinus, ok := sel.Fields[1].Expr.(*parse.UnaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.UnaryMinus, outerMinus.Op)
		innerMinus, ok := outerMinus.Expr.(*parse.UnaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.UnaryMinus, innerMinus.Op)
	})

	t.Run("left associativity and shift vs add precedence", func(t *testing.T) {
		// 1 - 2 - 3 -> (1 - 2) - 3
		sel := parseOneSelect(t, "select 1 - 2 - 3, 1 + 2 << 3")
		outerSub, ok := sel.Fields[0].Expr.(*parse.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.OpMinus, outerSub.Op)
		innerSub, ok := outerSub.Left.(*parse.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.OpMinus, innerSub.Op)
		assert.Equal(t, int64(3), outerSub.Right.(*parse.ValueExpr).IntVal)

		// 1 + 2 << 3 -> (1 + 2) << 3
		shift, ok := sel.Fields[1].Expr.(*parse.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.OpLShift, shift.Op)
		add, ok := shift.Left.(*parse.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, parse.OpPlus, add.Op)
		assert.Equal(t, int64(3), shift.Right.(*parse.ValueExpr).IntVal)
	})
}

func TestParseSQLPredicatesAndCase(t *testing.T) {
	t.Run("IS NULL and IS TRUE/FALSE", func(t *testing.T) {
		sel := parseOneSelect(t, "select k1 is null, k1 is not null, k1 is true, k1 is not true, k1 is false, k1 is not false")
		require.Len(t, sel.Fields, 6)

		isN := sel.Fields[0].Expr.(*parse.IsNullExpr)
		assert.False(t, isN.Not)
		isNN := sel.Fields[1].Expr.(*parse.IsNullExpr)
		assert.True(t, isNN.Not)

		isT := sel.Fields[2].Expr.(*parse.IsTruthExpr)
		assert.True(t, isT.True)
		assert.False(t, isT.Not)

		isNT := sel.Fields[3].Expr.(*parse.IsTruthExpr)
		assert.True(t, isNT.True)
		assert.True(t, isNT.Not)

		isF := sel.Fields[4].Expr.(*parse.IsTruthExpr)
		assert.False(t, isF.True)
		assert.False(t, isF.Not)

		isNF := sel.Fields[5].Expr.(*parse.IsTruthExpr)
		assert.False(t, isNF.True)
		assert.True(t, isNF.Not)
	})

	t.Run("IN, BETWEEN, LIKE, REGEXP with NOT", func(t *testing.T) {
		sel := parseOneSelect(t, `select k1 in (1, 2), k1 not in (3), k1 not between 0 and 1, k1 not like 'a%', k1 not regexp '^a', k1 rlike 'b'`)
		require.Len(t, sel.Fields, 6)

		in1 := sel.Fields[0].Expr.(*parse.InExpr)
		assert.False(t, in1.Not)
		assert.Len(t, in1.List, 2)

		in2 := sel.Fields[1].Expr.(*parse.InExpr)
		assert.True(t, in2.Not)

		bt := sel.Fields[2].Expr.(*parse.BetweenExpr)
		assert.True(t, bt.Not)

		lk := sel.Fields[3].Expr.(*parse.LikeExpr)
		assert.True(t, lk.Not)

		rx := sel.Fields[4].Expr.(*parse.RegexpExpr)
		assert.True(t, rx.Not)

		rl := sel.Fields[5].Expr.(*parse.RegexpExpr)
		assert.False(t, rl.Not)
	})

	t.Run("CASE with and without switch value", func(t *testing.T) {
		sel := parseOneSelect(t, `select case k1 when 1 then "one" else "other" end, case when k1 > 0 then 1 end`)
		require.Len(t, sel.Fields, 2)

		c1 := sel.Fields[0].Expr.(*parse.CaseExpr)
		assert.NotNil(t, c1.Value)
		require.Len(t, c1.WhenClauses, 1)
		assert.NotNil(t, c1.Else)

		c2 := sel.Fields[1].Expr.(*parse.CaseExpr)
		assert.Nil(t, c2.Value)
		require.Len(t, c2.WhenClauses, 1)
		assert.Nil(t, c2.Else)
	})

	t.Run("literals and functions", func(t *testing.T) {
		sel := parseOneSelect(t, `select null, true, false, 42, 18446744073709551615, 99999999999999999999999, 1.5, "str", e(), if(k1 > 0, 1, 2), replace(k1, "a", "b"), trim(k1), format("%d", k1)`)
		require.Len(t, sel.Fields, 13)

		assert.Equal(t, parse.ValueNull, sel.Fields[0].Expr.(*parse.ValueExpr).Kind)
		assert.True(t, sel.Fields[1].Expr.(*parse.ValueExpr).BoolVal)
		assert.False(t, sel.Fields[2].Expr.(*parse.ValueExpr).BoolVal)
		assert.Equal(t, int64(42), sel.Fields[3].Expr.(*parse.ValueExpr).IntVal)
		assert.Equal(t, uint64(math.MaxUint64), sel.Fields[4].Expr.(*parse.ValueExpr).UintVal)
		assert.Equal(t, parse.ValueFloat, sel.Fields[5].Expr.(*parse.ValueExpr).Kind)
		assert.Equal(t, 1.5, sel.Fields[6].Expr.(*parse.ValueExpr).FloatVal)
		assert.Equal(t, "str", sel.Fields[7].Expr.(*parse.ValueExpr).StrVal)
		assert.Empty(t, sel.Fields[8].Expr.(*parse.FuncCallExpr).Args)
		assert.Equal(t, "if", sel.Fields[9].Expr.(*parse.FuncCallExpr).LowerName())
		assert.Equal(t, "replace", sel.Fields[10].Expr.(*parse.FuncCallExpr).LowerName())
		assert.Equal(t, "trim", sel.Fields[11].Expr.(*parse.FuncCallExpr).LowerName())
		assert.Equal(t, "format", sel.Fields[12].Expr.(*parse.FuncCallExpr).LowerName())
	})
}

func TestParseSQLErrors(t *testing.T) {
	for _, tc := range []struct {
		title string
		query string
	}{
		{"unsupported statement", "DELETE FROM t1"},
		{"illegal token", "SELECT @k1"},
		{"trailing garbage", "SELECT k1 FROM (SELECT *) t1 EXTRA"},
		{"missing alias after AS", "SELECT k1 AS 123"},
		{"FROM without paren", "SELECT * FROM t1"},
		{"FROM without SELECT", "SELECT * FROM (1)"},
		{"FROM unclosed paren", "SELECT * FROM (SELECT *"},
		{"FROM missing alias after AS", "SELECT * FROM (SELECT *) AS 123"},
		{"empty select list", "SELECT FROM (SELECT *)"},
		{"trailing dot", "SELECT t1."},
		{"unclosed func call", "SELECT abs(k1"},
		{"unclosed paren expr", "SELECT (k1"},
		{"CASE without WHEN", "SELECT CASE END"},
		{"CASE without THEN", "SELECT CASE WHEN k1 1 END"},
		{"CASE without END", "SELECT CASE WHEN k1 THEN 1"},
		{"IS with invalid keyword", "SELECT k1 IS 1"},
		{"IN without paren", "SELECT k1 IN 1"},
		{"IN unclosed paren", "SELECT k1 IN (1, 2"},
		{"BETWEEN without AND", "SELECT k1 BETWEEN 1 OR 2"},
		{"unexpected NOT after expr", "SELECT k1 NOT 1"},
		{"malformed float", "SELECT 1e+"},
		{"excessive nesting depth", "SELECT " + strings.Repeat("(", 300) + "1" + strings.Repeat(")", 300)},
	} {
		t.Run(tc.title, func(t *testing.T) {
			_, err := parse.ParseSQL(tc.query)
			require.Error(t, err)
			assert.ErrorIs(t, err, parse.ErrParse)
		})
	}
}
