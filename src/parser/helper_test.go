package parser

import (
	"strings"
	"testing"

	"github.com/samkrao/fo-lang/src/ast"
	symboltable "github.com/samkrao/fo-lang/src/context"
	"github.com/samkrao/fo-lang/src/scanlex"
)

func TestExpectMissingTokenPreservesLookahead(t *testing.T) {
	tests := []struct {
		name   string
		prefix string
		expect func(*Parser, scanlex.TokenKind, string) (bool, *scanlex.Token)
	}{
		{"expect", "", (*Parser).expect},
		{"expectWOS", " ", (*Parser).expectWOS},
		{"expectWOLB", "\n", (*Parser).expectWOLB},
		{"expectWOSLB", " \n ", (*Parser).expectWOSLB},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Parser{Stream: scanlex.NewTokenStream([]byte(tt.prefix+"{}"), "test.fol", nil)}
			current := p.Peek(0)
			brace := p.PeekWOSLB(0)
			const message = "Expected '=' before body"

			if ok, token := tt.expect(&p, scanlex.ASSIGNMENT, message); ok || token != nil {
				t.Fatalf("missing '=' returned (%v, %v), want (false, nil)", ok, token)
			}
			if p.Peek(0) != current || current.State != scanlex.TokenPending || brace.State != scanlex.TokenPending || brace.Message != "" {
				t.Fatal("failed expectation changed the cursor, trivia, or opening brace")
			}
			if len(p.InValidNodes) != 1 {
				t.Fatalf("expected one diagnostic, got %d", len(p.InValidNodes))
			}
			node := p.InValidNodes[0].(ast.InvalidSET)
			if want := ast.NewSpan(*brace.StartPos, *brace.StartPos); node.Span != want || node.Code != "MissingToken" || node.InvalidReason != message || node.ResolutionState != ast.INVALID {
				t.Fatalf("incorrect missing-token node: %+v", node)
			}
			symbol, ok := p.Symbols.GetSymbol(node.InValidSymbol).(*symboltable.InvalidSymbol)
			if !ok || node.InValidSymbol == "" || symbol.GetName() != "ASSIGNMENT" || symbol.Message != message {
				t.Fatalf("incorrect missing-token symbol: %+v", symbol)
			}

			if ok, token := tt.expect(&p, scanlex.OPEN_CURLY, "Expected '{'"); !ok || token != brace || brace.State != scanlex.TokenProcessed {
				t.Fatal("the next production could not consume the original opening brace")
			}
			if p.Peek(0).Kind != scanlex.CLOSE_CURLY || len(p.InValidNodes) != 1 {
				t.Fatal("successful expectation did not advance exactly past the brace")
			}
		})
	}
}

func TestExpectMissingTokenAtEOF(t *testing.T) {
	p := Parser{Stream: scanlex.NewTokenStream([]byte("{{}"), "test.fol", nil)}
	p.expect(scanlex.OPEN_CURLY, "Expected outer '{'")
	p.expect(scanlex.OPEN_CURLY, "Expected inner '{'")
	p.expect(scanlex.CLOSE_CURLY, "Expected inner '}'")
	eof := p.Peek(0)

	if ok, _ := p.expect(scanlex.CLOSE_CURLY, "Expected outer '}'"); ok || p.Peek(0) != eof || eof.State != scanlex.TokenPending {
		t.Fatal("missing closing brace changed the EOF token")
	}
	if len(p.InValidNodes) != 1 {
		t.Fatalf("expected one diagnostic, got %d", len(p.InValidNodes))
	}
	node := p.InValidNodes[0].(ast.InvalidSET)
	if want := ast.NewSpan(*eof.StartPos, *eof.StartPos); node.Span != want {
		t.Fatalf("missing brace span = %+v, want %+v", node.Span, want)
	}
}

func TestParseCollectsMissingTokensAcrossDirectives(t *testing.T) {
	source := "@co.ddap.use(foo\n@co.ddap.use bar)\n"
	p := Parser{Stream: scanlex.NewTokenStream([]byte(source), "test.fol", nil)}
	p.Parse()

	if !p.IsEOF() || len(p.InValidNodes) != 2 {
		t.Fatalf("expected parsing to reach EOF with two diagnostics, got EOF=%v and %v", p.IsEOF(), p.InValidNodes)
	}
	wantOffsets := []int{strings.IndexByte(source, '\n'), strings.Index(source, "bar")}
	for i, invalid := range p.InValidNodes {
		node := invalid.(ast.InvalidSET)
		if node.Span.Start.Offset != wantOffsets[i] || node.Span.Start != node.Span.End {
			t.Errorf("diagnostic %d span = %+v, want insertion at %d", i, node.Span, wantOffsets[i])
		}
	}
}
