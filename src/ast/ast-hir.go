// Package ast defines the resolved high-level intermediate representation
// produced by the FoLang frontend. Nodes retain source structure and spans;
// canonical semantic identity and classification live in context symbols.
package ast

import symboltable "github.com/samkrao/fo-lang/src/context"

// NodeKind is retained for parser-facing compatibility. A concrete node
// is classified by its NodeKind() method; the symbol graph owns semantics.
type NodeKind string

// SET is the common interface for every AST/HIR node. Concrete nodes keep
// structural child roles explicit; canonical semantics live in symbols.
type SET interface {
	Spanned
	NodeKind() string
}

// Def is implemented by declarations that introduce a symbol.
type Def interface {
	SET
	def()
}

// Stmt is implemented by executable or control-flow instructions.
type Stmt interface {
	SET
	stmt()
}

// Expr is implemented by constructs that produce a value or effect.
type Expr interface {
	SET
	expr()
}

// Type is implemented by source type expressions. Symbol resolves to the
// canonical semantic type record once resolution completes.
type Type interface {
	SET
	_type()
}

// Pattern is implemented by match and destructuring patterns.
type Pattern interface {
	SET
	pattern()
}

// Binder is implemented by patterns that introduce symbols.
type Binder interface {
	BoundSymbols() []symboltable.SymbolID
}

type ResolutionState string

const (
	NOTSTARTED          ResolutionState = "Not_Started"
	DIRTY               ResolutionState = "Dirty"
	INVALID             ResolutionState = "Invalid"
	VALID               ResolutionState = "Valid"
	PARTIALLY_VALIDATED ResolutionState = "Partially_Validated"
)

// MetadataRef preserves the occurrence span while referring to the canonical
// MetaDataApplication record in FolangSymbols.SymbolsById.
type MetadataRef struct {
	Span
	Symbol          symboltable.SymbolID
	ResolutionState ResolutionState
}

func (MetadataRef) NodeKind() string { return "MetadataRef" }

// Block retains ordered body items and the optional unterminated tail
// expression that supplies the block's value.
type Block struct {
	Span
	Items           []SET
	Result          Expr
	ResolutionState ResolutionState
}

func (Block) NodeKind() string { return "Block" }

type ListOfSET struct {
	Span
	Items           []SET
	ResolutionState ResolutionState
}

func (ListOfSET) NodeKind() string { return "ListOfSET" }

// SourceFile is the serialization/parser root. Directives and pragmas attach
// here rather than to the file's primary declaration.
type SourceFile struct {
	Span
	Filename        string
	Metadata        []MetadataRef
	Items           []SET
	ResolutionState ResolutionState
}

func (SourceFile) NodeKind() string { return "SourceFile" }

type InvalidSET struct {
	Span
	InValidSymbol   symboltable.SymbolID
	ResolutionState ResolutionState
	InvalidReason   string
	Code            string
}

func (InvalidSET) NodeKind() string { return "InvalidSET" }

var _ SET = InvalidSET{}
