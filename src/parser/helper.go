package parser

import (
	"fmt"

	"github.com/samkrao/fo-lang/src/ast"
	symboltable "github.com/samkrao/fo-lang/src/context"
	"github.com/samkrao/fo-lang/src/scanlex"
)

func (p *Parser) expect(tok scanlex.TokenKind, context string) (bool, *scanlex.Token) {
	current := p.Peek(0)

	if current != nil && current.Kind == tok {
		return true, p.Next()
	}

	p.recordMissingToken(tok, current, context)
	return false, nil
}

func (p *Parser) expectWOS(tok scanlex.TokenKind, context string) (bool, *scanlex.Token) {
	current := p.PeekWOS(0)

	if current != nil && current.Kind == tok {
		return true, p.nextWOS()
	}

	p.recordMissingToken(tok, current, context)
	return false, nil
}

func (p *Parser) expectWOLB(tok scanlex.TokenKind, context string) (bool, *scanlex.Token) {
	current := p.PeekWOLB(0)

	if current != nil && current.Kind == tok {
		return true, p.nextWOLB()
	}

	p.recordMissingToken(tok, current, context)
	return false, nil
}

func (p *Parser) expectWOSLB(tok scanlex.TokenKind, context string) (bool, *scanlex.Token) {
	current := p.PeekWOSLB(0)

	if current != nil && current.Kind == tok {
		return true, p.nextWOSPLB()
	}

	p.recordMissingToken(tok, current, context)
	return false, nil
}

// recordMissingToken records an insertion at the lookahead position without
// changing the input stream. The caller decides how to resume its production.
func (p *Parser) recordMissingToken(expected scanlex.TokenKind, current *scanlex.Token, message string) {
	var span ast.Span
	var filename string
	if current != nil && current.StartPos != nil {
		pos := *current.StartPos
		span = ast.NewSpan(pos, pos)
		filename = pos.Fn
	}

	if p.Symbols == nil {
		p.Symbols = &symboltable.FolangSymbols{}
	}
	id := symboltable.SymbolID(fmt.Sprintf("missing-token:%q:%d:%d:%d", filename, span.Start.Offset, expected, len(p.InValidNodes)))
	p.Symbols.RegisterSymbol(&symboltable.InvalidSymbol{
		SymbolDetails: symboltable.SymbolDetails{
			SymbolId:         id,
			Name_:            symboltable.SymbolName(scanlex.TokenKindString(expected)),
			ResolutionState_: symboltable.Invalid,
		},
		InvalidId: id,
		Message:   message,
	})

	p.InValidNodes = append(p.InValidNodes, ast.InvalidSET{
		Span:            span,
		InValidSymbol:   id,
		ResolutionState: ast.INVALID,
		InvalidReason:   message,
		Code:            "MissingToken",
	})
}
