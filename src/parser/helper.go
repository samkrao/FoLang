package parser

import (
	"github.com/samkrao/fo-lang/src/scanlex"
)

func (p *Parser) expect(tok scanlex.TokenKind, context string) (bool, *scanlex.Token) {
	current := p.Peek(0)

	if current != nil && current.Kind == tok {
		return true, p.Next()
	}

	return false, scanlex.NewInvalidToken(current, context)

}
func (p *Parser) expectWOS(tok scanlex.TokenKind, context string) (bool, *scanlex.Token) {
	current := p.PeekWOS(0)

	if current != nil && current.Kind == tok {
		return true, p.nextWOS()
	}

	return false, scanlex.NewInvalidToken(current, context)

}

func (p *Parser) expectWOLB(tok scanlex.TokenKind, context string) (bool, *scanlex.Token) {
	current := p.PeekWOLB(0)

	if current != nil && current.Kind == tok {
		return true, p.nextWOLB()
	}

	return false, scanlex.NewInvalidToken(current, context)

}

func (p *Parser) expectWOSLB(tok scanlex.TokenKind, context string) (bool, *scanlex.Token) {
	current := p.PeekWOSLB(0)

	if current != nil && current.Kind == tok {
		return true, p.nextWOSPLB()
	}

	return false, scanlex.NewInvalidToken(current, context)

}
