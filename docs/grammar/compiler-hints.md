# FoLang grammar implementation hints — ISO/IEC 14977 companion

**Source of truth:** `language-ref(4).md` (24 December 2026). The source reference is normative; this file and the ISO EBNF are derived compiler-engineering aids. ISO comments are grammatically inert; generator adapters must explicitly implement the described behavior. Reference line numbers refer to the uploaded Markdown.

## Comment format

The EBNF uses ONLY ISO comment delimiters, with no generator-specific directives in the grammar itself.

```ebnf
function declaration = function head, ( "=", callable body | "=", expression, ";" | function chain ) ;
(* [H010] PHASE: RESOLVE,VALIDATE.
   ACTION: Determine overload identity from owner, receiver and parameters.
   DIAGNOSTIC: OverloadNotAllowed / DuplicateCallableSignature.
   PORTING: Build canonical signatures after parsing.
   SOURCE: language-ref(4).md lines 218-238; 2988-3010; 3146-3167.
*)
```

A comment field is a specification-to-implementation **trace**, not a syntactic constraint and not a semantic predicate executed by EBNF tools. `PORTING` text is advisory implementation technique; `ACTION` derives from the reference unless separately described as open.

## Generator integration models

| Requirement | ANTLR 4 / Go target | Bison/LR | PEG | Existing handwritten Go frontend |
|---|---|---|---|---|
| Standard production syntax | Convert meta identifiers to camelCase, `,` sequence to adjacency, `|`, `[]` to `?`, `{}` to `*` | Lower to `: ... ;`, introduce repetitions via helper nonterminals | Transform into ordered-choice and repetition syntax; audit choice ordering | Convert EBNF productions to recursive-descent functions |
| Lexical BOM/comments/identifiers | Lexer rules, optional custom TokenSource | Flex/custom lexer | Scanner rules with explicit ordered matching | Keep `scanlex` lexer |
| Built-in operator precedence | Encode expression levels or ANTLR precedence rules | `%left`, `%right`, `%nonassoc` or precedence levels | Pratt adapter or layered grammar | Pratt parser |
| Per-project custom operators | **Not** automatic with static `.g4`: preparse operator registry and adapt expression parser/tokenization | Pre-lex operator token+Pratt subparser or regenerate grammar | Runtime Pratt subparser/token-classifier | Keep preparse + Pratt |
| Declaration ownership and metadata categories | Go parse-tree visitor with context/metadata validator | Semantic validation after AST | Semantic validation after AST | Existing AST + symbol table passes |
| Type-position generic markers | Resolve after parse using attached `types=` list | Resolve after parse | Resolve after parse | Lookup using generic owner context |
| Overload/constructor/type semantics | Go symbol/type checker | Semantic pass | Semantic pass | Existing semantic passes |
| Backend feature set | Validate resolved feature evidence after semantic analysis | Same | Same | `features.Default().Validate(...)` |
| Diagnostic IDs | Map recognizer errors, then emit stable type/metadata diagnostics in Go | Same | Same | Existing named diagnostic registry |

**Critical portability caution:** The EBNF is ISO-style notation, not an ANTLR, Bison, or PEG input file. A pure textual rewrite is insufficient for precedence tables, dynamic operator registration, left-recursion/ambiguities, lexical special sequences, semantic classification, and AST generation.

## Cross-reference of enhanced production hints

| ID | ISO production / scope | Additional work | Phase | Source lines |
|---|---|---|---|---|
| H001 | `source file` | Source role and declarations | CONTEXT | 751–835, 2891–2902 |
| H002 | `identifier` | UTF-8, identifier validity, reserved roots | LEX | 70–98, 612–626 |
| H003 | `reference path` | Qualified lookup without fallback | RESOLVE | 951–976 |
| H004 | `metadata application` | Attachment and category | PARSE/CONTEXT | 114–138, 4136–4174, 4743–4890 |
| H005 | `metadata expression` | Built-in-specific type-valued fields | PARSE/RESOLVE | 3012–3067, 4743–4830 |
| H006 | `kind body` | Per-kind member constraints | CONTEXT | 1427–1471, 1553–1738, 2005–2052 |
| H007 | `type primary` | Type-position classification | PARSE/RESOLVE | 2966–3010, 3477–3744 |
| H008 | `generic marker` | Immediately associated generic metadata | RESOLVE | 2966–3010 |
| H009 | `type or value args` | Type versus dependent value indices | RESOLVE/TYPECHECK | 1179–1199, 5217–5409 |
| H010 | `function declaration` | Overload identity/eligibility | RESOLVE/VALIDATE | 218–238, 2988–3010, 3146–3167 |
| H011 | `function head` | Named callable implementation and receivers | PARSE/RESOLVE | 2116–2335 |
| H012 | `parameter` | `~`, `?`, defaults and variadics | PARSE/TYPECHECK | 2190–2244, 2262–2311 |
| H013 | `call argument` | Partial parameter `?` + annotation required | RESOLVE/VALIDATE | 2262–2311, 4751 |
| H014 | `assignment expression` | Assignment context qualification | PARSE/VALIDATE | 656–710, 2056–2083 |
| H015 | `expression` | Operator registry and precedence | PREPARSE/PARSE | 630–710, 895–899 |
| H016 | `power expression` | Right-associative exponent; prefix order | PARSE | 688–710 |
| H017 | `postfix expression` | Lifecycle `::` vs `.` | PARSE/RESOLVE | 688–710, 4922–5105 |
| H018 | `construction expression` | Constructor `:` binding and semicolon | PARSE/RESOLVE | 114–138, 3511–3557 |
| H019 | `lambda expression` | Direct receiver-qualified callback | CONTEXT | 2775–2790 |
| H020 | `forall type` | Named complete RHS + scope | CONTEXT/RESOLVE | 3677–3744 |
| H021 | `exists type` | Witness identity/correlation | RESOLVE/TYPECHECK | 3477–3675 |
| H022 | `generic type marker` | Class-owned alias `co.generic(T)` | CONTEXT/RESOLVE | 3448–3461 |
| H023 | `block` | Explicit termination, no ASI | PARSE | 108–138, 1970–1999 |
| H024 | `enum state` | Named state payload calls | CONTEXT/TYPECHECK | 2005–2052 |
| H025 | `type declaration` | Associated/class type placement | CONTEXT | 1278–1294, 3421–3475 |
| H026 | `prefixed call` | Immediate call effect prefix | CONTEXT | 3932–3957, 4136–4174 |
| H027 | `lifecycle declaration` | Generic lifecycle true gate | VALIDATE | 2963–2964, 4922–5105 |
| H028 | lexical rules (global comment) | BOM, comments, separators, operators | LEX/PREPARSE | 70–138, 630–710 |
| H029 | backend contract (global comment) | Feature evidence, runtime ops | BACKEND | 181–273, 357–390 |
| H030 | diagnostic policy (global comment) | Named diagnostics, avoid guesses | VALIDATE | 181–273, 951–976 |

## Normative caveats and remaining derivation limits

1. The reference explicitly says its **normative prose and lexical requirements** take precedence over Appendix A's derived EBNF. The externally linked original `grammar/folang.ebnf` was not supplied with the Markdown upload.
2. ISO special sequences of the form `? lexical contract ?` are deliberately opaque terminals where complete lexical forms are not specified as formal regex-like productions. Such special sequences are standard ISO EBNF notation but **must be concretized for any working lexer**.
3. The existing 135-production grammar is **not proven complete** for every source form in the 5,611-line reference, nor proven unambiguous or accepted by a third-party ISO validator. The grammar's non-context-free obligations and open items are recorded separately.
4. Existing ambiguity `Axx` hint codes in the earlier derived file were not always aligned with the row numbering in `ambiguity-rules.md`. The new `H001`–`H030` IDs are unique and map unambiguously in the table above. Older `Axx` comments remain as historical inline tags and should be read with their own text and source lines, not assumed to reference identical numeric rows.
5. `@co.dap.enablepartialparams` **is registered** in the `ANNOTATION` inventory in v4 (line 4751); a `?` call argument still needs semantic eligibility checking.
6. ISO EBNF can encode grammar syntax, but cannot require an ANTLR parser generator to interpret comments. To automate this integration, a separate hint extractor/build tool may read `Hxxx` comments and generate validation stubs or static checks; doing so is a project-specific compiler-build task.

## Suggested verification sequence

1. Tokenize and parse the ISO grammar with an ISO/IEC 14977-conformant grammar reader (not yet performed here). Confirm no unclosed strings/comments, duplicate names, undefined references, or malformed factors.
2. Build a coverage matrix mapping every normative source form to a production and positive/negative conformance tests.
3. Generate grammar for target parser (ANTLR etc.). Check grammar warnings, unresolved lookaheads, and actual fixtures.
4. Confirm semantic diagnostics and backend restrictions in Go.
5. Diff generated AST/HIR from the existing implementation for shared conformance cases.
