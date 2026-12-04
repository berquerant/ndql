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
	lexer *Lexer
	cur   Token
	peek  Token
	depth int
}

// ParseSQL parses zero or more semicolon-separated SQL SELECT statements into StmtNode ASTs.
// Empty statements (whitespace, comments, or redundant semicolons) are skipped.
// Syntax and lexical errors are returned wrapped with ErrParse.
func ParseSQL(input string) ([]StmtNode, error) {
	p := &sqlParser{
		input: input,
		lexer: NewLexer(input),
	}
	p.advance()
	p.advance()

	var stmts []StmtNode
	for p.cur.Type != TokenEOF {
		for p.cur.Type == TokenSemicolon {
			p.advance()
		}
		if p.cur.Type == TokenEOF {
			break
		}
		if p.cur.Type == TokenIllegal {
			return nil, p.errorf(p.cur, "illegal token %q", p.cur.Literal)
		}
		stmt, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, stmt)

		if p.cur.Type == TokenSemicolon {
			p.advance()
			continue
		}
		if p.cur.Type != TokenEOF {
			return nil, p.errorf(p.cur, "unexpected token %s (%q), expected ';' or EOF", p.cur.Type, p.cur.Literal)
		}
	}
	return stmts, nil
}

func (p *sqlParser) advance() {
	p.cur = p.peek
	p.peek = p.lexer.NextToken()
}

func (p *sqlParser) errorf(tok Token, format string, args ...any) error {
	return fmt.Errorf("%w: at byte %d: %s", ErrParse, tok.Span.Start, fmt.Sprintf(format, args...))
}

func (p *sqlParser) enterDepth(tok Token) error {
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
	case TokenSelect:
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
	if p.cur.Type == TokenFrom {
		from, err = p.parseFromClause()
		if err != nil {
			return nil, err
		}
		end = from.Span.End
	}

	var where ExprNode
	if p.cur.Type == TokenWhere {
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
		if p.cur.Type != TokenComma {
			break
		}
		p.advance() // consume ','
	}
	return fields, nil
}

func (p *sqlParser) parseSelectField() (*SelectField, error) {
	if p.cur.Type == TokenStar {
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
	case TokenAs:
		p.advance() // consume AS
		if p.cur.Type != TokenIdent {
			return "", 0, false, p.errorf(p.cur, "expected alias identifier after AS, got %s (%q)", p.cur.Type, p.cur.Literal)
		}
		alias, end := p.cur.Literal, p.cur.Span.End
		p.advance()
		return alias, end, true, nil
	case TokenIdent:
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

	if p.cur.Type != TokenLParen {
		return nil, p.errorf(p.cur, "expected '(' after FROM, got %s (%q)", p.cur.Type, p.cur.Literal)
	}
	p.advance() // consume '('

	if p.cur.Type != TokenSelect {
		return nil, p.errorf(p.cur, "expected SELECT in FROM subquery, got %s (%q)", p.cur.Type, p.cur.Literal)
	}
	sub, err := p.parseSelectStmt()
	if err != nil {
		return nil, err
	}

	if p.cur.Type != TokenRParen {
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
	case TokenIllegal:
		return nil, p.errorf(tok, "illegal token %q", tok.Literal)
	case TokenNull:
		p.advance()
		return &ValueExpr{Kind: ValueNull, Span: tok.Span}, nil
	case TokenTrue:
		p.advance()
		return &ValueExpr{Kind: ValueBool, BoolVal: true, Span: tok.Span}, nil
	case TokenFalse:
		p.advance()
		return &ValueExpr{Kind: ValueBool, BoolVal: false, Span: tok.Span}, nil
	case TokenString:
		p.advance()
		return &ValueExpr{Kind: ValueString, StrVal: tok.Literal, Span: tok.Span}, nil
	case TokenInt:
		p.advance()
		return p.parseIntLiteral(tok)
	case TokenFloat:
		p.advance()
		return p.parseFloatLiteral(tok)
	case TokenIdent:
		return p.parseIdentExpr()
	case TokenLParen:
		return p.parseParenthesesExpr()
	case TokenCase:
		return p.parseCaseExpr()
	case TokenMinus:
		return p.parseUnaryExpr(UnaryMinus, precUnary)
	case TokenTilde:
		return p.parseUnaryExpr(UnaryBitNot, precUnary)
	case TokenNot:
		return p.parseUnaryExpr(UnaryNot, precNot)
	default:
		return nil, p.errorf(tok, "unexpected token %s (%q) in expression", tok.Type, tok.Literal)
	}
}

func (p *sqlParser) parseIntLiteral(tok Token) (*ValueExpr, error) {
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

func (p *sqlParser) parseFloatLiteral(tok Token) (*ValueExpr, error) {
	f, err := strconv.ParseFloat(tok.Literal, 64)
	if err != nil {
		return nil, p.errorf(tok, "invalid float literal %q: %v", tok.Literal, err)
	}
	return &ValueExpr{Kind: ValueFloat, FloatVal: f, Span: tok.Span}, nil
}

func (p *sqlParser) parseIdentExpr() (ExprNode, error) {
	ident := p.cur
	p.advance()

	if p.cur.Type == TokenLParen {
		return p.parseFuncCallExpr(ident)
	}
	if p.cur.Type == TokenDot {
		p.advance() // consume '.'
		if p.cur.Type != TokenIdent {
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

func (p *sqlParser) parseFuncCallExpr(nameTok Token) (*FuncCallExpr, error) {
	p.advance() // consume '('
	var args []ExprNode
	if p.cur.Type != TokenRParen {
		for {
			arg, err := p.parseExpr(precLowest)
			if err != nil {
				return nil, err
			}
			args = append(args, arg)
			if p.cur.Type != TokenComma {
				break
			}
			p.advance() // consume ','
		}
	}
	if p.cur.Type != TokenRParen {
		return nil, p.errorf(p.cur, "expected ')' after function arguments, got %s (%q)", p.cur.Type, p.cur.Literal)
	}
	end := p.cur.Span.End
	p.advance() // consume ')'
	return &FuncCallExpr{
		Name: nameTok.Literal,
		Args: args,
		Span: Span{Start: nameTok.Span.Start, End: end},
	}, nil
}

func (p *sqlParser) parseParenthesesExpr() (*ParenthesesExpr, error) {
	start := p.cur.Span.Start
	p.advance() // consume '('
	inner, err := p.parseExpr(precLowest)
	if err != nil {
		return nil, err
	}
	if p.cur.Type != TokenRParen {
		return nil, p.errorf(p.cur, "expected ')', got %s (%q)", p.cur.Type, p.cur.Literal)
	}
	end := p.cur.Span.End
	p.advance() // consume ')'
	return &ParenthesesExpr{
		Expr: inner,
		Span: Span{Start: start, End: end},
	}, nil
}

func (p *sqlParser) parseUnaryExpr(op UnaryOp, prec int) (*UnaryExpr, error) {
	start := p.cur.Span.Start
	p.advance() // consume unary operator
	operand, err := p.parseExpr(prec)
	if err != nil {
		return nil, err
	}
	return &UnaryExpr{
		Op:   op,
		Expr: operand,
		Span: Span{Start: start, End: operand.NodeSpan().End},
	}, nil
}

func (p *sqlParser) parseCaseExpr() (*CaseExpr, error) {
	start := p.cur.Span.Start
	p.advance() // consume CASE

	var val ExprNode
	if p.cur.Type != TokenWhen {
		var err error
		val, err = p.parseExpr(precLowest)
		if err != nil {
			return nil, err
		}
	}

	var whens []*WhenClause
	for p.cur.Type == TokenWhen {
		wStart := p.cur.Span.Start
		p.advance() // consume WHEN
		cond, err := p.parseExpr(precLowest)
		if err != nil {
			return nil, err
		}
		if p.cur.Type != TokenThen {
			return nil, p.errorf(p.cur, "expected THEN in CASE expression, got %s (%q)", p.cur.Type, p.cur.Literal)
		}
		p.advance() // consume THEN
		res, err := p.parseExpr(precLowest)
		if err != nil {
			return nil, err
		}
		whens = append(whens, &WhenClause{
			Expr:   cond,
			Result: res,
			Span:   Span{Start: wStart, End: res.NodeSpan().End},
		})
	}
	if len(whens) == 0 {
		return nil, p.errorf(p.cur, "expected at least one WHEN clause in CASE expression, got %s (%q)", p.cur.Type, p.cur.Literal)
	}

	var elseExpr ExprNode
	if p.cur.Type == TokenElse {
		p.advance() // consume ELSE
		var err error
		elseExpr, err = p.parseExpr(precLowest)
		if err != nil {
			return nil, err
		}
	}

	if p.cur.Type != TokenEnd {
		return nil, p.errorf(p.cur, "expected END to close CASE expression, got %s (%q)", p.cur.Type, p.cur.Literal)
	}
	end := p.cur.Span.End
	p.advance() // consume END

	return &CaseExpr{
		Value:       val,
		WhenClauses: whens,
		Else:        elseExpr,
		Span:        Span{Start: start, End: end},
	}, nil
}

func (p *sqlParser) infixPrecedence() int {
	switch p.cur.Type {
	case TokenOr:
		return precOr
	case TokenXor:
		return precXor
	case TokenAnd:
		return precAnd
	case TokenEq, TokenNE, TokenLT, TokenLE, TokenGT, TokenGE,
		TokenIs, TokenIn, TokenBetween, TokenLike, TokenRegexp:
		return precComparison
	case TokenNot:
		switch p.peek.Type {
		case TokenIn, TokenBetween, TokenLike, TokenRegexp:
			return precComparison
		}
		return precLowest
	case TokenLShift, TokenRShift:
		return precShift
	case TokenPlus, TokenMinus:
		return precAdd
	case TokenStar, TokenSlash, TokenPercent:
		return precMul
	default:
		return precLowest
	}
}

func (p *sqlParser) parseInfix(left ExprNode, prec int) (ExprNode, error) {
	switch p.cur.Type {
	case TokenIs:
		return p.parseIsExpr(left)
	case TokenIn:
		return p.parseInExpr(left, false)
	case TokenBetween:
		return p.parseBetweenExpr(left, false)
	case TokenLike:
		return p.parseLikeExpr(left, false)
	case TokenRegexp:
		return p.parseRegexpExpr(left, false)
	case TokenNot:
		p.advance() // consume NOT
		switch p.cur.Type {
		case TokenIn:
			return p.parseInExpr(left, true)
		case TokenBetween:
			return p.parseBetweenExpr(left, true)
		case TokenLike:
			return p.parseLikeExpr(left, true)
		case TokenRegexp:
			return p.parseRegexpExpr(left, true)
		default:
			return nil, p.errorf(p.cur, "unexpected token %s (%q) after NOT", p.cur.Type, p.cur.Literal)
		}
	default:
		op, ok := tokenToBinaryOp(p.cur.Type)
		if !ok {
			return nil, p.errorf(p.cur, "unexpected infix operator %s (%q)", p.cur.Type, p.cur.Literal)
		}
		p.advance() // consume binary operator
		right, err := p.parseExpr(prec)
		if err != nil {
			return nil, err
		}
		return &BinaryExpr{
			Op:    op,
			Left:  left,
			Right: right,
			Span:  Span{Start: left.NodeSpan().Start, End: right.NodeSpan().End},
		}, nil
	}
}

func (p *sqlParser) parseIsExpr(left ExprNode) (ExprNode, error) {
	p.advance() // consume IS
	not := false
	if p.cur.Type == TokenNot {
		not = true
		p.advance()
	}
	switch p.cur.Type {
	case TokenNull:
		end := p.cur.Span.End
		p.advance()
		return &IsNullExpr{
			Expr: left,
			Not:  not,
			Span: Span{Start: left.NodeSpan().Start, End: end},
		}, nil
	case TokenTrue:
		end := p.cur.Span.End
		p.advance()
		return &IsTruthExpr{
			Expr: left,
			Not:  not,
			True: true,
			Span: Span{Start: left.NodeSpan().Start, End: end},
		}, nil
	case TokenFalse:
		end := p.cur.Span.End
		p.advance()
		return &IsTruthExpr{
			Expr: left,
			Not:  not,
			True: false,
			Span: Span{Start: left.NodeSpan().Start, End: end},
		}, nil
	default:
		return nil, p.errorf(p.cur, "expected NULL, TRUE, or FALSE after IS, got %s (%q)", p.cur.Type, p.cur.Literal)
	}
}

func (p *sqlParser) parseInExpr(left ExprNode, not bool) (*InExpr, error) {
	p.advance() // consume IN
	if p.cur.Type != TokenLParen {
		return nil, p.errorf(p.cur, "expected '(' after IN, got %s (%q)", p.cur.Type, p.cur.Literal)
	}
	p.advance() // consume '('

	var list []ExprNode
	for {
		item, err := p.parseExpr(precLowest)
		if err != nil {
			return nil, err
		}
		list = append(list, item)
		if p.cur.Type != TokenComma {
			break
		}
		p.advance() // consume ','
	}
	if p.cur.Type != TokenRParen {
		return nil, p.errorf(p.cur, "expected ')' after IN list, got %s (%q)", p.cur.Type, p.cur.Literal)
	}
	end := p.cur.Span.End
	p.advance() // consume ')'
	return &InExpr{
		Expr: left,
		List: list,
		Not:  not,
		Span: Span{Start: left.NodeSpan().Start, End: end},
	}, nil
}

func (p *sqlParser) parseBetweenExpr(left ExprNode, not bool) (*BetweenExpr, error) {
	p.advance() // consume BETWEEN
	// Parse bounds at precComparison so the delimiter AND is not consumed as a logical operator.
	low, err := p.parseExpr(precComparison)
	if err != nil {
		return nil, err
	}
	if p.cur.Type != TokenAnd {
		return nil, p.errorf(p.cur, "expected AND in BETWEEN expression, got %s (%q)", p.cur.Type, p.cur.Literal)
	}
	p.advance() // consume AND
	high, err := p.parseExpr(precComparison)
	if err != nil {
		return nil, err
	}
	return &BetweenExpr{
		Expr:  left,
		Left:  low,
		Right: high,
		Not:   not,
		Span:  Span{Start: left.NodeSpan().Start, End: high.NodeSpan().End},
	}, nil
}

func (p *sqlParser) parseLikeExpr(left ExprNode, not bool) (*LikeExpr, error) {
	p.advance() // consume LIKE
	pat, err := p.parseExpr(precComparison)
	if err != nil {
		return nil, err
	}
	return &LikeExpr{
		Expr:    left,
		Pattern: pat,
		Not:     not,
		Span:    Span{Start: left.NodeSpan().Start, End: pat.NodeSpan().End},
	}, nil
}

func (p *sqlParser) parseRegexpExpr(left ExprNode, not bool) (*RegexpExpr, error) {
	p.advance() // consume REGEXP / RLIKE
	pat, err := p.parseExpr(precComparison)
	if err != nil {
		return nil, err
	}
	return &RegexpExpr{
		Expr:    left,
		Pattern: pat,
		Not:     not,
		Span:    Span{Start: left.NodeSpan().Start, End: pat.NodeSpan().End},
	}, nil
}

func tokenToBinaryOp(t TokenType) (BinaryOp, bool) {
	switch t {
	case TokenAnd:
		return OpAnd, true
	case TokenOr:
		return OpOr, true
	case TokenXor:
		return OpXor, true
	case TokenPlus:
		return OpPlus, true
	case TokenMinus:
		return OpMinus, true
	case TokenStar:
		return OpMul, true
	case TokenSlash:
		return OpDiv, true
	case TokenPercent:
		return OpMod, true
	case TokenLShift:
		return OpLShift, true
	case TokenRShift:
		return OpRShift, true
	case TokenEq:
		return OpEQ, true
	case TokenNE:
		return OpNE, true
	case TokenLT:
		return OpLT, true
	case TokenLE:
		return OpLE, true
	case TokenGT:
		return OpGT, true
	case TokenGE:
		return OpGE, true
	default:
		return 0, false
	}
}
