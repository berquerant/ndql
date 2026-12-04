package parse

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	precLowest     = 0
	precOr         = 10 // OR
	precXor        = 20 // XOR
	precAnd        = 30 // AND
	precNot        = 40 // NOT (prefix)
	precComparison = 50 // =, <>, !=, <, <=, >, >=, IS, IN, BETWEEN, LIKE, REGEXP
	precShift      = 60 // <<, >>
	precAdd        = 70 // +, -
	precMul        = 80 // *, /, %
	precUnary      = 90 // -, ~ (prefix)

	maxParseDepth = 256
)

type sqlParser struct {
	input string
	lexer *lexer
	cur   token
	peek  token
	depth int
}

// parseSQL parses zero or more semicolon-separated SQL SELECT statements into StmtNode ASTs.
// Empty statements (whitespace, comments, or redundant semicolons) are skipped.
// Syntax and lexical errors are returned wrapped with ErrParse.
func parseSQL(input string) ([]StmtNode, error) {
	p := &sqlParser{
		input: input,
		lexer: newLexer(input),
	}
	p.advance()
	p.advance()

	var stmts []StmtNode
	for p.cur.Type != tokenEOF {
		for p.cur.Type == tokenSemicolon {
			p.advance()
		}
		if p.cur.Type == tokenEOF {
			break
		}
		if p.cur.Type == tokenIllegal {
			return nil, p.errorf(p.cur, "illegal token %q", p.cur.Literal)
		}
		stmt, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, stmt)

		if p.cur.Type == tokenSemicolon {
			p.advance()
			continue
		}
		if p.cur.Type != tokenEOF {
			return nil, p.errorf(p.cur, "unexpected token %s (%q), expected ';' or EOF", p.cur.Type, p.cur.Literal)
		}
	}
	return stmts, nil
}

func (p *sqlParser) advance() {
	p.cur = p.peek
	p.peek = p.lexer.nextToken()
}

func (p *sqlParser) errorf(tok token, format string, args ...any) error {
	return fmt.Errorf("%w: at byte %d: %s", ErrParse, tok.Span.Start, fmt.Sprintf(format, args...))
}

func (p *sqlParser) enterDepth(tok token) error {
	p.depth++
	if p.depth > maxParseDepth {
		return p.errorf(tok, "maximum nesting depth (%d) exceeded", maxParseDepth)
	}
	return nil
}

func (p *sqlParser) leaveDepth() {
	p.depth--
}

func (p *sqlParser) parseStmt() (StmtNode, error) {
	switch p.cur.Type {
	case tokenSelect:
		return p.parseSelectStmt()
	default:
		return nil, p.errorf(p.cur, "unexpected token %s (%q), expected SELECT", p.cur.Type, p.cur.Literal)
	}
}

func (p *sqlParser) parseSelectStmt() (*SelectStmt, error) {
	if err := p.enterDepth(p.cur); err != nil {
		return nil, err
	}
	defer p.leaveDepth()

	start := p.cur.Span.Start
	p.advance() // consume SELECT

	fields, err := p.parseSelectFields()
	if err != nil {
		return nil, err
	}
	end := fields[len(fields)-1].Span.End

	var from *FromClause
	if p.cur.Type == tokenFrom {
		from, err = p.parseFromClause()
		if err != nil {
			return nil, err
		}
		end = from.Span.End
	}

	var where ExprNode
	if p.cur.Type == tokenWhere {
		p.advance() // consume WHERE
		where, err = p.parseExpr(precLowest)
		if err != nil {
			return nil, err
		}
		end = where.NodeSpan().End
	}

	return &SelectStmt{
		Fields: fields,
		From:   from,
		Where:  where,
		Span:   Span{Start: start, End: end},
	}, nil
}

func (p *sqlParser) parseSelectFields() ([]*SelectField, error) {
	var fields []*SelectField
	for {
		f, err := p.parseSelectField()
		if err != nil {
			return nil, err
		}
		fields = append(fields, f)
		if p.cur.Type != tokenComma {
			break
		}
		p.advance() // consume ','
	}
	return fields, nil
}

func (p *sqlParser) parseSelectField() (*SelectField, error) {
	if p.cur.Type == tokenStar {
		span := p.cur.Span
		p.advance()
		return &SelectField{
			Wildcard: true,
			RawText:  "*",
			Span:     span,
		}, nil
	}

	expr, err := p.parseExpr(precLowest)
	if err != nil {
		return nil, err
	}
	exprSpan := expr.NodeSpan()
	field := &SelectField{
		Expr:    expr,
		RawText: strings.TrimSpace(p.input[exprSpan.Start:exprSpan.End]),
		Span:    exprSpan,
	}

	if alias, end, ok, err := p.parseOptionalAlias(); err != nil {
		return nil, err
	} else if ok {
		field.Alias = alias
		field.Span.End = end
	}

	return field, nil
}

func (p *sqlParser) parseOptionalAlias() (string, int, bool, error) {
	switch p.cur.Type {
	case tokenAs:
		p.advance() // consume AS
		if p.cur.Type != tokenIdent {
			return "", 0, false, p.errorf(p.cur, "expected alias identifier after AS, got %s (%q)", p.cur.Type, p.cur.Literal)
		}
		alias, end := p.cur.Literal, p.cur.Span.End
		p.advance()
		return alias, end, true, nil
	case tokenIdent:
		alias, end := p.cur.Literal, p.cur.Span.End
		p.advance()
		return alias, end, true, nil
	default:
		return "", 0, false, nil
	}
}

func (p *sqlParser) parseFromClause() (*FromClause, error) {
	start := p.cur.Span.Start
	p.advance() // consume FROM

	if p.cur.Type != tokenLParen {
		return nil, p.errorf(p.cur, "expected '(' after FROM, got %s (%q)", p.cur.Type, p.cur.Literal)
	}
	p.advance() // consume '('

	if p.cur.Type != tokenSelect {
		return nil, p.errorf(p.cur, "expected SELECT in FROM subquery, got %s (%q)", p.cur.Type, p.cur.Literal)
	}
	sub, err := p.parseSelectStmt()
	if err != nil {
		return nil, err
	}

	if p.cur.Type != tokenRParen {
		return nil, p.errorf(p.cur, "expected ')' after FROM subquery, got %s (%q)", p.cur.Type, p.cur.Literal)
	}
	end := p.cur.Span.End
	p.advance() // consume ')'

	var alias string
	if a, aEnd, ok, err := p.parseOptionalAlias(); err != nil {
		return nil, err
	} else if ok {
		alias = a
		end = aEnd
	}

	return &FromClause{
		Subquery: sub,
		Alias:    alias,
		Span:     Span{Start: start, End: end},
	}, nil
}

func (p *sqlParser) parseExpr(minPrec int) (ExprNode, error) {
	if err := p.enterDepth(p.cur); err != nil {
		return nil, err
	}
	defer p.leaveDepth()

	left, err := p.parsePrefix()
	if err != nil {
		return nil, err
	}

	for {
		prec := p.infixPrecedence()
		if prec <= minPrec {
			break
		}
		left, err = p.parseInfix(left, prec)
		if err != nil {
			return nil, err
		}
	}
	return left, nil
}

func (p *sqlParser) parsePrefix() (ExprNode, error) {
	tok := p.cur
	switch tok.Type {
	case tokenIllegal:
		return nil, p.errorf(tok, "illegal token %q", tok.Literal)
	case tokenNull:
		p.advance()
		return &ValueExpr{Kind: ValueNull, Span: tok.Span}, nil
	case tokenTrue:
		p.advance()
		return &ValueExpr{Kind: ValueBool, BoolVal: true, Span: tok.Span}, nil
	case tokenFalse:
		p.advance()
		return &ValueExpr{Kind: ValueBool, BoolVal: false, Span: tok.Span}, nil
	case tokenString:
		p.advance()
		return &ValueExpr{Kind: ValueString, StrVal: tok.Literal, Span: tok.Span}, nil
	case tokenInt:
		p.advance()
		return p.parseIntLiteral(tok)
	case tokenFloat:
		p.advance()
		return p.parseFloatLiteral(tok)
	case tokenIdent:
		return p.parseIdentExpr()
	case tokenLParen:
		return p.parseParenthesesExpr()
	case tokenCase:
		return p.parseCaseExpr()
	case tokenMinus:
		return p.parseUnaryExpr(UnaryMinus, precUnary)
	case tokenTilde:
		return p.parseUnaryExpr(UnaryBitNot, precUnary)
	case tokenNot:
		return p.parseUnaryExpr(UnaryNot, precNot)
	default:
		return nil, p.errorf(tok, "unexpected token %s (%q) in expression", tok.Type, tok.Literal)
	}
}

func (p *sqlParser) parseIntLiteral(tok token) (*ValueExpr, error) {
	if v, err := strconv.ParseInt(tok.Literal, 10, 64); err == nil {
		return &ValueExpr{Kind: ValueInt, IntVal: v, Span: tok.Span}, nil
	} else if !errors.Is(err, strconv.ErrRange) {
		return nil, p.errorf(tok, "invalid integer literal %q: %v", tok.Literal, err)
	}
	if u, err := strconv.ParseUint(tok.Literal, 10, 64); err == nil {
		return &ValueExpr{Kind: ValueUint, UintVal: u, Span: tok.Span}, nil
	}
	f, err := strconv.ParseFloat(tok.Literal, 64)
	if err != nil {
		return nil, p.errorf(tok, "invalid numeric literal %q: %v", tok.Literal, err)
	}
	return &ValueExpr{Kind: ValueFloat, FloatVal: f, Span: tok.Span}, nil
}

func (p *sqlParser) parseFloatLiteral(tok token) (*ValueExpr, error) {
	f, err := strconv.ParseFloat(tok.Literal, 64)
	if err != nil {
		return nil, p.errorf(tok, "invalid float literal %q: %v", tok.Literal, err)
	}
	return &ValueExpr{Kind: ValueFloat, FloatVal: f, Span: tok.Span}, nil
}

func (p *sqlParser) parseIdentExpr() (ExprNode, error) {
	ident := p.cur
	p.advance()

	if p.cur.Type == tokenLParen {
		return p.parseFuncCallExpr(ident)
	}
	if p.cur.Type == tokenDot {
		p.advance() // consume '.'
		if p.cur.Type != tokenIdent {
			return nil, p.errorf(p.cur, "expected column identifier after '.', got %s (%q)", p.cur.Type, p.cur.Literal)
		}
		col := p.cur
		p.advance()
		return &ColumnNameExpr{
			Table: ident.Literal,
			Name:  col.Literal,
			Span:  Span{Start: ident.Span.Start, End: col.Span.End},
		}, nil
	}
	return &ColumnNameExpr{
		Name: ident.Literal,
		Span: ident.Span,
	}, nil
}
