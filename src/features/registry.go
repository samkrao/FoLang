// Package features owns FoLang's single authoritative feature-set registry.
// It is independent of AST and symboltable packages: compiler adapters report
// the actual concrete symbol type names, AST NodeKind names, and semantic events.
package features

import (
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

type FeatureID string
type SetID string

type EvidenceKind string

const (
	Symbol    EvidenceKind = "symbol"
	Node      EvidenceKind = "node"
	Operation EvidenceKind = "operation"
	Semantic  EvidenceKind = "semantic"
)

// Feature is defined exactly once. Names are intended for people; match keys
// are compiler-internal events. The CLI reads the same records as validation.
type Feature struct {
	ID         FeatureID `json:"id"`
	Label      string    `json:"label"`
	Symbols    []string  `json:"symbols,omitempty"`
	Nodes      []string  `json:"nodes,omitempty"`
	Operations []string  `json:"operations,omitempty"`
	Semantics  []string  `json:"semantics,omitempty"`
}
type FeatureSet struct {
	ID       SetID       `json:"id"`
	Includes []SetID     `json:"includes,omitempty"`
	Features []FeatureID `json:"features"`
}

type Key struct {
	Kind EvidenceKind
	Name string
}
type Registry struct {
	sets       map[SetID]FeatureSet
	features   map[FeatureID]Feature
	byEvidence map[Key]FeatureID
}

func f(id, label string, symbols, nodes, operations, semantics []string) Feature {
	return Feature{ID: FeatureID(id), Label: label, Symbols: symbols, Nodes: nodes, Operations: operations, Semantics: semantics}
}
func sy(x ...string) []string { return x }

// Default is the single FoLang 1.0 feature registry.
// Matching keys for AST and semantic events are defined by the frontend adapter.
// Strings used as symbol keys match concrete types in symbols(3).go.
func Default() (*Registry, error) {
	defs := []Feature{
		// feature set 1: minimum complete general-purpose FoLang
		f("structs", "Structs", sy("StructSymbol"), nil, nil, nil),
		f("unions", "Unions", sy("UnionSymbol"), nil, nil, nil),
		f("enums", "Enums", sy("EnumSymbol"), nil, nil, nil),
		f("companion-units", "Companion units", nil, nil, nil, sy("companion-unit")),
		f("units", "Units", sy("UnitSymbol"), nil, nil, nil),
		f("functions", "Functions", sy("FunctionSymbol"), nil, nil, nil),
		f("multiple-returns", "Multiple return values", nil, nil, nil, sy("multiple-returns")),
		f("conditional-types", "Conditional types", nil, nil, nil, sy("conditional-type")),
		f("pattern-matching", "Pattern matching", nil, sy("MatchExpr"), nil, nil),
		f("custom-matchers", "Custom matchers", sy("MatcherSymbol"), nil, nil, nil),
		f("named-blocks", "Named blocks", nil, nil, nil, sy("named-block")),
		f("anonymous-blocks", "Anonymous blocks", nil, nil, nil, sy("anonymous-block")),
		f("labeled-blocks", "Labeled blocks", sy("LabelSymbol"), nil, nil, nil),
		f("lambda-expressions", "Lambda expressions", sy("LambdaExpression"), sy("LambdaExpr"), nil, nil),
		f("basic-types", "Basic types", sy("BDTtype"), nil, nil, nil),
		f("type-aliases", "Type aliases", sy("AliasType"), nil, nil, nil),
		f("newtypes", "Newtypes", sy("NewType"), nil, nil, nil),
		f("adts", "Algebraic data types", sy("ADTtype"), nil, nil, nil),
		f("variable-declarations", "Variable declarations including dynamic, auto type inference, create or assign", sy("Variable including dynamic, auto type inference, create or assign"), nil, nil, nil),
		f("operators", "Built-in operators", nil, sy("BinaryExpr", "UnaryExpr"), nil, nil),
		f("loops", "Loops", nil, sy("LoopStatement"), nil, nil),
		f("ternary", "Ternary expressions", nil, sy("SelectionExpr"), nil, nil),
		f("conditions", "Conditions", nil, nil, nil, sy("conditional-control-flow")),
		f("constants", "Constants", nil, nil, nil, sy("constant-declaration")),
		f("final-variables", "Final variables", nil, nil, nil, sy("final-variable")),
		f("effect-registration", "Effect registration", nil, nil, sy("co.effect.register"), nil),
		f("effect-handling", "Effect handling", nil, nil, sy("co.effect.handle"), nil),
		f("deferred-functions", "Deferred functions", sy("DeferredFunctionSymbol"), nil, nil, nil),
		f("serialization", "Serialization and deserialization (literals, values, snapshots)", nil, nil, sy("co.serialization"), nil),
		f("static-reflection", "Read-only static reflection", nil, nil, sy("co.reflection.static"), nil),
		f("derived-types", "Derived types", sy("ArrayType", "PointerType", "ReferenceType", "AddressType", "WordType", "RangeType", "ThunkType", "SliceType"), nil, nil, nil),
		f("specialized-types", "Specialized types", nil, nil, nil, sy("specialized-type")),
		f("components", "Components", sy("ComponentSymbol"), nil, nil, nil),
		f("libraries", "Libraries", nil, nil, nil, sy("library-declaration")),

		// feature set 2: advanced callable/functional forms
		f("operator-overloading", "Operator overloading", sy("OperatorFunctionSymbol"), nil, nil, sy("operator-overload")),
		f("function-overloading", "Function overloading", nil, nil, nil, sy("function-overloading")),
		f("currying", "Currying", sy("CurryingFunctionSymbol"), nil, nil, nil),
		f("closures", "Closures", nil, nil, nil, sy("closure")),
		f("named-parameter-functions", "Named-parameter functions", sy("NamedParameterFunctionSymbol"), nil, nil, nil),
		f("optional-parameter-functions", "Optional-parameter functions", sy("OptionalParameterFunctionSymbol"), nil, nil, nil),
		f("variadic-functions", "Variadic functions", sy("VariadicFunctionSymbol"), nil, nil, nil),
		f("default-parameter-functions", "Default-parameter functions", sy("DefaultParameterFunctionSymbol"), nil, nil, nil),
		f("expression-bodied-functions", "Expression-bodied functions", sy("ExpressionBodiedFunction"), nil, nil, nil),
		f("extension-methods", "Extension methods", sy("ExtensionMethodSymbol"), nil, nil, nil),
		f("function-types", "Function types", sy("FunctionType"), sy("FunctionType"), nil, nil),
		f("function-delegates", "Function delegates", sy("DelegateType"), nil, nil, nil),
		f("bound-callables", "Bound callables", sy("BoundCallable", "BindCallableSymbol"), nil, sy("co.boundcallable.bind", "co.boundcallable.invoke"), nil),
		f("callables", "Callable values", sy("Callable", "CallableSymbol", "FunctionObject"), nil, nil, nil),
		f("partial-callable-functions", "Partial callable functions", sy("PartialCallableFunctionSymbol"), nil, nil, nil),
		f("anonymous-functions", "Anonymous functions", nil, nil, nil, sy("anonymous-function")),
		f("named-callable-implementations", "Named callable implementations", nil, nil, nil, sy("named-callable-implementation")),
		f("function-patterns", "Function patterns", nil, nil, nil, sy("function-pattern")),
		f("inline-functions", "Inline functions", sy("InlineFunctionSymbol"), nil, nil, nil),
		f("comprehensions", "Comprehensions", nil, nil, nil, sy("comprehension")),
		f("local-types-functions", "Local types/functions", sy("LocalFunctionSymbol"), nil, nil, sy("local-type")),
		f("nested-types-functions", "Nested types/functions", sy("NestedFunctionSymbol"), nil, nil, sy("nested-type")),
		f("inner-functions", "Inner functions", sy("InnerFunctionSymbol"), nil, nil, nil),
		f("lazy-callables", "Lazy callables", sy("LazyCallable"), nil, nil, nil),

		// set 3
		f("modules", "Modules", sy("ModuleSymbol"), nil, nil, nil),
		f("associated-types", "Associated types", sy("AssociatedType"), nil, nil, nil),
		f("signatures", "Signatures", sy("SignatureSymbol"), nil, nil, nil),
		// set 4
		f("classes", "Classes", sy("ClassSymbol"), nil, nil, nil),
		f("traits", "Traits", sy("TraitSymbol"), nil, nil, nil),
		f("mixins", "Mixins", sy("MixinSymbol"), nil, nil, nil),
		f("interfaces", "Interfaces", sy("InterfaceSymbol"), nil, nil, nil),
		f("extension-classes", "Extension classes", sy("ExtensionSymbol"), nil, nil, sy("extension-class")),
		f("function-chaining", "Function chaining", nil, nil, nil, sy("function-chaining")),
		f("associated-objects", "Associated objects", nil, nil, nil, sy("associated-object")),
		f("indexers", "Indexers", sy("IndexerSymbol"), nil, nil, nil),
		f("anonymous-classes", "Anonymous classes", nil, nil, nil, sy("anonymous-class")),
		f("uninitialized-types", "OOP lifecycle uninitialized types", sy("UninitType"), nil, nil, nil),
		// set 5
		f("generics", "Generics", nil, nil, nil, sy("generic-declaration")),
		f("specialization", "Specialization", sy("GenericSpecializationType"), nil, nil, sy("generic-specialization")),
		// set 6
		f("higher-rank", "Higher-rank polymorphism", nil, nil, nil, sy("higher-rank")),
		f("typeclasses-instances", "Typeclasses and instances", sy("TypeClassSymbol", "InstanceSymbol"), nil, nil, nil),
		f("dependent-types", "Dependent types", sy("DependentType"), nil, nil, nil),
		f("predicate-types", "Predicate types", sy("PredicateType"), sy("PredicateTypeExpr"), nil, nil),
		f("opaque-types", "Opaque types", sy("OpaqueType"), nil, nil, nil),
		f("parameterized-types", "Parameterized types", sy("ParameterizedType"), nil, nil, nil),
		f("refinement-types", "Refinement types", sy("RefinementType"), sy("RefinementTypeExpr"), nil, nil),
		f("existential-types", "Existential types", sy("existentialType"), nil, nil, nil),
		f("polymorphic-types", "Polymorphic types", sy("PolymorphicType"), nil, nil, nil),
		f("path-dependent-types", "Path-dependent types", sy("PathDependentType"), nil, nil, nil),
		f("subtypes", "Subtypes", sy("SubType"), nil, nil, nil),
		f("supertypes", "Supertypes", sy("SuperType"), nil, nil, nil),
		f("tagged-types", "Tagged types", sy("TagType"), nil, nil, nil),
		f("value-types", "Value types", nil, nil, nil, sy("value-type")),
		f("data-types", "Data types", sy("DataType"), nil, nil, nil),
		f("shapes", "Shapes", sy("ShapeType"), nil, nil, nil),
		f("generic-type-markers", "Generic-type markers: co.generic(T)", sy("GenericMarkerType"), nil, sy("co.generic"), nil),
		f("co.hokrlt", "Universal shape-preserving holder: co.hokrlt", sy("Hokrltype"), nil, sy("co.hokrlt"), nil),
		// set 7
		f("concurrency-execution-model", "Concurrency and execution models", sy("ExecutionModelSymbol"), nil, nil, sy("concurrency")),
		// set 8
		f("native-functions", "Native functions", sy("NativeFunctionSymbol"), nil, nil, nil),
		// set 9
		f("dynamicvmrt", "Dynamic VM runtime", nil, nil, sy("co.dynamicvmrt"), nil),
		f("runtime-reflection", "Runtime reflection and introspection", nil, nil, sy("co.reflection.runtime"), nil),
		f("runtime-type-creation", "Runtime type creation", nil, nil, sy("co.runtime.type.create"), nil),
		f("monkeypatching", "Monkeypatching and UDT manipulation", nil, nil, sy("co.runtime.udt.mutate"), nil),
		f("dynamic-multimethod-dispatch", "Dynamic multimethod dispatch", nil, nil, nil, sy("dynamic-multimethod-dispatch")),
		// set 10
		f("new-operators", "New operators, operator types and components", sy("OperatorSymbol"), nil, nil, sy("new-operator-component")),
		// set 11
		f("macros", "Macros", sy("MacroSymbol"), nil, nil, nil),
		f("templates", "Templates", sy("TemplateSymbol"), nil, nil, nil),
		f("kind-type", "Kind type: co.kind", sy("KindType"), nil, sy("co.kind"), nil),
		f("symbol-type", "Symbol type: co.symbol", sy("SymbolSymbol"), nil, sy("co.symbol"), nil),
		f("untyped", "Untyped", nil, nil, nil, sy("untyped")),
		// set 12
		f("annotations", "Annotations", nil, nil, nil, sy("user-annotation")),
		f("decorators", "Decorators", sy("DecoratorSymbol"), nil, nil, sy("decorator-application")),
	}
	sets := []FeatureSet{
		{ID: "featureset-1", Features: ids("structs unions enums companion-units units functions multiple-returns conditional-types pattern-matching custom-matchers named-blocks anonymous-blocks labeled-blocks lambda-expressions basic-types type-aliases newtypes adts variable-declarations operators loops ternary conditions constants final-variables effect-registration effect-handling deferred-functions serialization static-reflection derived-types specialized-types components libraries")},
		{ID: "featureset-2", Includes: []SetID{"featureset-1"}, Features: ids("operator-overloading function-overloading currying closures named-parameter-functions optional-parameter-functions variadic-functions default-parameter-functions expression-bodied-functions extension-methods function-types function-delegates bound-callables callables partial-callable-functions anonymous-functions named-callable-implementations function-patterns inline-functions comprehensions local-types-functions nested-types-functions inner-functions lazy-callables")},
		{ID: "featureset-3", Includes: []SetID{"featureset-2"}, Features: ids("modules associated-types signatures")},
		{ID: "featureset-4", Includes: []SetID{"featureset-3"}, Features: ids("classes traits mixins interfaces extension-classes function-chaining associated-objects indexers anonymous-classes uninitialized-types")},
		{ID: "featureset-5", Includes: []SetID{"featureset-2", "featureset-4"}, Features: ids("generics specialization")},
		{ID: "featureset-6", Includes: []SetID{"featureset-5"}, Features: ids("higher-rank typeclasses-instances dependent-types predicate-types opaque-types parameterized-types refinement-types existential-types polymorphic-types path-dependent-types subtypes supertypes tagged-types value-types data-types shapes generic-type-markers co.hokrlt")},
		{ID: "featureset-7", Includes: []SetID{"featureset-2"}, Features: ids("concurrency-execution-model")},
		{ID: "featureset-8", Includes: []SetID{"featureset-2"}, Features: ids("native-functions")},
		{ID: "featureset-9", Includes: []SetID{"featureset-2"}, Features: ids("dynamicvmrt runtime-reflection runtime-type-creation monkeypatching dynamic-multimethod-dispatch")},
		{ID: "featureset-10", Includes: []SetID{"featureset-2"}, Features: ids("new-operators")},
		{ID: "featureset-11", Includes: []SetID{"featureset-2"}, Features: ids("macros templates kind-type symbol-type untyped")},
		{ID: "featureset-12", Includes: []SetID{"featureset-2"}, Features: ids("annotations decorators")},
	}
	return New(defs, sets)
}
func ids(s string) []FeatureID {
	parts := strings.Fields(s)
	out := make([]FeatureID, len(parts))
	for i, p := range parts {
		out[i] = FeatureID(p)
	}
	return out
}

func New(defs []Feature, sets []FeatureSet) (*Registry, error) {
	r := &Registry{sets: map[SetID]FeatureSet{}, features: map[FeatureID]Feature{}, byEvidence: map[Key]FeatureID{}}
	for _, d := range defs {
		if d.ID == "" || d.Label == "" {
			return nil, fmt.Errorf("empty feature ID/label")
		}
		if _, ok := r.features[d.ID]; ok {
			return nil, fmt.Errorf("duplicate feature %s", d.ID)
		}
		r.features[d.ID] = d
		for _, k := range keys(d) {
			if k.Name == "" {
				return nil, fmt.Errorf("empty evidence key in %s", d.ID)
			}
			if old, ok := r.byEvidence[k]; ok && old != d.ID {
				return nil, fmt.Errorf("evidence %s:%s belongs to both %s and %s", k.Kind, k.Name, old, d.ID)
			}
			r.byEvidence[k] = d.ID
		}
	}
	for _, s := range sets {
		if s.ID == "" {
			return nil, errors.New("empty feature set ID")
		}
		if _, ok := r.sets[s.ID]; ok {
			return nil, fmt.Errorf("duplicate set %s", s.ID)
		}
		for _, id := range s.Features {
			if _, ok := r.features[id]; !ok {
				return nil, fmt.Errorf("%s references undefined feature %s", s.ID, id)
			}
		}
		r.sets[s.ID] = s
	}
	for id := range r.sets {
		if _, err := r.Expand(id); err != nil {
			return nil, err
		}
	}
	// Ensure every feature is reachable from at least one declared feature set.
	reachable := map[FeatureID]bool{}
	for id := range r.sets {
		ff, _ := r.Expand(id)
		for _, x := range ff {
			reachable[x.ID] = true
		}
	}
	for id := range r.features {
		if !reachable[id] {
			return nil, fmt.Errorf("unused feature definition %s", id)
		}
	}
	return r, nil
}
func keys(d Feature) []Key {
	var out []Key
	for _, p := range []struct {
		k  EvidenceKind
		vs []string
	}{{Symbol, d.Symbols}, {Node, d.Nodes}, {Operation, d.Operations}, {Semantic, d.Semantics}} {
		for _, v := range p.vs {
			out = append(out, Key{p.k, v})
		}
	}
	return out
}
func (r *Registry) Expand(id SetID) ([]Feature, error) {
	visited := map[SetID]bool{}
	active := map[SetID]bool{}
	included := map[FeatureID]bool{}
	var walk func(SetID) error
	walk = func(cur SetID) error {
		s, ok := r.sets[cur]
		if !ok {
			return fmt.Errorf("unknown feature set %s", cur)
		}
		if active[cur] {
			return fmt.Errorf("cyclic feature-set inclusion at %s", cur)
		}
		if visited[cur] {
			return nil
		}
		active[cur] = true
		for _, dep := range s.Includes {
			if err := walk(dep); err != nil {
				return err
			}
		}
		for _, feature := range s.Features {
			included[feature] = true
		}
		active[cur] = false
		visited[cur] = true
		return nil
	}
	if err := walk(id); err != nil {
		return nil, err
	}
	out := make([]Feature, 0, len(included))
	for feature := range included {
		out = append(out, r.features[feature])
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
func (r *Registry) GetSet(id SetID) (FeatureSet, bool) { s, ok := r.sets[id]; return s, ok }
func (r *Registry) ListSets() []SetID {
	out := make([]SetID, 0, len(r.sets))
	for id := range r.sets {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
func (r *Registry) FeatureFor(e Evidence) (Feature, bool) {
	id, ok := r.byEvidence[Key{e.Kind, e.Name}]
	if !ok {
		return Feature{}, false
	}
	return r.features[id], true
}

// Evidence is emitted by the parser/semantic analyzer for constructs actually
// present in this compiled program. Stdlib descriptors alone are not evidence.
type Evidence struct {
	Kind EvidenceKind `json:"kind"`
	Name string       `json:"name"`
	At   string       `json:"at,omitempty"`
}

// SymbolEvidence translates a concrete Go symbol pointer/value to the exact
// struct name used by the registry (without importing symboltable here).
func SymbolEvidence(symbol any, at string) (Evidence, error) {
	if symbol == nil {
		return Evidence{}, errors.New("nil symbol")
	}
	t := reflect.TypeOf(symbol)
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct || t.Name() == "" {
		return Evidence{}, fmt.Errorf("expected named symbol struct, got %s", t)
	}
	return Evidence{Kind: Symbol, Name: t.Name(), At: at}, nil
}

// NodeEvidence receives the node's NodeKind string (e.g. "MatchExpr").
func NodeEvidence(nodeKind, at string) Evidence { return Evidence{Kind: Node, Name: nodeKind, At: at} }
func OperationEvidence(id, at string) Evidence  { return Evidence{Kind: Operation, Name: id, At: at} }
func SemanticEvidence(id, at string) Evidence   { return Evidence{Kind: Semantic, Name: id, At: at} }

type Violation struct {
	Evidence Evidence  `json:"evidence"`
	Feature  FeatureID `json:"feature,omitempty"`
	Reason   string    `json:"reason"`
}
type Report struct {
	Set        SetID       `json:"feature_set"`
	Required   []FeatureID `json:"required"`
	Violations []Violation `json:"violations,omitempty"`
}

func (r *Registry) Validate(set SetID, evidence []Evidence) (Report, error) {
	expanded, err := r.Expand(set)
	if err != nil {
		return Report{}, err
	}
	allowed := map[FeatureID]bool{}
	for _, f := range expanded {
		allowed[f.ID] = true
	}
	required := map[FeatureID]bool{}
	report := Report{Set: set}
	for _, e := range evidence {
		f, known := r.FeatureFor(e)
		if !known {
			// Fail closed: compiler adapters must register every feature-bearing
			// node/symbol/operation they emit, including always-core features.
			report.Violations = append(report.Violations, Violation{Evidence: e, Reason: "unregistered evidence (missing feature mapping)"})
			continue
		}
		required[f.ID] = true
		if !allowed[f.ID] {
			report.Violations = append(report.Violations, Violation{Evidence: e, Feature: f.ID, Reason: "not supported by selected backend feature set"})
		}
	}
	for id := range required {
		report.Required = append(report.Required, id)
	}
	sort.Slice(report.Required, func(i, j int) bool { return report.Required[i] < report.Required[j] })
	return report, nil
}
func (r Report) OK() bool { return len(r.Violations) == 0 }
