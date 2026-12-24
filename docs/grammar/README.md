# FoLang ISO/IEC 14977-style grammar — comprehensive revision (2026-12-24)

**Normative source:** `language-ref(4).md` (latest user-supplied reference). This grammar is **derived**, not itself normative.

## Files

- `folang.iso.ebnf`: expanded ISO-style grammar with inline standard-form comments for implementation phases, source locations, ambiguity and diagnostics.
- `COVERAGE.md`: section-by-section inventory of the normative reference.
- `OPEN-ISSUES.md`: deliberately unresolved lexical/syntactic questions; no speculative additions to language syntax.
- `GENERATOR-GUIDE.md`: ANTLR4/Go, Bison/LR, PEG and Go-parser conversion guidance.
- `VALIDATION.md`: reproducible grammar production/reference structural validation.

## Claims and limits

The grammar includes 336 production definitions and 1339 source lines. This is substantially broader than the earlier ~668-line version and now includes kind-specific declaration bodies, an exact built-in metadata name catalog, literal token cores, named callable types, anonymous classes, dependent/existential/polymorphic type constructs, contextual expressions, and operator parsing hints. **Do not interpret its size as proof of full language completeness.**

Still outstanding: exact literal escapes/suffixes in the normative reference; macro-defined extensions; formal ISO standard conformance checker and parser generator conflict tests. The grammar's `? ... ?` lexical special sequences intentionally make missing knowledge visible.
