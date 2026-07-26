package parser

import (
	"monkey/ast"
	"monkey/token"
	"monkey/lexer"
)

type Parser struct {
	l *lexer.Lexer
	peekToken token.Token
	currToken token.Token
}

func New(l *lexer.Lexer) *Parser {
	p := &Parser{l : l}
	p.nextToken()
	p.nextToken()

	return p
}

func (p *Parser) nextToken() {
	p.currToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

func (p *Parser) ParseProgram() *ast.Program {
	return nil
}
