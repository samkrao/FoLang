# Open normative and implementation issues

This list is **not permission** to add language syntax. `language-ref(4).md` is authoritative; the accompanying ISO EBNF is a derived implementation aid.

| ID | Issue | Normative source | Consequence |
|---|---|---|---|
| OPEN-LEX-01 | Integer suffix spelling, exhaustive radix prefix case spellings | 100–106 | `integer suffix` remains an ISO special sequence; do not accept candidate syntax by default. |
| OPEN-LEX-02 | Full hexadecimal floating grammar, exact exponent obligations and suffix/backend support | 100–106 | `float suffix` is an ISO special sequence. |
| OPEN-LEX-03 | Escaped string and character code points and newline policy | 70–112 | `string character` and `character payload` remain ISO special sequences. |
| OPEN-OP-01 | Dynamic project custom-operator token alphabet/registration/precedence | 630–710, 895–899 | Requires preparser and operator table, not fixed ANTLR4 infix priorities. |
| OPEN-TYPE-01 | Which type-value arguments may be parsed as expressions before type-constructor resolution | 1179–1226, 2966–3010, 5217–5409 | Preserve neutral syntax and classify after symbol resolution. |
| OPEN-ASSIGN-01 | General expression assignment versus statement-only contexts | 688–710, 2056–2083 | Grammar includes precedence tier; semantic placement must validate. |
| OPEN-MATCH-01 | Exhaustive matcher-specific clause and guard syntax | 2859–2887 | Syntactic superset and typed pattern validation; no fabricated matcher alternatives. |
| OPEN-MACRO-01 | Metadata-defined macro sugar grammar can vary per declaration | 2533–2588 | Requires macro-expansion/compile-time transformation after basic parsing. |
| OPEN-CONTEXT-01 | Exhaustive context/parent path syntax and relationship indexing | 4922–5105, 5459–5573 | Context-dependent resolver and specialized AST nodes. |
| OPEN-STRUCT-01 | Exact separation of some single-identifier struct embed declarations versus anonymous member expression | 1474–1549 | Resolve type and ownership after parse. |

## Assessment

The EBNF is not a complete executable lexer/parser specification while OPEN-LEX-01/02/03 remain unresolved in the reference. Claims of *fully complete and ISO certified* would be inaccurate. The goal is highest practical extraction coverage without silently authoring new syntax. Each special sequence must be specified before any production lexer release.
