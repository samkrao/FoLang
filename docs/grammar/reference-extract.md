# Source anchors for the FoLang derived grammar

The source is `/mnt/data/language-ref(4).md`, the user's uploaded normative reference. These line ranges locate the most relevant specification sections; they are not separate normative rules.

| Section | Source lines |
|---|---|
| Normative status / Appendix precedence | 12–62, 5604–5610 |
| Lexical profile and explicit statement termination | 66–138 |
| Named diagnostics | 181–273 |
| Backend capability contract | 357–391 |
| Symbols and lexical lookup | 951–976, 5459–5569 |
| Type constructors, generics, advanced type forms | 579–607, 1179–1422, 2904–3927 |
| Operator precedence and assignment forms | 630–710 |
| Aggregate and OOP declarations | 1427–2049, 4922–5105 |
| Callable forms, callbacks, partial application | 2116–2790 |
| Matching and condition chains | 2794–2887 |
| Effects and execution models | 2661–2703, 3932–4620 |
| Metadata registry and parsing/placement | 4743–4890 |

**Limitations:** The reference supplies a link to `./grammar/folang.ebnf` but not its contents. Some normative requirements depend on other stdlib APIs or language sections, so the working grammar deliberately contains semantic/contextual placeholders. The absence of a complete stand-alone production for every example does not mean the language forbids it.

## Reference v4 change

Line 4751: `@co.dap.enablepartialparams` explicitly belongs to built-in `ANNOTATION`; lines 2262–2311 describe partial parameter calls.
