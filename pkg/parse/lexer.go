package parse

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

type lexer struct {
	input string
	pos   int
}

func newLexer(input string) *lexer {
	return &lexer{input: input}
}

func (l *lexer) nextToken() token {
	if tok, ok := l.skipWhitespaceAndComments(); ok {
		return tok
	}

	if l.pos >= len(l.input) {
		return token{
			Type: tokenEOF,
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
		return token{Type: tokenPlus, Literal: "+", Span: Span{Start: start, End: l.pos}}
	case '-':
		l.pos++
		return token{Type: tokenMinus, Literal: "-", Span: Span{Start: start, End: l.pos}}
	case '*':
		l.pos++
		return token{Type: tokenStar, Literal: "*", Span: Span{Start: start, End: l.pos}}
	case '/':
		l.pos++
		return token{Type: tokenSlash, Literal: "/", Span: Span{Start: start, End: l.pos}}
	case '%':
		l.pos++
		return token{Type: tokenPercent, Literal: "%", Span: Span{Start: start, End: l.pos}}
	case '~':
		l.pos++
		return token{Type: tokenTilde, Literal: "~", Span: Span{Start: start, End: l.pos}}
	case '=':
		l.pos++
		return token{Type: tokenEq, Literal: "=", Span: Span{Start: start, End: l.pos}}
	case '(':
		l.pos++
		return token{Type: tokenLParen, Literal: "(", Span: Span{Start: start, End: l.pos}}
	case ')':
		l.pos++
		return token{Type: tokenRParen, Literal: ")", Span: Span{Start: start, End: l.pos}}
	case ',':
		l.pos++
		return token{Type: tokenComma, Literal: ",", Span: Span{Start: start, End: l.pos}}
	case ';':
		l.pos++
		return token{Type: tokenSemicolon, Literal: ";", Span: Span{Start: start, End: l.pos}}
	case '.':
		if l.pos+1 < len(l.input) && isASCIIDigit(l.input[l.pos+1]) {
			return l.readNumber()
		}
		l.pos++
		return token{Type: tokenDot, Literal: ".", Span: Span{Start: start, End: l.pos}}
	case '<':
		return l.readLessThan()
	case '>':
		return l.readGreaterThan()
	case '!':
		if l.pos+1 < len(l.input) && l.input[l.pos+1] == '=' {
			l.pos += 2
			return token{Type: tokenNE, Literal: "!=", Span: Span{Start: start, End: l.pos}}
		}
		l.pos++
		return token{Type: tokenIllegal, Literal: "!", Span: Span{Start: start, End: l.pos}}
	}

	if isASCIIDigit(ch) {
		return l.readNumber()
	}

	r, width := utf8.DecodeRuneInString(l.input[l.pos:])
	if isIdentStart(r) {
		return l.readIdent()
	}

	l.pos += width
	return token{
		Type:    tokenIllegal,
		Literal: l.input[start:l.pos],
		Span:    Span{Start: start, End: l.pos},
	}
}

// skipWhitespaceAndComments advances past spaces, tabs, newlines, and SQL comments.
// It returns a tokenIllegal if an unterminated block comment is encountered.
func (l *lexer) skipWhitespaceAndComments() (token, bool) {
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
				return token{
					Type:    tokenIllegal,
					Literal: "unterminated block comment",
					Span:    Span{Start: start, End: l.pos},
				}, true
			}
			continue
		}
		break
	}
	return token{}, false
}

func (l *lexer) skipLine() {
	for l.pos < len(l.input) && l.input[l.pos] != '\n' {
		l.pos++
	}
}

func (l *lexer) readLessThan() token {
	start := l.pos
	if l.pos+1 < len(l.input) {
		switch l.input[l.pos+1] {
		case '=':
			l.pos += 2
			return token{Type: tokenLE, Literal: "<=", Span: Span{Start: start, End: l.pos}}
		case '>':
			l.pos += 2
			return token{Type: tokenNE, Literal: "<>", Span: Span{Start: start, End: l.pos}}
		case '<':
			l.pos += 2
			return token{Type: tokenLShift, Literal: "<<", Span: Span{Start: start, End: l.pos}}
		}
	}
	l.pos++
	return token{Type: tokenLT, Literal: "<", Span: Span{Start: start, End: l.pos}}
}

func (l *lexer) readGreaterThan() token {
	start := l.pos
	if l.pos+1 < len(l.input) {
		switch l.input[l.pos+1] {
		case '=':
			l.pos += 2
			return token{Type: tokenGE, Literal: ">=", Span: Span{Start: start, End: l.pos}}
		case '>':
			l.pos += 2
			return token{Type: tokenRShift, Literal: ">>", Span: Span{Start: start, End: l.pos}}
		}
	}
	l.pos++
	return token{Type: tokenGT, Literal: ">", Span: Span{Start: start, End: l.pos}}
}

func (l *lexer) readIdent() token {
	start := l.pos
	for l.pos < len(l.input) {
		r, width := utf8.DecodeRuneInString(l.input[l.pos:])
		if !isIdentPart(r) {
			break
		}
		l.pos += width
	}
	lit := l.input[start:l.pos]
	return token{
		Type:    lookupKeyword(lit),
		Literal: lit,
		Span:    Span{Start: start, End: l.pos},
	}
}

func (l *lexer) readBacktickIdent() token {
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
				return token{
					Type:    tokenIllegal,
					Literal: "empty quoted identifier",
					Span:    Span{Start: start, End: l.pos},
				}
			}
			return token{
				Type:    tokenIdent,
				Literal: b.String(),
				Span:    Span{Start: start, End: l.pos},
			}
		}
		b.WriteByte(ch)
		l.pos++
	}
	return token{
		Type:    tokenIllegal,
		Literal: "unterminated quoted identifier",
		Span:    Span{Start: start, End: l.pos},
	}
}

func (l *lexer) readString(quote byte) token {
	start := l.pos
	l.pos++ // skip opening quote
	var b strings.Builder
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == '\\' {
			if l.pos+1 >= len(l.input) {
				l.pos++
				return token{
					Type:    tokenIllegal,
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
			return token{
				Type:    tokenString,
				Literal: b.String(),
				Span:    Span{Start: start, End: l.pos},
			}
		}
		b.WriteByte(ch)
		l.pos++
	}
	return token{
		Type:    tokenIllegal,
		Literal: "unterminated string literal",
		Span:    Span{Start: start, End: l.pos},
	}
}

func (l *lexer) readNumber() token {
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
			return token{
				Type:    tokenIllegal,
				Literal: l.input[start:l.pos],
				Span:    Span{Start: start, End: l.pos},
			}
		}
	}

	tokType := tokenInt
	if isFloat {
		tokType = tokenFloat
	}
	return token{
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
