package parse

func (p *sqlParser) parseFuncCallExpr(nameTok token) (*FuncCallExpr, error) {
	p.advance() // consume '('
	var args []ExprNode
	if p.cur.Type != tokenRParen {
		for {
			arg, err := p.parseExpr(precLowest)
			if err != nil {
				return nil, err
			}
			args = append(args, arg)
			if p.cur.Type != tokenComma {
				break
			}
			p.advance() // consume ','
		}
	}
	if p.cur.Type != tokenRParen {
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
	if p.cur.Type != tokenRParen {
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
	if p.cur.Type != tokenWhen {
		var err error
		val, err = p.parseExpr(precLowest)
		if err != nil {
			return nil, err
		}
	}

	var whens []*WhenClause
	for p.cur.Type == tokenWhen {
		wStart := p.cur.Span.Start
		p.advance() // consume WHEN
		cond, err := p.parseExpr(precLowest)
		if err != nil {
			return nil, err
		}
		if p.cur.Type != tokenThen {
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
	if p.cur.Type == tokenElse {
		p.advance() // consume ELSE
		var err error
		elseExpr, err = p.parseExpr(precLowest)
		if err != nil {
			return nil, err
		}
	}

	if p.cur.Type != tokenEnd {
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
	case tokenOr:
		return precOr
	case tokenXor:
		return precXor
	case tokenAnd:
		return precAnd
	case tokenEq, tokenNE, tokenLT, tokenLE, tokenGT, tokenGE,
		tokenIs, tokenIn, tokenBetween, tokenLike, tokenRegexp:
		return precComparison
	case tokenNot:
		switch p.peek.Type {
		case tokenIn, tokenBetween, tokenLike, tokenRegexp:
			return precComparison
		}
		return precLowest
	case tokenLShift, tokenRShift:
		return precShift
	case tokenPlus, tokenMinus:
		return precAdd
	case tokenStar, tokenSlash, tokenPercent:
		return precMul
	default:
		return precLowest
	}
}

func (p *sqlParser) parseInfix(left ExprNode, prec int) (ExprNode, error) {
	switch p.cur.Type {
	case tokenIs:
		return p.parseIsExpr(left)
	case tokenIn:
		return p.parseInExpr(left, false)
	case tokenBetween:
		return p.parseBetweenExpr(left, false)
	case tokenLike:
		return p.parseLikeExpr(left, false)
	case tokenRegexp:
		return p.parseRegexpExpr(left, false)
	case tokenNot:
		p.advance() // consume NOT
		switch p.cur.Type {
		case tokenIn:
			return p.parseInExpr(left, true)
		case tokenBetween:
			return p.parseBetweenExpr(left, true)
		case tokenLike:
			return p.parseLikeExpr(left, true)
		case tokenRegexp:
			return p.parseRegexpExpr(left, true)
		default:
			return nil, p.errorf(p.cur, "unexpected token %s (%q) after NOT", p.cur.Type, p.cur.Literal)
		}
	default:
		op, ok := binaryOpByToken[p.cur.Type]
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
	if p.cur.Type == tokenNot {
		not = true
		p.advance()
	}
	switch p.cur.Type {
	case tokenNull:
		end := p.cur.Span.End
		p.advance()
		return &IsNullExpr{
			Expr: left,
			Not:  not,
			Span: Span{Start: left.NodeSpan().Start, End: end},
		}, nil
	case tokenTrue:
		end := p.cur.Span.End
		p.advance()
		return &IsTruthExpr{
			Expr: left,
			Not:  not,
			True: true,
			Span: Span{Start: left.NodeSpan().Start, End: end},
		}, nil
	case tokenFalse:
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
	if p.cur.Type != tokenLParen {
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
		if p.cur.Type != tokenComma {
			break
		}
		p.advance() // consume ','
	}
	if p.cur.Type != tokenRParen {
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
	if p.cur.Type != tokenAnd {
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

var binaryOpByToken = map[tokenType]BinaryOp{
	tokenAnd:     OpAnd,
	tokenOr:      OpOr,
	tokenXor:     OpXor,
	tokenPlus:    OpPlus,
	tokenMinus:   OpMinus,
	tokenStar:    OpMul,
	tokenSlash:   OpDiv,
	tokenPercent: OpMod,
	tokenLShift:  OpLShift,
	tokenRShift:  OpRShift,
	tokenEq:      OpEQ,
	tokenNE:      OpNE,
	tokenLT:      OpLT,
	tokenLE:      OpLE,
	tokenGT:      OpGT,
	tokenGE:      OpGE,
}
