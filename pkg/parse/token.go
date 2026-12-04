package parse

import "strings"

// Span represents a half-open byte range [Start, End) within the source SQL string.
type Span struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// TokenType identifies the lexical category of a SQL token.
type TokenType int

const (
	TokenIllegal TokenType = iota
	TokenEOF

	// Identifiers and literals.
	TokenIdent
	TokenInt
	TokenFloat
	TokenString

	// Arithmetic and bitwise operators.
	TokenPlus    // +
	TokenMinus   // -
	TokenStar    // *
	TokenSlash   // /
	TokenPercent // %
	TokenLShift  // <<
	TokenRShift  // >>
	TokenTilde   // ~

	// Comparison operators.
	TokenEq // =
	TokenNE // <> or !=
	TokenLT // <
	TokenLE // <=
	TokenGT // >
	TokenGE // >=

	// Delimiters.
	TokenLParen    // (
	TokenRParen    // )
	TokenComma     // ,
	TokenDot       // .
	TokenSemicolon // ;

	// Keywords.
	TokenSelect
	TokenFrom
	TokenWhere
	TokenAs
	TokenAnd
	TokenOr
	TokenXor
	TokenNot
	TokenIs
	TokenIn
	TokenBetween
	TokenLike
	TokenRegexp // REGEXP or RLIKE
	TokenCase
	TokenWhen
	TokenThen
	TokenElse
	TokenEnd
	TokenNull
	TokenTrue
	TokenFalse
)

var tokenTypeNames = map[TokenType]string{
	TokenIllegal:   "ILLEGAL",
	TokenEOF:       "EOF",
	TokenIdent:     "IDENT",
	TokenInt:       "INT",
	TokenFloat:     "FLOAT",
	TokenString:    "STRING",
	TokenPlus:      "+",
	TokenMinus:     "-",
	TokenStar:      "*",
	TokenSlash:     "/",
	TokenPercent:   "%",
	TokenLShift:    "<<",
	TokenRShift:    ">>",
	TokenTilde:     "~",
	TokenEq:        "=",
	TokenNE:        "<>",
	TokenLT:        "<",
	TokenLE:        "<=",
	TokenGT:        ">",
	TokenGE:        ">=",
	TokenLParen:    "(",
	TokenRParen:    ")",
	TokenComma:     ",",
	TokenDot:       ".",
	TokenSemicolon: ";",
	TokenSelect:    "SELECT",
	TokenFrom:      "FROM",
	TokenWhere:     "WHERE",
	TokenAs:        "AS",
	TokenAnd:       "AND",
	TokenOr:        "OR",
	TokenXor:       "XOR",
	TokenNot:       "NOT",
	TokenIs:        "IS",
	TokenIn:        "IN",
	TokenBetween:   "BETWEEN",
	TokenLike:      "LIKE",
	TokenRegexp:    "REGEXP",
	TokenCase:      "CASE",
	TokenWhen:      "WHEN",
	TokenThen:      "THEN",
	TokenElse:      "ELSE",
	TokenEnd:       "END",
	TokenNull:      "NULL",
	TokenTrue:      "TRUE",
	TokenFalse:     "FALSE",
}

// String returns a human-readable representation of the token type.
func (t TokenType) String() string {
	if s, ok := tokenTypeNames[t]; ok {
		return s
	}
	return "UNKNOWN"
}

// MarshalText encodes the token type as its string name for text and JSON serialization.
func (t TokenType) MarshalText() ([]byte, error) {
	return []byte(t.String()), nil
}

var keywords = map[string]TokenType{
	"select":  TokenSelect,
	"from":    TokenFrom,
	"where":   TokenWhere,
	"as":      TokenAs,
	"and":     TokenAnd,
	"or":      TokenOr,
	"xor":     TokenXor,
	"not":     TokenNot,
	"is":      TokenIs,
	"in":      TokenIn,
	"between": TokenBetween,
	"like":    TokenLike,
	"regexp":  TokenRegexp,
	"rlike":   TokenRegexp,
	"case":    TokenCase,
	"when":    TokenWhen,
	"then":    TokenThen,
	"else":    TokenElse,
	"end":     TokenEnd,
	"null":    TokenNull,
	"true":    TokenTrue,
	"false":   TokenFalse,
}

// LookupKeyword resolves an identifier string (case-insensitively) to its keyword TokenType,
// returning TokenIdent if it is not a reserved keyword.
func LookupKeyword(ident string) TokenType {
	if tok, ok := keywords[strings.ToLower(ident)]; ok {
		return tok
	}
	return TokenIdent
}

// Token represents a single lexed SQL token with its literal value and source byte span.
type Token struct {
	Type    TokenType `json:"type"`
	Literal string    `json:"literal"`
	Span    Span      `json:"span"`
}
