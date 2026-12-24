# Reference coverage audit

Source: `language-ref(4).md`, 5611 lines. This is a section inventory, not a claim that every semantic sentence maps to EBNF.

Legend: `SYNTAX+VALIDATE` = productions plus semantic checks; `LEX/OPEN` = lexical restrictions with unresolved details; `NON-GRAMMAR` = runtime/backend/project rules not directly expressible as EBNF.

| Source line | Section | Coverage class | EBNF/implementation mapping |
|---:|---|---|---|
| 12 | Normative Status | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 26 | Audience and Scope | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 34 | Grammar, Semantics, and Examples | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 54 | Language Evolution and Compatibility | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 66 | Lexical Profile and Statement Termination | LEX/OPEN | lexer productions; OPEN-LEX issues; operator table |
| 70 | Source Encoding and Identifiers | LEX/OPEN | lexer productions; OPEN-LEX issues; operator table |
| 100 | Numeric Literals | LEX/OPEN | lexer productions; OPEN-LEX issues; operator table |
| 108 | Comments, Whitespace, and Line Breaks | LEX/OPEN | lexer productions; OPEN-LEX issues; operator table |
| 114 | Statement and Expression Termination | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 142 | Design Overview | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 154 | Compiler and Backend  | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 156 | 1. Frontend | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 160 | Frontend Components | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 170 | Implementation | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 181 | Named Diagnostic Registry | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 283 | License | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 289 | 2. Backend | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 296 | Backend Components | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 301 | Implementation | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 307 | Runtime-operation handlers | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 321 | Default / Reference Backend | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 333 | Production Execution Model and Dynamic Runtime | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 349 | License  | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 357 | Frontend Output Contract | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 360 | Installed Backend Interchange Contract | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 395 | Licensing Summary | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 407 | 3. Capability Security Model | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 413 | Capability Domains and Install-Time Gates | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 425 | Variable Syntax | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 450 | Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 461 | Built-in Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 489 | Built-in Collection and Protocol Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 510 | User-Defined Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 519 | Derived Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 548 | Built-in Kinds | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 579 | Type Specializations and Type Constructors | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 612 | FoLang Reserved Words and Context Sigils | LEX/OPEN | lexer productions; OPEN-LEX issues; operator table |
| 630 | FoLang Operators and Language Tokens | LEX/OPEN | lexer productions; OPEN-LEX issues; operator table |
| 632 | Arithmetic Operators | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 638 | Logical Operators | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 644 | Bitwise Operators | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 650 | Comparison and Type-Relation Operators | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 656 | Assignment and Declaration Operators | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 662 | Range, Function, Dispatch, and Structural Tokens | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 680 | Pre-declared Operator Glyphs | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 688 | Built-In Operator Parse Table | LEX/OPEN | lexer productions; OPEN-LEX issues; operator table |
| 715 | Standard Operator Examples | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 751 | Large-Scale Applications, Libraries, and Components | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 764 | Application Packages | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 791 | Libraries | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 813 | Packaged Exports | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 819 | Components | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 837 | Native Libraries and Components | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 895 | Operator Components | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 903 | Importing Packages, Components, and Libraries | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 913 | Importing a Package | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 927 | Importing a Library | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 941 | Importing a Component | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 951 | Symbol Lookup in FoLang | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 980 | Types in Detail | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 984 | HOKRLT Type | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1003 | Value Type | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1009 | Literal Type | LEX/OPEN | lexer productions; OPEN-LEX issues; operator table |
| 1013 | Uninitialized Type | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1019 | Untyped Type | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1025 | co.MatchBindings | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1033 | Condition Type | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1039 | Operator Type | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1068 | Error and AbstractError | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1076 | Type Specializations in Detail | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1078 | Type Alias | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1100 | Opaque Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1120 | New Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1134 | Type Unions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1144 | Supertypes | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1152 | Subtypes | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1166 | Refinement Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1179 | Dependent Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1227 | Compile time type evaluation | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1230 | Predicate Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1245 | Polymorphic Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1262 | Parameterized Variant Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1278 | Associated Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1296 | Data Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1310 | Tag Values | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1320 | Kind Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1330 | Generic-Dependent Class Type Aliases | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1334 | Function Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1352 | Delegate Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1371 | Derived Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1410 | Specialized Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1427 | User-Defined Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1433 | CStructs | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1454 | Structs | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1474 | Struct Embedding | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1524 | Embedding Rules | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1553 | Interfaces | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1563 | Classes | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1580 | Classes with Operators | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1622 | Mixins | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1653 | Traits | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1677 | Extensions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1706 | Signatures | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1723 | Modules | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1742 | Type Classes | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1746 | Functors | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1764 | Applicatives | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1783 | Monads | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1801 | Monoids | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1813 | Transformers | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1831 | Instances | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1857 | Using an Instance | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1870 | Activating Instance Methods | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1884 | Custom Matcher | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1902 | Object Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1904 | Annotations | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1920 | Associated Objects | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1956 | Unions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1970 | Blocks | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1972 | Named Blocks | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1982 | Anonymous Blocks | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 1991 | Label blocks | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2005 | Enums | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2018 | Enum States and State Functions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2056 | Variable Declaration and Initialization | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2085 | Lazy calls | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2095 | BoundCallables | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2110 | Symbols | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2116 | Function-Shaped Declarations | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2118 | Functions and Methods | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2127 | Multiple Return | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2133 | Inner function | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2146 | Anonymous Inner Functions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2175 | Curried Functions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2190 | Named Parameter Functions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2204 | Optional Parameter Functions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2219 | Default Parameter Functions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2236 | Variadic Functions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2245 | Closures | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2262 | Partial Parameter Calling  | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2314 | Named Callable-Type Implementation | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2339 | Function Patterns | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2351 | Expression-Bodied Functions with Polymorphic Callable Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2358 | Local and Nested Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2360 | Local Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2385 | Nested Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2447 | Inline Functions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2456 | Deferred Functions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2472 | Function Scopes | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2476 | Explicit Calling Context | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 2499 | Function Chaining | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2519 | Decorators | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2533 | Macros | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2590 | Extension Methods | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2605 | Activating Extension Methods | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2624 | Templates | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2642 | Indexers | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2661 | Execution Model | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 2695 | Execution-Model Summary | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2707 | Native Methods | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2720 | Associated Functions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2749 | Comprehensions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2755 | Permitted Comprehension Sources | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2775 | Lambda Expressions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2794 | Conditions, Loops, and Ternary Operations | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2796 | Conditions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2818 | Loop | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2833 | Ternary | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2859 | Pattern Matching | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2891 | Units | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2895 | Companion Units | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2899 | Normal Units | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2904 | Generics and Specializations | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2906 | Generics | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 2966 | Generic Marker Classification | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3012 | Generic-Context Derived Aliases | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 3069 | Frontend Handling of Generic Metadata | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3079 | Generic Mapping, Result Resolution, and Class-Inheritance Augmentation | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3101 | When mapping= Is Not Required | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3169 | Generic Mapping Augmentation Through Class Inheritance | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3215 | Generic Functions — Parameters and Return Values | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3217 | Rank-1: Outer function is generic; parameter uses the same type variable | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3244 | Rank-2: The function parameter is itself polymorphic (higher-rank) | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3260 | Returning Generic Functions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3299 | Rank-3: A Parameter is Itself a Rank-2 Function | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3336 | Passing a Polymorphic Type Object to a Generic Function | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3369 | Generic Binding to a Polymorphic Callable Type | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3402 | Generic Function Rank Support Matrix | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3421 | Generic Class Inheritance and Type Members | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3448 | Generic marker conversion: co.generic(T) | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3463 | Lookup, access, and inheritance | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3471 | Frontend obligations | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3477 | Existential Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3483 | Declaration | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3509 | Construction and Type Inference | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3559 | Generic Functions and Specializations | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3594 | Consuming Existential Values | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3623 | Witness Identity and Type Safety | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3649 | Relationship to Generic Functions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3661 | Normative Rules | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3677 | Polymorphic Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3734 | Quick Reference | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3852 | Specialization | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3932 | Effects and Handling Effects | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 3959 | Effect Channel and Error Result Channel | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 3979 | Recoverable Error Contract, Mixin, and Effect Emission | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4040 | @co.dap.effects: Definer Contract | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4088 | co.EffectHandler | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4136 | @co.dap.onEffect: Caller Policy | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4210 | Execution-Model Call-Site Policy | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4268 | Resolution Records | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4324 | Ordered Handler Execution | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4348 | Handler Failure and co.GenericError | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 4384 | Resolution Semantics | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 4418 | Retry | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 4463 | Caller-Owned Database Handling | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4503 | Static Effect Information and Default Propagation | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4528 | @co.dap.defer | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4559 | Defer Registration and Ordering | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 4600 | Effect-Handling Summary | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4622 | Reflections | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 4637 | Dynamic VM Runtime | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 4677 | Native Code | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 4689 | Native Functions | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4701 | FFI and ABI | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 4706 | Runtime-Operation Declarations | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 4708 | Backend-neutral runtime-operation marker | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 4743 | Annotations, Decorators, Pragmas, and Directives | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4756 | Built-in Metadata Parsing | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4831 | Directive Placement | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4869 | Pragma Placement | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4892 | Misc | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4894 | Method/Function Dispatch | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4898 | Enabling Dynamic Multiple Dispatch | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4902 | Applicability and Widening | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 4907 | Function overload | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4913 | Interface/Parent-Class-Specific Method Implementation and Override | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 4922 | Lifecycle Members: @@new, @@init, and :: Invocation | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 5105 | Anonymous Classes/Types | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 5217 | Dependent Type Index Rules | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 5232 | An index is a literal or a name | LEX/OPEN | lexer productions; OPEN-LEX issues; operator table |
| 5264 | What a named index may resolve to | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 5327 | An index is non-negative | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 5350 | When two dependent types are equal | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 5372 | What FoLang deliberately does not do | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 5396 | Dependent types are checked, never inferred | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 5409 | Conceptual Prototype Delegation for Non-Class Object Kinds | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 5419 | Built-in Packages | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 5459 | Contexts, Symbol Tables, and Symbols | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 5468 | Context | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 5490 | Symbol Tables | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 5522 | Symbols | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
| 5575 | Parsing flow | NON-GRAMMAR | semantic/backend/context validation comments and companion guide |
| 5604 | Appendix A - Derived FoLang EBNF | SYNTAX+VALIDATE | declaration / type / callable / expression / metadata productions |
