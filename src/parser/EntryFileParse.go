package parser

import (
	"strings"

	"github.com/samkrao/fo-lang/src/ast"
	symboltable "github.com/samkrao/fo-lang/src/context"
	"github.com/samkrao/fo-lang/src/scanlex"
)

func (parser *Parser) parseEntry() ast.SET {

	parser.collectPragmasAndorDirevites()

	parser.parseStatemtnsAndOrExpressions()
	return ast.SourceFile{}
}

func (parser *Parser) collectPragmasAndorDirevites() ast.SET {

	ListOfPragmas := ast.ListOfSET{}
	for !parser.IsEOF() {
		tok := parser.PeekWOS(0)
		if tok.Kind == scanlex.BUILT_INS_FOL && tok.SubKind == scanlex.DIRECTIVES {
			state := 0

			metaData := symboltable.MetaDataApplication{}

			if strings.HasPrefix(tok.Value, "@co.pdap") && (state == 0) {
				metaData.Kind_ = symboltable.Pragma

			} else if strings.HasPrefix(tok.Value, "@co.ddap") && (state == 0 || state == 1) {
				metaData.Kind_ = symboltable.Directive
				if state == 0 {

					state = 1
				}

			} else {
				ListOfPragmas.ResolutionState = ast.INVALID
				ListOfPragmas.Items = append(ListOfPragmas.Items, ast.InvalidSET{})

			}
			parser.nextWOS() // consume the directive token
			parser.expectWOS(scanlex.OPEN_PAREN, "Missing opening parenthesis after directive")
			metaData.Attributes = parser.parseMetaData()
			parser.expectWOS(scanlex.CLOSE_PAREN, "Missing closing parenthesis after directive")
			parser.expectWOS(scanlex.NEWLINE, "Missing newline after directive")
			continue
		}

		break
	}
	return ast.SourceFile{}
}

func (parser *Parser) parseDecoratorAndorAnnotation() ast.SET {

	for !parser.IsEOF() {
		tok := parser.PeekWOS(0)
		metaData := symboltable.MetaDataApplication{}

		if (strings.HasPrefix(tok.Value, "@co.dap") && tok.SubKind == scanlex.DIRECTIVES) || tok.Kind == scanlex.CUSTOM_ANNOT_DECOR {
			if parser.IsAnnotation(tok) {
				metaData.Kind_ = symboltable.Annotation
			} else {
				metaData.Kind_ = symboltable.Decorator
			}

			parser.nextWOS() // consume the directive token
			parser.expectWOS(scanlex.OPEN_PAREN, "Missing opening parenthesis after directive")
			metaData.Attributes = parser.parseMetaData()
			parser.expectWOS(scanlex.CLOSE_PAREN, "Missing closing parenthesis after directive")
			parser.expectWOS(scanlex.NEWLINE, "Missing newline after directive")
			continue
		} else {
			break

		}
	}
	return ast.SourceFile{}
}

func (parser *Parser) parseMetaData() []symboltable.MetaDataValue {
	var metaDatas []symboltable.MetaDataValue = []symboltable.MetaDataValue{}
	for !parser.IsEOF() && parser.PeekWOS(0).Kind != scanlex.CLOSE_PAREN {
		idx := 1

		for {
			before := parser.PeekWOS(0)
			if parser.PeekWOS(1).Kind == scanlex.EQUALS {
				ok, tok := parser.expectWOS(scanlex.IDENTIFIER, "Missing Key or Value in metadata")
				parser.expectWOS(scanlex.EQUALS, "Missing equals sign in metadata")
				value := parser.ParserMetaDataAttributeValue()
				if ok {
					metaDatas = append(metaDatas, symboltable.MetaDataValue{Key: tok.Value, Value: value, SourceIndex: idx})
				}
			} else {
				value := parser.ParserMetaDataAttributeValue()
				if value == nil {
					// The enclosing production handles its own delimiter.
					return metaDatas
				}
				metaDatas = append(metaDatas, symboltable.MetaDataValue{Value: value, OnlyValue: true, SourceIndex: idx})
			}
			if parser.PeekWOS(0) == before {
				return metaDatas
			}
			if parser.PeekWOS(0).Kind == scanlex.COMMA {
				parser.nextWOS() // consume the comma
			} else {
				break
			}
			idx = idx + 1
		}

	}
	return metaDatas
}

func (parser *Parser) ParserMetaDataAttributeValue() any {
	if parser.PeekWOS(0).Kind == scanlex.STRING {
		return parser.nextWOS().Value
	} else if parser.PeekWOS(0).Kind == scanlex.CHAR {
		return parser.nextWOS().Value
	} else if parser.PeekWOS(0).Kind == scanlex.IDENTIFIER || parser.PeekWOS(0).Kind == scanlex.COMPOSITE_IDENTIFIER || parser.Stream.Peek(0).Kind == scanlex.BUILT_INS_FOL || parser.Stream.Peek(0).Kind == scanlex.KEYWORD {
		return parser.nextWOS().Value
	} else if parser.PeekWOS(0).Kind == scanlex.NUMBER {
		return parser.nextWOS().Value
	} else if parser.PeekWOS(0).Kind == scanlex.BOOL {
		return parser.nextWOS().Value
	} else {
		if parser.PeekWOS(0).Kind == scanlex.OPEN_PAREN {
			parser.nextWOS() // consume the open paren
			value := parser.parseMetaData()
			parser.expectWOS(scanlex.CLOSE_PAREN, "Missing closing parenthesis after directive")
			return value
		} else if parser.PeekWOS(0).Kind == scanlex.OPEN_BRACKET {
			parser.nextWOS() // consume the open bracket
			value := parser.parseMetaData()
			parser.expectWOS(scanlex.CLOSE_BRACKET, "Missing closing bracket after directive")
			return value
		} else if parser.PeekWOS(0).Kind == scanlex.OPEN_CURLY {
			parser.nextWOS() // consume the open curly
			value := parser.parseMetaData()
			parser.expectWOS(scanlex.CLOSE_CURLY, "Missing closing curly after directive")
			return value
		} else {
			return nil
		}
	}

}
func (parser Parser) IsAnnotation(tok *scanlex.Token) bool {

	return false
}
