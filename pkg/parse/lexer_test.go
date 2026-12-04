package parse

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func lexAll(input string) []token {
	l := newLexer(input)
	var toks []token
	for {
		tok := l.nextToken()
		toks = append(toks, tok)
		if tok.Type == tokenEOF {
			break
		}
	}
	return toks
}

func TestLexerOperatorsAndDelimiters(t *testing.T) {
	input := `+ - * / % << >> ~ = <> != < <= > >= ( ) , . ;`
	want := []struct {
		typ tokenType
		lit string
	}{
		{tokenPlus, "+"},
		{tokenMinus, "-"},
		{tokenStar, "*"},
		{tokenSlash, "/"},
		{tokenPercent, "%"},
		{tokenLShift, "<<"},
		{tokenRShift, ">>"},
		{tokenTilde, "~"},
		{tokenEq, "="},
		{tokenNE, "<>"},
		{tokenNE, "!="},
		{tokenLT, "<"},
		{tokenLE, "<="},
		{tokenGT, ">"},
		{tokenGE, ">="},
		{tokenLParen, "("},
		{tokenRParen, ")"},
		{tokenComma, ","},
		{tokenDot, "."},
		{tokenSemicolon, ";"},
		{tokenEOF, ""},
	}

	got := lexAll(input)
	require.Len(t, got, len(want))
	for i, w := range want {
		assert.Equal(t, w.typ, got[i].Type, "index=%d", i)
		assert.Equal(t, w.lit, got[i].Literal, "index=%d", i)
		if w.typ != tokenEOF {
			assert.Equal(t, w.lit, input[got[i].Span.Start:got[i].Span.End], "span index=%d", i)
		}
	}
}

func TestLexerKeywordsAndIdents(t *testing.T) {
	input := "SELECT t1.k1 AS `select`, if(a, 1, 2), `a``b` FROM (select *) WHERE k1 RLIKE 'x'"
	got := lexAll(input)
	want := []struct {
		typ tokenType
		lit string
	}{
		{tokenSelect, "SELECT"},
		{tokenIdent, "t1"},
		{tokenDot, "."},
		{tokenIdent, "k1"},
		{tokenAs, "AS"},
		{tokenIdent, "select"},
		{tokenComma, ","},
		{tokenIdent, "if"},
		{tokenLParen, "("},
		{tokenIdent, "a"},
		{tokenComma, ","},
		{tokenInt, "1"},
		{tokenComma, ","},
		{tokenInt, "2"},
		{tokenRParen, ")"},
		{tokenComma, ","},
		{tokenIdent, "a`b"},
		{tokenFrom, "FROM"},
		{tokenLParen, "("},
		{tokenSelect, "select"},
		{tokenStar, "*"},
		{tokenRParen, ")"},
		{tokenWhere, "WHERE"},
		{tokenIdent, "k1"},
		{tokenRegexp, "RLIKE"},
		{tokenString, "x"},
		{tokenEOF, ""},
	}

	require.Len(t, got, len(want))
	for i, w := range want {
		assert.Equal(t, w.typ, got[i].Type, "index=%d", i)
		assert.Equal(t, w.lit, got[i].Literal, "index=%d", i)
	}
}

func TestLexerNumbers(t *testing.T) {
	for _, tc := range []struct {
		input string
		typ   tokenType
		lit   string
	}{
		{"0", tokenInt, "0"},
		{"12345", tokenInt, "12345"},
		{"1.2", tokenFloat, "1.2"},
		{".5", tokenFloat, ".5"},
		{"1.", tokenFloat, "1."},
		{"1e10", tokenFloat, "1e10"},
		{"1.2E-3", tokenFloat, "1.2E-3"},
		{"3e+5", tokenFloat, "3e+5"},
		{"1e", tokenIllegal, "1e"},
		{"1e+", tokenIllegal, "1e+"},
	} {
		toks := lexAll(tc.input)
		require.Len(t, toks, 2, "input=%q", tc.input)
		assert.Equal(t, tc.typ, toks[0].Type, "input=%q", tc.input)
		assert.Equal(t, tc.lit, toks[0].Literal, "input=%q", tc.input)
		assert.Equal(t, Span{Start: 0, End: len(tc.input)}, toks[0].Span, "input=%q", tc.input)
		assert.Equal(t, tokenEOF, toks[1].Type, "input=%q", tc.input)
	}
}

func TestLexerStrings(t *testing.T) {
	for _, tc := range []struct {
		title string
		input string
		typ   tokenType
		lit   string
	}{
		{"single quoted", `'hello'`, tokenString, "hello"},
		{"double quoted", `"world"`, tokenString, "world"},
		{"empty single quoted", `''`, tokenString, ""},
		{"empty double quoted", `""`, tokenString, ""},
		{"doubled single quote", `'it''s'`, tokenString, "it's"},
		{"doubled double quote", `"a""b"`, tokenString, `a"b`},
		{"escapes", `'a\nb\tc\rd\be\0f\Zg\\h\'i\"j'`, tokenString, "a\nb\tc\rd\be\x00f\x1ag\\h'i\"j"},
		{"like wildcard escapes preserved", `'a\%b\_c'`, tokenString, `a\%b\_c`},
		{"unknown backslash escape", `'\q'`, tokenString, "q"},
		{"multiline string", "\"line1\nline2\"", tokenString, "line1\nline2"},
		{"double-quoted expr with escaped newline", `"'k2=' + n.k1 + '\\nk2=' + n.k1 + '2'"`, tokenString, `'k2=' + n.k1 + '\nk2=' + n.k1 + '2'`},
		{"unterminated single", `'abc`, tokenIllegal, "unterminated string literal"},
		{"unterminated double", `"abc`, tokenIllegal, "unterminated string literal"},
		{"unterminated trailing backslash", `'abc\`, tokenIllegal, "unterminated string literal"},
	} {
		t.Run(tc.title, func(t *testing.T) {
			toks := lexAll(tc.input)
			require.Len(t, toks, 2)
			assert.Equal(t, tc.typ, toks[0].Type)
			assert.Equal(t, tc.lit, toks[0].Literal)
			assert.Equal(t, Span{Start: 0, End: len(tc.input)}, toks[0].Span)
			assert.Equal(t, tokenEOF, toks[1].Type)
		})
	}
}

func TestLexerCommentsAndDoubleMinus(t *testing.T) {
	t.Run("line and block comments skipped", func(t *testing.T) {
		input := "-- lead comment\nSELECT /* inline */ k1 # hash comment\nWHERE k2 = 1 --"
		got := lexAll(input)
		wantTypes := []tokenType{
			tokenSelect,
			tokenIdent,
			tokenWhere,
			tokenIdent,
			tokenEq,
			tokenInt,
			tokenEOF,
		}
		require.Len(t, got, len(wantTypes))
		for i, wt := range wantTypes {
			assert.Equal(t, wt, got[i].Type, "index=%d", i)
		}
	})

	t.Run("double minus without space is two minus tokens", func(t *testing.T) {
		got := lexAll("--1")
		require.Len(t, got, 4)
		assert.Equal(t, tokenMinus, got[0].Type)
		assert.Equal(t, tokenMinus, got[1].Type)
		assert.Equal(t, tokenInt, got[2].Type)
		assert.Equal(t, "1", got[2].Literal)
		assert.Equal(t, tokenEOF, got[3].Type)
	})

	t.Run("unterminated block comment", func(t *testing.T) {
		for _, tc := range []struct {
			input string
		}{
			{"SELECT /* never closed"},
			{"SELECT /*"},
			{"SELECT /*/"},
		} {
			got := lexAll(tc.input)
			require.Len(t, got, 3, "input=%q", tc.input)
			assert.Equal(t, tokenSelect, got[0].Type, "input=%q", tc.input)
			assert.Equal(t, tokenIllegal, got[1].Type, "input=%q", tc.input)
			assert.Equal(t, "unterminated block comment", got[1].Literal, "input=%q", tc.input)
			assert.Equal(t, tokenEOF, got[2].Type, "input=%q", tc.input)
		}
	})

	t.Run("empty block comment", func(t *testing.T) {
		got := lexAll("/**/k1")
		require.Len(t, got, 2)
		assert.Equal(t, tokenIdent, got[0].Type)
		assert.Equal(t, "k1", got[0].Literal)
		assert.Equal(t, Span{Start: 4, End: 6}, got[0].Span)
		assert.Equal(t, tokenEOF, got[1].Type)
	})
}

func TestLexerIllegalTokens(t *testing.T) {
	for _, tc := range []struct {
		input string
		lit   string
	}{
		{"!", "!"},
		{"@", "@"},
		{"\xff", "\xff"},
		{"``", "empty quoted identifier"},
		{"`unterminated", "unterminated quoted identifier"},
	} {
		toks := lexAll(tc.input)
		require.Len(t, toks, 2, "input=%q", tc.input)
		assert.Equal(t, tokenIllegal, toks[0].Type, "input=%q", tc.input)
		assert.Equal(t, tc.lit, toks[0].Literal, "input=%q", tc.input)
		assert.Equal(t, Span{Start: 0, End: len(tc.input)}, toks[0].Span, "input=%q", tc.input)
		assert.Equal(t, tokenEOF, toks[1].Type, "input=%q", tc.input)
	}
}

func TestLexerEdgeCases(t *testing.T) {
	t.Run("empty input and repeated EOF", func(t *testing.T) {
		l := newLexer("")
		for range 3 {
			tok := l.nextToken()
			assert.Equal(t, tokenEOF, tok.Type)
			assert.Equal(t, Span{Start: 0, End: 0}, tok.Span)
		}
	})

	t.Run("utf8 identifier span", func(t *testing.T) {
		input := "名前"
		toks := lexAll(input)
		require.Len(t, toks, 2)
		assert.Equal(t, tokenIdent, toks[0].Type)
		assert.Equal(t, input, toks[0].Literal)
		assert.Equal(t, Span{Start: 0, End: len(input)}, toks[0].Span)
		assert.Equal(t, tokenEOF, toks[1].Type)
	})

	t.Run("escaped backtick only", func(t *testing.T) {
		toks := lexAll("````")
		require.Len(t, toks, 2)
		assert.Equal(t, tokenIdent, toks[0].Type)
		assert.Equal(t, "`", toks[0].Literal)
		assert.Equal(t, Span{Start: 0, End: 4}, toks[0].Span)
	})

	t.Run("consecutive dots in numbers", func(t *testing.T) {
		toks := lexAll("1..2")
		require.Len(t, toks, 3)
		assert.Equal(t, tokenFloat, toks[0].Type)
		assert.Equal(t, "1.", toks[0].Literal)
		assert.Equal(t, tokenFloat, toks[1].Type)
		assert.Equal(t, ".2", toks[1].Literal)
		assert.Equal(t, tokenEOF, toks[2].Type)
	})
}
