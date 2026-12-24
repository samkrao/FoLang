# FoLang ambiguity inventory and deterministic resolution rules

**Source:** `language-ref(4).md` (uploaded 24 December 2026), normative language reference. **Scope:** parser, lexical scanner, symbol resolution, overloads, type context, metadata, OOP, generic constructs, and runtime dispatch. This is a **derived aid**, not a specification change. The reference's Appendix A links to `./grammar/folang.ebnf`, which was not included in the upload. Where the source is silent or internally inconsistent, entries are marked **OPEN**; do not silently choose a language meaning.

**Statuses:** **RESOLVED** = language reference provides the selection/rejection rule; **CONTEXTUAL** = resolved by known context or semantic analysis rather than syntax alone; **OPEN** = implementation/specification clarification needed. Reference positions are original Markdown line numbers, not lines in this report.

## Decision procedure

1. **Scan first:** recognize comments, strings/characters, UTF-8 and identifiers, built-in punctuation, the complete symbolic operator run, and the known metadata-name namespace. Classify `'name` labels separately from `'c'` character literals. Emit lexical diagnostics immediately for malformed tokens.
2. **Determine source context:** metadata preamble; file-backed declaration kind; member body; executable statement; type-expression position; annotation field; generic marker/binder scope; or pattern/callback position. The same punctuation can have distinct roles in different contexts.
3. **Parse with explicit delimiters and the precedence table:** no automatic semicolon insertion; `}` ends a direct body, while a braced expression used as a statement still requires `;`. Handle custom operators using the registered table, never guess precedence.
4. **Build unresolved references and classify declaration heads:** use permitted syntax, filename-derived `_`, immediately associated metadata, and the owner kind. Do not make up an overload selection during parsing.
5. **Resolve names and type context:** apply lexical visibility, context boundaries, qualification, imports, access, generic markers and the actual owner namespace. Qualified lookup does not fall back to another scope.
6. **Resolve semantic choices:** canonical signature, receiver category, parameter types, allowed nominal widening, generic substitution, visible overload set, and explicit OOP member selection. Do not use expected return/destination type for overload selection or unconstrained generic result inference.
7. **Reject unresolved ambiguity:** use the specific named diagnostic; never silently choose by source order, parent index, return type, runtime value (for static dispatch), or implementation accident.
8. **Finally validate backend feature compatibility** before producing the HIR, using the backend's declared feature set.

## Ambiguity and conflict register

| ID | Ambiguous surface / conflict | Required action | Diagnostic on failure | Status | Source lines |
|---|---|---|---|---|---|
| A01 | `name` versus `_` and reserved words | ASCII-only identifier rules; `_` is a contextual token, not an ordinary identifier; `co`, `this`, `fΦλ` hard-reserved. | `InvalidIdentifier` | RESOLVED | 70–98, 612–626 |
| A02 | `'outer` versus `'c'` | Label begins apostrophe with identifier and lacks closing apostrophe; character literal has closing apostrophe. `'outer:` is label declaration. | `InvalidLiteral`, `UnexpectedToken` | RESOLVED | 94–98, 1991–1999 |
| A03 | Newline versus `;` versus `}` | Newline is token separator only. Simple statement needs `;`; direct body ends with `}` and no trailing `;`; braced expression statement still requires `;`. | `ExpectedToken`, `InvalidSyntax` | RESOLVED | 108–138 |
| A04 | `1.`/`.10` or signed numeric token | Require digit either side of radix point; unary sign is separate operator in expressions; pattern may take signed numeric literal. | `InvalidLiteral` | RESOLVED | 100–106 |
| A05 | Symbolic operator runs versus punctuation and comments | Recognize comments before operator scanning; match built-in/registered full operator token; unknown complete run cannot be split arbitrarily to change meaning. | `UnknownOperator` | RESOLVED | 108–112, 630–710, 208 |
| A06 | Prefix/postfix/infix `!`, `+`, `-`, `**` | Use operator position, fixity, reference precedence; `**` binds tighter than prefix unary and is right-associative; postfix `!` at 700. | `UnexpectedToken`, `InvalidSyntax` | RESOLVED | 688–710 |
| A07 | Custom operator versus built-in operator | Read registered operator table from operator component; fixity/precedence/associativity determine parse; illegal or unknown declaration rejected. | `UnknownOperator`, `InvalidOperatorDeclaration` | RESOLVED | 686–710, 895–899, 1039–1065 |
| A08 | `=` in metadata versus `:` in object/map construction | Metadata fields and nested metadata records **always** use `=`; object/map construction fields use `:`. Do not interchange. | `InvalidSyntax` | RESOLVED | 4756–4795 |
| A09 | Built-in `@co.*` name versus user metadata | Complete builtin name must exist in registry (enabled / reserved / unknown); only non-`co.*` user annotation/decorator names resolve by symbols. | `UnsupportedFeature`, `InvalidSyntax`, `UnresolvedMetadataForm` | RESOLVED | 4743–4830 |
| A10 | Unknown field of recognized built-in metadata | Preserve syntactically valid, currently unhandled fields; reject malformed syntax, but do not reject only because frontend lacks field handler. | `InvalidMetadataField` only if a **defined** rule prohibits it | RESOLVED | 4795–4830, 3069–3077 |
| A11 | Directive/pragma versus nested annotation | File-level directives only in top-level metadata region; pragmas only application entry surface; annotation/decorator placements follow their own registered targets. | `InvalidMetadataPlacement`, `InvalidSourcePlacement` | RESOLVED | 4831–4890, 252–258 |
| A12 | `_ co.struct = {...}` versus discarded `_` | Filename-derived `_` only in permitted file-backed declaration head. Within expressions/patterns `_` obeys discard/wildcard/placeholder context. | `InvalidDeclarationForm`, `InvalidSyntax` | CONTEXTUAL | 74–96, 1427–1452 |
| A13 | Ordinary field `x T;` versus generic marker `T` | In an annotated generic declaration, identifiers in `types=[...]` are markers. Other type-position names are looked up normally, not guessed as markers. | `InvalidGenericDeclaration`, `UnresolvedSymbol` | RESOLVED | 2966–3010 |
| A14 | Generic alias `Item co.type = co.generic(T)` versus general type application | `co.generic(T)` only complete RHS of class-owned alias in directly annotated generic class, with `T` from that class's marker set. | `InvalidGenericDeclaration` | RESOLVED | 3421–3475 |
| A15 | `Option(T)` constructor versus generic struct/class | Parameterized `co.type` head + `co.variants` defines a parameterized variant family without `@co.dap.generic`; generic structs/classes/functions instead use their annotation. | `InvalidGenericDeclaration`, `InvalidDeclarationForm` | RESOLVED | 1262–1276, 3747–3795 |
| A16 | `co.variants` versus `co.data` versus `co.tag` | Parameterized closed family versus concrete closed ADT versus runtime tagged value; do not infer equivalence based on similar payloads. | `TypeMismatch`, `InvalidDeclarationForm` | RESOLVED | 579–607, 1296–1318 |
| A17 | `co.forall` versus generic declaration `@co.dap.generic` | `co.forall` binds within named type declaration complete RHS; generic annotation binds declaration-owned markers; named callable implementation inherits callable contract. | `InvalidGenericDeclaration`, `TypeMismatch` | RESOLVED | 3677–3749 |
| A18 | `co.exists` anonymous binder versus marker / ordinary type | Binder scoped only to existential body; per-construction witness must consistently satisfy all members; separate packages have independent hidden witnesses. | `TypeMismatch`, `GenericResolutionFailure` | RESOLVED | 3477–3675 |
| A19 | `(` type grouping versus function-type `(A)->(B)` versus callable declaration/call | Determine by syntactic site and lookahead to `->`, then resolve named callable signature. Inline derived callable types forbidden in ordinary parameter positions when named alias required. | `InvalidSyntax`, `TypeMismatch` | CONTEXTUAL | 1334–1350, 3217–3239, 2314–2335 |
| A20 | Type constructor `(T)` versus value-indexed `Vector(3)` | Parse type arguments in type context and resolve argument category against target declaration; dependent indices require permitted compile-time index forms. | `InvalidDependentIndex`, `DependentTypeMismatch`, `TypeMismatch` | CONTEXTUAL | 1179–1199, 5217–5409 |
| A21 | `x := ...`, `x ?= ...`, `x ::= ...` versus assignment | These are statement-level definition operators, never infix expression operators. `?=` conditionally declares/sets; `::=` dynamic variable semantics; `=` ordinary assignment. | `DuplicateDeclaration`, `InvalidAssignment` | RESOLVED | 658–710, 2056–2083 |
| A22 | `Type{...}` object construction versus `{...}` block | Use type/constructor context and `Type{...}` syntax for construction; standalone `{}` creates lexical scope; braced expression statement still requires `;`. | `InvalidConstruction`, `InvalidSyntax` | CONTEXTUAL | 114–138, 1970–1999, 1454–1471 |
| A23 | `Shape.Point` versus `Shape.Point()` | Zero-payload enum state is value; never call it. Payload state is compiler-provided named-parameter state function requiring `name=value` arguments. | `InvalidSyntax`, `TypeMismatch` | RESOLVED | 2005–2052 |
| A24 | `:` in matching `n: n > 10 => ...` versus ordinary value binder | `case` consumes pattern grammar; `:` introduces pattern guard/binding where allowed; metadata records still use `=`. | `InvalidSyntax`, `TypeMismatch` | CONTEXTUAL | 2859–2887 |
| A25 | Lambda `|x| => ...` versus bitwise `|` or union | Lambda only as direct argument to eligible collection-call methods; otherwise `|` is the infix operator/type union as dictated by context. | `InvalidSyntax`, `InvalidMetadataTarget` | RESOLVED | 2775–2790, 703–708 |
| A26 | `.then` as member of qualified name versus condition chain | Parenthesize qualified-name heads `co.const.true`, `myPkg.flag`, and non-postfix expressions before `.then`; ordinary `x`, `arr[0]`, `f()` need not be wrapped. | `InvalidSyntax` / ordinary unresolved member | RESOLVED | 2794–2855 |
| A27 | `.` member call versus `::` lifecycle | `Type.new()` and `obj.init()` are ordinary member calls; `Type::new()` and `obj::init()` use dedicated accessible customized lifecycle lookup only. | `InvalidLifecycleDeclaration`, `UnresolvedSymbol` | RESOLVED | 4922–5105 |
| A28 | `@@new`/`@@init` versus normal named functions | Only generic classes with same associated `@co.dap.generic(..., lifecycle=true)` may source-customize lifecycle; `@@` not a general function head. | `InvalidLifecycleDeclaration` | RESOLVED | 4922–5105 |
| A29 | Implicit struct embedding versus named composition | `E;` promotes accessible fields/eligible instance-associated members; `e E;` names field. Conflicting promotions fail; never select silently by order. | `DuplicateDeclaration`, `InheritedMemberConflict` | RESOLVED | 1474–1549 |
| A30 | Multiple inherited class/trait/mixin members | Apply owner, visibility and explicit selection/override/implementation rules; unresolved inherited conflicts must be diagnosed, not arbitrarily selected. | `InheritedMemberConflict`, `InvalidImplementation`, `InvalidOverride` | RESOLVED | 246–250, 1553–1675, 3463–3473 |
| A31 | Unqualified symbol visible in several scopes/imports | Search current table, declaration-order parent, lexical parent, context boundary, then permitted import domains; qualification never arbitrary fallback. More than one surviving symbol is ambiguous. | `UnresolvedSymbol`, `AmbiguousSymbol`, `InaccessibleSymbol` | RESOLVED | 951–976, 5459–5569 |
| A32 | Overloaded function selected by same name | Resolve callable identity + candidates, receiver and **argument** types, nominal widening and specificity. Reject no-applicable or incomparable most-specific candidates. Return type cannot break tie. | `DuplicateCallableSignature`, `NoApplicableOverload`, `AmbiguousOverload`, `OverloadNotAllowed` | RESOLVED | 218–238, 4907–4911, 3146–3167 |
| A33 | Generic overload candidate versus `mapping=` rows | First select unique overload from parameter information, THEN apply mapping to resolve remaining result generic. Mapping rows never choose between overloads; result context is not considered. | `InvalidGenericMapping`, `GenericResolutionFailure`, `AmbiguousOverload` | RESOLVED | 3079–3213 |
| A34 | `@co.dap.enablepartialparams` partial call versus ordinary overload | Annotation is registered under built-in ANNOTATION in v4; do not permit partial call merely because `?` appears. Eligibility and interaction with overload declarations remain a semantic check. | `OverloadNotAllowed` / `InvalidMetadataTarget` if relevant | CONTEXTUAL | 2262–2311, 4751 |
| A35 | Curried function vs partial placeholders vs bound callable | Curried signature groups, placeholder call chain, and `.bind(...).invoke()` are distinct; partial call executes at full binding, bound callable requires `invoke()`. | `TypeMismatch`, `InvalidSyntax` | RESOLVED, some details OPEN | 2175–2189, 2262–2311 |
| A36 | Static versus dynamic multimethod dispatch | Static is default and uses statically known types. Application-level `@co.ddap.dynamicdispatch` uses runtime type tuple with same applicability/specificity/ambiguity criteria. | `AmbiguousOverload`, `InvalidMetadataPlacement` | RESOLVED | 4892–4907 |
| A37 | Effect versus ordinary returned `co.error` | Effect channel and ordinary result channel are separate; `@co.dap.onEffect` attaches to exactly one call, including inner call if nested; don't attach to outer implicitly. | `InvalidEffectPolicy`, `InvalidEffectResolution` | RESOLVED | 3932–3977, 4136–4207 |
| A38 | Multiple matching effect records | Normalize keys by canonical type; duplicate keys invalid; most-specific matching type wins. Ordered handler execution precedes resolution; unmatched ordinary-call effect propagates. | `InvalidEffectPolicy`, `InvalidEffectResolution` | RESOLVED | 4176–4207, 4268–4384 |
| A39 | Execution model call-specific effect policy | Execution-model entry requires nonempty handlers, forbids explicit `resolution`; implicit `return_with_error`. Ordinary call requires exactly one explicit resolution per record. | `InvalidEffectPolicy`, `InvalidExecutionModel` | RESOLVED | 4183–4255 |
| A40 | Type/member operations on `co.hokrlt` | Only holder's own small interface available until checked recovery; no implicit conversion just because the desired method name matches. | `TypeMismatch`, `ConstraintViolation` | RESOLVED | 984–1001 |
| A41 | Static reflection vs runtime reflection | Static reflection is read-only information; runtime facilities require appropriate capability. Do not treat inspection as mutation, monkeypatching, or dynamically generated declarations. | `CapabilityViolation`, `UnsupportedBackendFeature` | RESOLVED at broad level | 333–345, 4622–4676 |
| A42 | File surface and member ownership | `co.unit` merges into package; companion-unit belongs to struct; nested named definition creates Context; anonymous/labeled block creates SymbolTable only. | `InvalidSourcePlacement`, `InvalidDeclarationForm` | RESOLVED | 2891–2902, 5459–5569 |
| A43 | Generic class alias vs associated type | Generic class permits concrete class-owned `co.type` aliases, not abstract `co.associatedType`; module/signature contract owns associated types. | `InvalidGenericDeclaration`, `InvalidAssociatedTypeBinding` | RESOLVED | 3421–3475, 1278–1294 |
| A44 | Repeated declaration differing only by result type | Function overload identity excludes results; duplicate callable signature is invalid even if return arity/type differs. | `DuplicateCallableSignature` | RESOLVED | 218–220, 2988–3010, 3146–3167 |
| A45 | Imported aliases versus qualified symbol paths | `as=` introduces explicit qualifier; without it full package path used, no invented short name. Explicit qualifier never falls back to unrelated packages. | `InvalidImport`, `UnresolvedSymbol` | RESOLVED | 903–976 |

## Open questions or specification tensions — do not invent a rule

| ID | Evidence and problem | Safe compiler behavior until normative clarification | Source lines |
|---|---|---|---|
| O01 | Appendix references an external grammar not supplied; many expressions and patterns are illustrative and not an exhaustive production inventory. | Mark derived grammar as partial; preserve already documented accepted forms; don't claim LL(1)/LR(1) completeness. | 34–51, 5604–5611 |
| O02 | `co.hokrlt` / other type facilities have APIs defined by standard package, but full checked-conversion spelling is explicitly deferred to conversion/stdlib contract. | Do not invent `.as(...)` as normative syntax. Resolve using actual predefined API signatures. | 984–1001 |
| O03 (RESOLVED in v4) | `@co.dap.enablepartialparams` is now in the built-in `ANNOTATION` inventory (line 4751) and documented for partial calls. | Recognize it as built-in metadata; validate permitted target and partial-call eligibility. Any finer overload interaction not explicitly specified remains a semantic clarification, not a missing-name error. | 2305–2311, 4751 |
| O04 | Function overload section says result arity participates in function **contract**, whereas generic selection rules exclude return result type from **overload identity/selection**. | Keep the concepts distinct: validate result arity/contract after selection, never select an overload by return type. Request explicit statement of any additional arity-specific restriction. | 4907–4911, 3010, 3146–3167 |
| O05 | `@co.dap.generic` examples use `at=callsite`, but documented attribute table says `at=usesite|callsite`; no ambiguity here, though validation must not normalize silently. | Apply defined values; preserve extra fields under built-in metadata handling rules. | 2908–2959, 3069–3077 |
| O06 | Reference says parameterized `co.variants` family; its lower-level grammar for payload variants and function-patterns is not fully tabulated. | Use semantic family distinction as normative; accept exactly documented forms and established parser syntax pending external grammar. | 579–607, 1262–1276 |
| O07 | `type-expression` versus `expression` inside general metadata argument isn't universally decidable by syntax; reference specifically gives `@co.dap.generic aliases[].type` as a type-expression exception. | Use field-aware parse only for known builtin fields; preserve unknown fields without secretly interpreting them as type-level binders. | 3012–3067, 4756–4830 |
| O08 | Lambda syntax and anonymous-function syntax overlap with operators/parenthesized groups; restrict lambdas to collection callbacks; non-callback anonymous function statements require contextual consumption. | Implement contextual parser and semantic restriction; do not create global inline polymorphic function binder syntax. | 2146–2173, 2775–2790, 3295 |
| O09 | `co.untyped` is shown as builtin type and as category used in macros/matcher, while feature-set partitioning is externally discussed; the reference does not itself establish complete backend-feature-to-node mapping. | Backend feature mapping must be implemented separately; grammar must not infer supported backend capabilities from the existence of a type in the reference. | 461–487, 1019–1031, 357–390 |
| O10 | Some examples are explicitly illustrative, incomplete (`...`) or potentially inconsistent, including use of a type as a function argument without a full declaration. | Never promote examples into additional grammar productions. Normative prose and active restrictions prevail. | 34–51 |
| O11 | Exact semantics and grammar of `co.condition` and chain `.match().case()` are mostly API-style calls rather than fully enumerated grammar productions. | Parse as ordinary postfix calls/member chains, then validate against predefined signatures and matcher protocols. | 1033–1037, 2794–2887 |
| O12 | `co.dependentType` body can contain derived arrays and named indices with context-specific constraints; a generic EBNF cannot prove compile-time normalization. | Parse structural expressions; resolve and verify value-index forms in semantic phase. | 1179–1226, 5217–5409 |

## Implementation hint index

The companion `folang.ebnf` carries per-production comments of the form `[PHASE:Axx]` or `[OPEN:Oxx]`. Each rule names the compiler phase, required action, stable diagnostic(s), and source line range. `Axx` links to the numbered ambiguity rows above. `Oxx` links to the unresolved/tension register above; `O03` is marked resolved in reference v4. EBNF comments are implementation guidance, not new normative syntax.

## Diagnostic selection guidance

- **Lexical**: `InvalidIdentifier`, `InvalidLiteral`, `UnknownOperator`.
- **Parser**: `UnexpectedToken`, `ExpectedToken`, `InvalidSyntax`; recognized future token uses `UnsupportedFeature`.
- **Name binding**: `UnresolvedSymbol`, `AmbiguousSymbol`, `InaccessibleSymbol`.
- **Overload**: `OverloadNotAllowed`, `DuplicateCallableSignature`, `NoApplicableOverload`, `AmbiguousOverload`.
- **Generic**: `InvalidGenericDeclaration`, `InvalidGenericMapping`, `GenericResolutionFailure`.
- **Owner/member**: `InvalidDeclarationForm`, `InheritedMemberConflict`, `InvalidRelationship`, `InvalidLifecycleDeclaration`.
- **Effect**: `InvalidEffectPolicy`, `InvalidEffectHandler`, `InvalidEffectResolution`.
- **Backend compatibility**: `UnsupportedBackendFeature`.

Emit the most specific applicable diagnostic, with related candidate source spans for ambiguity. Avoid cascades from a single primary failure (reference lines 181–273).

## Example resolutions

```folang
// 1. Type-context marker classification:
@co.dap.generic(types=[{name=T}])
f(x T, y U)->(T) = { $=> x; }  // U must resolve as an ordinary type; not a marker.

// 2. Ambiguous output overload is NOT resolved from expected result:
calculate(x co.int)->(co.int) = { $=> x; }
calculate(x co.int)->(co.string) = { $=> "x"; } // DuplicateCallableSignature

// 3. Construction field separators differ from metadata field separators:
@co.dap.generic(types=[{name=T}])
_ co.struct = { value T; }        // metadata uses '='
// p := Point{x: 3};             // construction uses ':'

// 4. Member method and lifecycle lookup are different:
// Employee.new();               // regular member
// Employee::new();              // explicitly exposed lifecycle @@new

// 5. Explicit parent conflicts need resolution; no parent-order fallback.
```

**Note:** Examples are explanatory and may need legal file/owner wrappers to form complete stand-alone FoLang compilation units.
