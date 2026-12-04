package parse

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Lexer tokenizes a SQL input string into a stream of Tokens.
type Lexer struct {
	input string
	pos   int
}

// NewLexer creates a Lexer for the given SQL input string.
func NewLexer(input string) *Lexer {
	return &Lexer{input: input}
}

// NextToken scans and returns the next SQL token from the input.
// When the input is exhausted, it returns TokenEOF with Span{len(input), len(input)}.
func (l *Lexer) NextToken() Token {
	if tok, ok := l.skipWhitespaceAndComments(); ok {
		return tok
	}

	if l.pos >= len(l.input) {
		return Token{
			Type: TokenEOF,
			Span: Span{Start: l.pos, End: l.pos},
		}
	}

	start := l.pos
	ch := l.input[l.pos]

	switch ch {
	case '\'', '"':
		return l.readString(ch)
	case '`':
		return l.readBacktickIdent()
	case '+':
		l.pos++
		return Token{Type: TokenPlus, Literal: "+", Span: Span{Start: start, End: l.pos}}
	case '-':
		l.pos++
		return Token{Type: TokenMinus, Literal: "-", Span: Span{Start: start, End: l.pos}}
	case '*':
		l.pos++
		return Token{Type: TokenStar, Literal: "*", Span: Span{Start: start, End: l.pos}}
	case '/':
		l.pos++
		return Token{Type: TokenSlash, Literal: "/", Span: Span{Start: start, End: l.pos}}
	case '%':
		l.pos++
		return Token{Type: TokenPercent, Literal: "%", Span: Span{Start: start, End: l.pos}}
	case '~':
		l.pos++
		return Token{Type: TokenTilde, Literal: "~", Span: Span{Start: start, End: l.pos}}
	case '=':
		l.pos++
		return Token{Type: TokenEq, Literal: "=", Span: Span{Start: start, End: l.pos}}
	case '(':
		l.pos++
		return Token{Type: TokenLParen, Literal: "(", Span: Span{Start: start, End: l.pos}}
	case ')':
		l.pos++
		return Token{Type: TokenRParen, Literal: ")", Span: Span{Start: start, End: l.pos}}
	case ',':
		l.pos++
		return Token{Type: TokenComma, Literal: ",", Span: Span{Start: start, End: l.pos}}
	case ';':
		l.pos++
		return Token{Type: TokenSemicolon, Literal: ";", Span: Span{Start: start, End: l.pos}}
	case '.':
		if l.pos+1 < len(l.input) && isASCIIDigit(l.input[l.pos+1]) {
			return l.readNumber()
		}
		l.pos++
		return Token{Type: TokenDot, Literal: ".", Span: Span{Start: start, End: l.pos}}
	case '<':
		return l.readLessThan()
	case '>':
		return l.readGreaterThan()
	case '!':
		if l.pos+1 < len(l.input) && l.input[l.pos+1] == '=' {
			l.pos += 2
			return Token{Type: TokenNE, Literal: "!=", Span: Span{Start: start, End: l.pos}}
		}
		l.pos++
		return Token{Type: TokenIllegal, Literal: "!", Span: Span{Start: start, End: l.pos}}
	}

	if isASCIIDigit(ch) {
		return l.readNumber()
	}

	r, width := utf8.DecodeRuneInString(l.input[l.pos:])
	if isIdentStart(r) {
		return l.readIdent()
	}

	l.pos += width
	return Token{
		Type:    TokenIllegal,
		Literal: l.input[start:l.pos],
		Span:    Span{Start: start, End: l.pos},
	}
}

// skipWhitespaceAndComments advances past spaces, tabs, newlines, and SQL comments.
// It returns a TokenIllegal if an unterminated block comment is encountered.
func (l *Lexer) skipWhitespaceAndComments() (Token, bool) {
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if isSpaceByte(ch) {
			l.pos++
			continue
		}
		if ch == '#' {
			l.skipLine()
			continue
		}
		// MySQL-style `-- ` line comment: requires whitespace or EOF after `--`
		// so that `--1` remains two unary minus tokens.
		if ch == '-' && l.pos+1 < len(l.input) && l.input[l.pos+1] == '-' {
			if l.pos+2 >= len(l.input) || isSpaceByte(l.input[l.pos+2]) {
				l.skipLine()
				continue
			}
		}
		if ch == '/' && l.pos+1 < len(l.input) && l.input[l.pos+1] == '*' {
			start := l.pos
			l.pos += 2
			closed := false
			for l.pos+1 < len(l.input) {
				if l.input[l.pos] == '*' && l.input[l.pos+1] == '/' {
					l.pos += 2
					closed = true
					break
				}
				l.pos++
			}
			if !closed {
				l.pos = len(l.input)
				return Token{
					Type:    TokenIllegal,
					Literal: "unterminated block comment",
					Span:    Span{Start: start, End: l.pos},
				}, true
			}
			continue
		}
		break
	}
	return Token{}, false
}

func (l *Lexer) skipLine() {
	for l.pos < len(l.input) && l.input[l.pos] != '\n' {
		l.pos++
	}
}

func (l *Lexer) readLessThan() Token {
	start := l.pos
	if l.pos+1 < len(l.input) {
		switch l.input[l.pos+1] {
		case '=':
			l.pos += 2
			return Token{Type: TokenLE, Literal: "<=", Span: Span{Start: start, End: l.pos}}
		case '>':
			l.pos += 2
			return Token{Type: TokenNE, Literal: "<>", Span: Span{Start: start, End: l.pos}}
		case '<':
			l.pos += 2
			return Token{Type: TokenLShift, Literal: "<<", Span: Span{Start: start, End: l.pos}}
		}
	}
	l.pos++
	return Token{Type: TokenLT, Literal: "<", Span: Span{Start: start, End: l.pos}}
}

func (l *Lexer) readGreaterThan() Token {
	start := l.pos
	if l.pos+1 < len(l.input) {
		switch l.input[l.pos+1] {
		case '=':
			l.pos += 2
			return Token{Type: TokenGE, Literal: ">=", Span: Span{Start: start, End: l.pos}}
		case '>':
			l.pos += 2
			return Token{Type: TokenRShift, Literal: ">>", Span: Span{Start: start, End: l.pos}}
		}
	}
	l.pos++
	return Token{Type: TokenGT, Literal: ">", Span: Span{Start: start, End: l.pos}}
}

func (l *Lexer) readIdent() Token {
	start := l.pos
	for l.pos < len(l.input) {
		r, width := utf8.DecodeRuneInString(l.input[l.pos:])
		if !isIdentPart(r) {
			break
		}
		l.pos += width
	}
	lit := l.input[start:l.pos]
	return Token{
		Type:    LookupKeyword(lit),
		Literal: lit,
		Span:    Span{Start: start, End: l.pos},
	}
}

func (l *Lexer) readBacktickIdent() Token {
	start := l.pos
	l.pos++ // skip opening backtick
	var b strings.Builder
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == '`' {
			if l.pos+1 < len(l.input) && l.input[l.pos+1] == '`' {
				b.WriteByte('`')
				l.pos += 2
				continue
			}
			l.pos++ // skip closing backtick
			if b.Len() == 0 {
				return Token{
					Type:    TokenIllegal,
					Literal: "empty quoted identifier",
					Span:    Span{Start: start, End: l.pos},
				}
			}
			return Token{
				Type:    TokenIdent,
				Literal: b.String(),
				Span:    Span{Start: start, End: l.pos},
			}
		}
		b.WriteByte(ch)
		l.pos++
	}
	return Token{
		Type:    TokenIllegal,
		Literal: "unterminated quoted identifier",
		Span:    Span{Start: start, End: l.pos},
	}
}

func (l *Lexer) readString(quote byte) Token {
	start := l.pos
	l.pos++ // skip opening quote
	var b strings.Builder
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == '\\' {
			if l.pos+1 >= len(l.input) {
				l.pos++
				return Token{
					Type:    TokenIllegal,
					Literal: "unterminated string literal",
					Span:    Span{Start: start, End: l.pos},
				}
			}
			next := l.input[l.pos+1]
			switch next {
			case '\\', '\'', '"':
				b.WriteByte(next)
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case 'b':
				b.WriteByte('\b')
			case '0':
				b.WriteByte(0)
			case 'Z':
				b.WriteByte(0x1a)
			case '%', '_':
				// Preserve LIKE wildcard escapes as in MySQL.
				b.WriteByte('\\')
				b.WriteByte(next)
			default:
				b.WriteByte(next)
			}
			l.pos += 2
			continue
		}
		if ch == quote {
			if l.pos+1 < len(l.input) && l.input[l.pos+1] == quote {
				b.WriteByte(quote)
				l.pos += 2
				continue
			}
			l.pos++ // skip closing quote
			return Token{
				Type:    TokenString,
				Literal: b.String(),
				Span:    Span{Start: start, End: l.pos},
			}
		}
		b.WriteByte(ch)
		l.pos++
	}
	return Token{
		Type:    TokenIllegal,
		Literal: "unterminated string literal",
		Span:    Span{Start: start, End: l.pos},
	}
}

func (l *Lexer) readNumber() Token {
	start := l.pos
	isFloat := false

	for l.pos < len(l.input) && isASCIIDigit(l.input[l.pos]) {
		l.pos++
	}

	if l.pos < len(l.input) && l.input[l.pos] == '.' {
		isFloat = true
		l.pos++
		for l.pos < len(l.input) && isASCIIDigit(l.input[l.pos]) {
			l.pos++
		}
	}

	if l.pos < len(l.input) && (l.input[l.pos] == 'e' || l.input[l.pos] == 'E') {
		isFloat = true
		l.pos++
		if l.pos < len(l.input) && (l.input[l.pos] == '+' || l.input[l.pos] == '-') {
			l.pos++
		}
		expStart := l.pos
		for l.pos < len(l.input) && isASCIIDigit(l.input[l.pos]) {
			l.pos++
		}
		if l.pos == expStart {
			return Token{
				Type:    TokenIllegal,
				Literal: l.input[start:l.pos],
				Span:    Span{Start: start, End: l.pos},
			}
		}
	}

	tokType := TokenInt
	if isFloat {
		tokType = TokenFloat
	}
	return Token{
		Type:    tokType,
		Literal: l.input[start:l.pos],
		Span:    Span{Start: start, End: l.pos},
	}
}

func isASCIIDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func isSpaceByte(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f' || b == '\v'
}

func isIdentStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isIdentPart(r rune) bool {
	return r == '_' || r == '$' || unicode.IsLetter(r) || unicode.IsDigit(r)
}
