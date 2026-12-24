# Compiler implementation guide for ISO/IEC 14977 FoLang grammar

## Read this first

The `folang.iso.ebnf` file is **ISO 14977-style notation**, with legal `(* ... *)` comments and ISO special sequences `? ... ?`. It has passed a structural production/reference check, **not** an independent ISO conformance certification or formal unambiguity proof. Comments are not machine-executable. The normative language reference governs all differences.

## Pipeline

```text
UTF-8 validation / BOM / comment recognition
  -> compiler-owned directive and operator discovery
  -> lexer with complete operator table and source-location spans
  -> structural parser (using file role entrypoint)
  -> CST/AST that preserves metadata arguments exactly
  -> metadata registration and placement validation
  -> symbol graph, owners, lexical contexts and import resolution
  -> generic binder/type/class/overload/member resolution
  -> effect/lifecycle/dependent/existential checks
  -> feature-set/backend validation -> HIR
```

## ANTLR 4 + Go

- Translate ISO meta-identifiers into ANTLR identifiers, commas into concatenation, `{...}` into `(...)*`, `[...]` into `(...)?` and alternatives into `|`.
- Build distinct lexer rules for hard-reserved roots and fixed punctuation. The set of permitted `co.*` annotation names must be recognized by the built-in registry **after full-name parsing**, not by 70 separate keywords.
- Permit custom operators only through a project-aware token stream/lexer, or use a separate Pratt expression parser; a fixed `.g4` will not automatically adapt to arbitrary registered precedence.
- Parse type/value ambiguous forms as a neutral CST until the named target and type arguments are resolved.
- Do not put generic type-marker lookup, overload selection or existential witness inference into lexical predicates; implement them in the Go semantic passes.
- Map syntax errors to `UnexpectedToken`, `ExpectedToken` or `InvalidSyntax`; map typed issues to the registered specific diagnostics.

## Bison / LR

- Convert EBNF optional/repetition syntax into explicit epsilon/list productions.
- Choose token numbers for fixed operators and expose custom-operator metadata from the scanner.
- Keep type-vs-expression and receiver-vs-callable categories distinct in AST representation; GLR may be used to preserve alternatives pending resolution, but it does not determine semantic admissibility.
- Runtime operator precedence is not automatically supported by static `%left`/`%right` declarations.

## PEG

- Convert EBNF into a PEG dialect and audit ordered-choice precedence; ISO EBNF alternatives are **unordered**, so naively translating `A | B` to `A / B` can change what is accepted.
- Prevent valid prefixes of longer numeric, symbolic, and qualified tokens from matching prematurely; use boundary checks and a token layer.

## Handwritten Go parser

- Use explicit scanner state for UTF-8, comments, literals and registered symbolic runs.
- Parse expressions using Pratt binding powers from the reference operator table.
- Parse declarations using context-aware entry functions, but leave type-resolution questions for the semantic analyzer.

## Syntax is not semantics

A successful parse does not imply valid source placement, resolved symbol identity, generic constraints, callable overload eligibility, class member conflicts, effect consistency, or backend support. These are separate mandatory compiler passes.

## Known blockers

The normative reference does not exhaustively enumerate all string/char escapes, numeric suffixes or hexadecimal-float rules. The ISO special sequences accurately signal that the lexer specification is not yet closed. Do not replace them with wildcard character classes merely to satisfy a generator.
