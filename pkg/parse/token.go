package parse

import "strings"

// Span represents a half-open byte range [Start, End) within the source SQL string.
type Span struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

type tokenType int

const (
	tokenIllegal tokenType = iota
	tokenEOF

	// Identifiers and literals.
	tokenIdent
	tokenInt
	tokenFloat
	tokenString

	// Arithmetic and bitwise operators.
	tokenPlus    // +
	tokenMinus   // -
	tokenStar    // *
	tokenSlash   // /
	tokenPercent // %
	tokenLShift  // <<
	tokenRShift  // >>
	tokenTilde   // ~

	// Comparison operators.
	tokenEq // =
	tokenNE // <> or !=
	tokenLT // <
	tokenLE // <=
	tokenGT // >
	tokenGE // >=

	// Delimiters.
	tokenLParen    // (
	tokenRParen    // )
	tokenComma     // ,
	tokenDot       // .
	tokenSemicolon // ;

	// Keywords.
	tokenSelect
	tokenFrom
	tokenWhere
	tokenAs
	tokenAnd
	tokenOr
	tokenXor
	tokenNot
	tokenIs
	tokenIn
	tokenBetween
	tokenLike
	tokenRegexp // REGEXP or RLIKE
	tokenCase
	tokenWhen
	tokenThen
	tokenElse
	tokenEnd
	tokenNull
	tokenTrue
	tokenFalse
)

var tokenTypeNames = map[tokenType]string{
	tokenIllegal:   "ILLEGAL",
	tokenEOF:       "EOF",
	tokenIdent:     "IDENT",
	tokenInt:       "INT",
	tokenFloat:     "FLOAT",
	tokenString:    "STRING",
	tokenPlus:      "+",
	tokenMinus:     "-",
	tokenStar:      "*",
	tokenSlash:     "/",
	tokenPercent:   "%",
	tokenLShift:    "<<",
	tokenRShift:    ">>",
	tokenTilde:     "~",
	tokenEq:        "=",
	tokenNE:        "<>",
	tokenLT:        "<",
	tokenLE:        "<=",
	tokenGT:        ">",
	tokenGE:        ">=",
	tokenLParen:    "(",
	tokenRParen:    ")",
	tokenComma:     ",",
	tokenDot:       ".",
	tokenSemicolon: ";",
	tokenSelect:    "SELECT",
	tokenFrom:      "FROM",
	tokenWhere:     "WHERE",
	tokenAs:        "AS",
	tokenAnd:       "AND",
	tokenOr:        "OR",
	tokenXor:       "XOR",
	tokenNot:       "NOT",
	tokenIs:        "IS",
	tokenIn:        "IN",
	tokenBetween:   "BETWEEN",
	tokenLike:      "LIKE",
	tokenRegexp:    "REGEXP",
	tokenCase:      "CASE",
	tokenWhen:      "WHEN",
	tokenThen:      "THEN",
	tokenElse:      "ELSE",
	tokenEnd:       "END",
	tokenNull:      "NULL",
	tokenTrue:      "TRUE",
	tokenFalse:     "FALSE",
}

func (t tokenType) String() string {
	if s, ok := tokenTypeNames[t]; ok {
		return s
	}
	return "UNKNOWN"
}

var keywords = map[string]tokenType{
	"select":  tokenSelect,
	"from":    tokenFrom,
	"where":   tokenWhere,
	"as":      tokenAs,
	"and":     tokenAnd,
	"or":      tokenOr,
	"xor":     tokenXor,
	"not":     tokenNot,
	"is":      tokenIs,
	"in":      tokenIn,
	"between": tokenBetween,
	"like":    tokenLike,
	"regexp":  tokenRegexp,
	"rlike":   tokenRegexp,
	"case":    tokenCase,
	"when":    tokenWhen,
	"then":    tokenThen,
	"else":    tokenElse,
	"end":     tokenEnd,
	"null":    tokenNull,
	"true":    tokenTrue,
	"false":   tokenFalse,
}

func lookupKeyword(ident string) tokenType {
	if tok, ok := keywords[strings.ToLower(ident)]; ok {
		return tok
	}
	return tokenIdent
}

type token struct {
	Type    tokenType
	Literal string
	Span    Span
}
