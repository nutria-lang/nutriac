package parser

import (
	"github.com/nutria-lang/nutriac/ast"
	"github.com/nutria-lang/nutriac/lexer"
	"github.com/nutria-lang/nutriac/token"
)

type Parser struct {
	l       *lexer.Lexer
	curTok  token.Token
	peekTok token.Token
}

func New(l *lexer.Lexer) *Parser {
	p := &Parser{l: l}

	// Read two tokens to fill curTok and peekTok
	p.nextToken()
	p.nextToken()

	return p
}

func (p *Parser) nextToken() {
	p.curTok = p.peekTok
	p.peekTok = p.l.NextToken()
}

func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{}

	for p.curTok.Type != token.EOF {
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}
		p.nextToken()
	}

	return program
}

func (p *Parser) parseStatement() ast.Statement {
	switch p.curTok.Type {
	case token.Ident:
		if p.peekTok.Type == token.Assign {
			return p.parseLetStatement()
		}
		return p.parseExpressionStatement()
	default:
		return p.parseExpressionStatement()
	}
}

func (p *Parser) parseLetStatement() *ast.LetStatement {
	stmt := &ast.LetStatement{Token: p.peekTok}
	name := &ast.Identifier{Token: p.curTok, Value: p.curTok.Literal}
	stmt.Name = name

	// consume identifier
	p.nextToken()

	// consume '='
	p.nextToken()

	stmt.Value = p.parseExpression()

	return stmt
}

func (p *Parser) parseExpressionStatement() *ast.ExpressionStatement {
	stmt := &ast.ExpressionStatement{Token: p.curTok}
	stmt.Expression = p.parseExpression()
	return stmt
}

func (p *Parser) parseExpression() ast.Expression {
	switch p.curTok.Type {
	case token.Ident:
		return &ast.Identifier{Token: p.curTok, Value: p.curTok.Literal}
	case token.Int, token.Float, token.String:
		return &ast.Identifier{Token: p.curTok, Value: p.curTok.Literal}
	default:
		return &ast.Identifier{Token: p.curTok, Value: p.curTok.Literal}
	}
}
