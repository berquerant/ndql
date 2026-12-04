package parse_test

import (
	"testing"

	"github.com/berquerant/ndql/pkg/parse"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func lexAll(input string) []parse.Token {
	l := parse.NewLexer(input)
	var toks []parse.Token
	for {
		tok := l.NextToken()
		toks = append(toks, tok)
		if tok.Type == parse.TokenEOF {
			break
		}
	}
	return toks
}

func TestLexerOperatorsAndDelimiters(t *testing.T) {
	input := `+ - * / % << >> ~ = <> != < <= > >= ( ) , . ;`
	want := []struct {
		typ parse.TokenType
		lit string
	}{
		{parse.TokenPlus, "+"},
		{parse.TokenMinus, "-"},
		{parse.TokenStar, "*"},
		{parse.TokenSlash, "/"},
		{parse.TokenPercent, "%"},
		{parse.TokenLShift, "<<"},
		{parse.TokenRShift, ">>"},
		{parse.TokenTilde, "~"},
		{parse.TokenEq, "="},
		{parse.TokenNE, "<>"},
		{parse.TokenNE, "!="},
		{parse.TokenLT, "<"},
		{parse.TokenLE, "<="},
		{parse.TokenGT, ">"},
		{parse.TokenGE, ">="},
		{parse.TokenLParen, "("},
		{parse.TokenRParen, ")"},
		{parse.TokenComma, ","},
		{parse.TokenDot, "."},
		{parse.TokenSemicolon, ";"},
		{parse.TokenEOF, ""},
	}

	got := lexAll(input)
	require.Len(t, got, len(want))
	for i, w := range want {
		assert.Equal(t, w.typ, got[i].Type, "index=%d", i)
		assert.Equal(t, w.lit, got[i].Literal, "index=%d", i)
		if w.typ != parse.TokenEOF {
			assert.Equal(t, w.lit, input[got[i].Span.Start:got[i].Span.End], "span index=%d", i)
		}
	}
}

func TestLexerKeywordsAndIdents(t *testing.T) {
	input := "SELECT t1.k1 AS `select`, if(a, 1, 2), `a``b` FROM (select *) WHERE k1 RLIKE 'x'"
	got := lexAll(input)
	want := []struct {
		typ parse.TokenType
		lit string
	}{
		{parse.TokenSelect, "SELECT"},
		{parse.TokenIdent, "t1"},
		{parse.TokenDot, "."},
		{parse.TokenIdent, "k1"},
		{parse.TokenAs, "AS"},
		{parse.TokenIdent, "select"},
		{parse.TokenComma, ","},
		{parse.TokenIdent, "if"},
		{parse.TokenLParen, "("},
		{parse.TokenIdent, "a"},
		{parse.TokenComma, ","},
		{parse.TokenInt, "1"},
		{parse.TokenComma, ","},
		{parse.TokenInt, "2"},
		{parse.TokenRParen, ")"},
		{parse.TokenComma, ","},
		{parse.TokenIdent, "a`b"},
		{parse.TokenFrom, "FROM"},
		{parse.TokenLParen, "("},
		{parse.TokenSelect, "select"},
		{parse.TokenStar, "*"},
		{parse.TokenRParen, ")"},
		{parse.TokenWhere, "WHERE"},
		{parse.TokenIdent, "k1"},
		{parse.TokenRegexp, "RLIKE"},
		{parse.TokenString, "x"},
		{parse.TokenEOF, ""},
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
		typ   parse.TokenType
		lit   string
	}{
		{"0", parse.TokenInt, "0"},
		{"12345", parse.TokenInt, "12345"},
		{"1.2", parse.TokenFloat, "1.2"},
		{".5", parse.TokenFloat, ".5"},
		{"1.", parse.TokenFloat, "1."},
		{"1e10", parse.TokenFloat, "1e10"},
		{"1.2E-3", parse.TokenFloat, "1.2E-3"},
		{"3e+5", parse.TokenFloat, "3e+5"},
		{"1e", parse.TokenIllegal, "1e"},
		{"1e+", parse.TokenIllegal, "1e+"},
	} {
		toks := lexAll(tc.input)
		require.Len(t, toks, 2, "input=%q", tc.input)
		assert.Equal(t, tc.typ, toks[0].Type, "input=%q", tc.input)
		assert.Equal(t, tc.lit, toks[0].Literal, "input=%q", tc.input)
		assert.Equal(t, parse.Span{Start: 0, End: len(tc.input)}, toks[0].Span, "input=%q", tc.input)
		assert.Equal(t, parse.TokenEOF, toks[1].Type, "input=%q", tc.input)
	}
}

func TestLexerStrings(t *testing.T) {
	for _, tc := range []struct {
		title string
		input string
		typ   parse.TokenType
		lit   string
	}{
		{"single quoted", `'hello'`, parse.TokenString, "hello"},
		{"double quoted", `"world"`, parse.TokenString, "world"},
		{"empty single quoted", `''`, parse.TokenString, ""},
		{"empty double quoted", `""`, parse.TokenString, ""},
		{"doubled single quote", `'it''s'`, parse.TokenString, "it's"},
		{"doubled double quote", `"a""b"`, parse.TokenString, `a"b`},
		{"escapes", `'a\nb\tc\rd\be\0f\Zg\\h\'i\"j'`, parse.TokenString, "a\nb\tc\rd\be\x00f\x1ag\\h'i\"j"},
		{"like wildcard escapes preserved", `'a\%b\_c'`, parse.TokenString, `a\%b\_c`},
		{"unknown backslash escape", `'\q'`, parse.TokenString, "q"},
		{"multiline string", "\"line1\nline2\"", parse.TokenString, "line1\nline2"},
		{"double-quoted expr with escaped newline", `"'k2=' + n.k1 + '\\nk2=' + n.k1 + '2'"`, parse.TokenString, `'k2=' + n.k1 + '\nk2=' + n.k1 + '2'`},
		{"unterminated single", `'abc`, parse.TokenIllegal, "unterminated string literal"},
		{"unterminated double", `"abc`, parse.TokenIllegal, "unterminated string literal"},
		{"unterminated trailing backslash", `'abc\`, parse.TokenIllegal, "unterminated string literal"},
	} {
		t.Run(tc.title, func(t *testing.T) {
			toks := lexAll(tc.input)
			require.Len(t, toks, 2)
			assert.Equal(t, tc.typ, toks[0].Type)
			assert.Equal(t, tc.lit, toks[0].Literal)
			assert.Equal(t, parse.Span{Start: 0, End: len(tc.input)}, toks[0].Span)
			assert.Equal(t, parse.TokenEOF, toks[1].Type)
		})
	}
}

func TestLexerCommentsAndDoubleMinus(t *testing.T) {
	t.Run("line and block comments skipped", func(t *testing.T) {
		input := "-- lead comment\nSELECT /* inline */ k1 # hash comment\nWHERE k2 = 1 --"
		got := lexAll(input)
		wantTypes := []parse.TokenType{
			parse.TokenSelect,
			parse.TokenIdent,
			parse.TokenWhere,
			parse.TokenIdent,
			parse.TokenEq,
			parse.TokenInt,
			parse.TokenEOF,
		}
		require.Len(t, got, len(wantTypes))
		for i, wt := range wantTypes {
			assert.Equal(t, wt, got[i].Type, "index=%d", i)
		}
	})

	t.Run("double minus without space is two minus tokens", func(t *testing.T) {
		got := lexAll("--1")
		require.Len(t, got, 4)
		assert.Equal(t, parse.TokenMinus, got[0].Type)
		assert.Equal(t, parse.TokenMinus, got[1].Type)
		assert.Equal(t, parse.TokenInt, got[2].Type)
		assert.Equal(t, "1", got[2].Literal)
		assert.Equal(t, parse.TokenEOF, got[3].Type)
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
			assert.Equal(t, parse.TokenSelect, got[0].Type, "input=%q", tc.input)
			assert.Equal(t, parse.TokenIllegal, got[1].Type, "input=%q", tc.input)
			assert.Equal(t, "unterminated block comment", got[1].Literal, "input=%q", tc.input)
			assert.Equal(t, parse.TokenEOF, got[2].Type, "input=%q", tc.input)
		}
	})

	t.Run("empty block comment", func(t *testing.T) {
		got := lexAll("/**/k1")
		require.Len(t, got, 2)
		assert.Equal(t, parse.TokenIdent, got[0].Type)
		assert.Equal(t, "k1", got[0].Literal)
		assert.Equal(t, parse.Span{Start: 4, End: 6}, got[0].Span)
		assert.Equal(t, parse.TokenEOF, got[1].Type)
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
		assert.Equal(t, parse.TokenIllegal, toks[0].Type, "input=%q", tc.input)
		assert.Equal(t, tc.lit, toks[0].Literal, "input=%q", tc.input)
		assert.Equal(t, parse.Span{Start: 0, End: len(tc.input)}, toks[0].Span, "input=%q", tc.input)
		assert.Equal(t, parse.TokenEOF, toks[1].Type, "input=%q", tc.input)
	}
}

func TestLexerEdgeCases(t *testing.T) {
	t.Run("empty input and repeated EOF", func(t *testing.T) {
		l := parse.NewLexer("")
		for range 3 {
			tok := l.NextToken()
			assert.Equal(t, parse.TokenEOF, tok.Type)
			assert.Equal(t, parse.Span{Start: 0, End: 0}, tok.Span)
		}
	})

	t.Run("utf8 identifier span", func(t *testing.T) {
		input := "名前"
		toks := lexAll(input)
		require.Len(t, toks, 2)
		assert.Equal(t, parse.TokenIdent, toks[0].Type)
		assert.Equal(t, input, toks[0].Literal)
		assert.Equal(t, parse.Span{Start: 0, End: len(input)}, toks[0].Span)
		assert.Equal(t, parse.TokenEOF, toks[1].Type)
	})

	t.Run("escaped backtick only", func(t *testing.T) {
		toks := lexAll("````")
		require.Len(t, toks, 2)
		assert.Equal(t, parse.TokenIdent, toks[0].Type)
		assert.Equal(t, "`", toks[0].Literal)
		assert.Equal(t, parse.Span{Start: 0, End: 4}, toks[0].Span)
	})

	t.Run("consecutive dots in numbers", func(t *testing.T) {
		toks := lexAll("1..2")
		require.Len(t, toks, 3)
		assert.Equal(t, parse.TokenFloat, toks[0].Type)
		assert.Equal(t, "1.", toks[0].Literal)
		assert.Equal(t, parse.TokenFloat, toks[1].Type)
		assert.Equal(t, ".2", toks[1].Literal)
		assert.Equal(t, parse.TokenEOF, toks[2].Type)
	})
}
