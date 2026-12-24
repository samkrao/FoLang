# Validation

Run the accompanying `validate_grammar.py` in this package:

```bash
python3 validate_grammar.py folang.iso.ebnf
```

This checks ISO-style lexical constructs for balanced comments, literals, special sequences and grouping, unique production definitions, and undefined production references. It is a **structural check**, not an ISO 14977 compliance certification, exhaustive parser correctness proof, ambiguity-free LR(1) proof, or semantic conformance test.

The normative reference has known missing literal details listed in `OPEN-ISSUES.md`.
