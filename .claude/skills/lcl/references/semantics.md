# LCL Semantics

How values, conversions, truthiness, `None` and compile errors behave in the Go engine. Where this file and an
older document disagree, this file (verified against the engine) wins. Result notation is the same as in
`functions.md`: `# → value` is verified; the sample message is listed at the top of that file.

---

## 1. Shape of a formula

A formula is **one expression**: a tree of `UPPER_CASE` function calls whose leaves are literals.

Allowed:

- calls to known LCL functions with positional arguments;
- string literals (`"text"` or `'text'`), integers (`5`), decimals (`2.5`, `1e3`), `True`, `False`, `None`;
- a unary minus directly on a number (`-5`, `-2.5`);
- a trailing comma and `#` comments; line breaks and indentation inside the parentheses.

Rejected at compile time: operators (`+ - * / % == < > and or not in`), variables and names, keyword arguments
(`SUM(a=1)`), `*args`, lists, dicts, tuples, parentheses around a value, attribute access (`.x`), indexing (`[0]`),
lambdas, comprehensions, Python `x if c else y` (use `IF`), calling the result of a call, `-(5)`.
Function names are case-sensitive (`sum` is unknown).

```lcl
SUM(-5, -2.5)                          # → -7.5
SUM(1, 2, )                            # → 3.0
SUM(1, 1e3)                            # → 1001.0
```

---

## 2. Types

| Type | Literals / sources | Notes |
|---|---|---|
| Integer | `5`, `-3`, `HEX_TO_INT(...)` | Any size (big integers are exact, e.g. `FACTORIAL(25)`) |
| Float | `2.5`, `1e3` | IEEE 754 double. Can show noise: `SUM(MULTIPLY(99, 1.8), 32)` is `210.20000000000002` |
| String | `"abc"`, `'abc'` | Text. `"1"` is **not** the number 1 |
| Boolean | `True`, `False` | Counts as 1/0 in numeric contexts |
| None | `None` | The null value |

Data coming from the device or sensors can have any of these types (lists and objects exist in the context but no
function operates on them).

### Numeric coercion

- **Arithmetic returns floats**: `SUM(1, 2)` is `3.0`, `MULTIPLY(2, 3)` is `6.0`, `DIVIDE(10, 2)` is `5.0`.
  The exception: if no argument could be used, the result is the integer `0` (`SUM()`, `SUM("x")`, `MULTIPLY()`).
- **`ROUND`, `CEIL`, `FLOOR`, `TO_INT` return integers.** `ROUND(x)` is half-to-even; the Go-only `ROUND(x, digits)` returns a float.
- `ABS` keeps the type (`ABS(-5)` is `5`, `ABS(-5.2)` is `5.2`).
- **Numeric strings convert** wherever a function says it uses `float()` (SUM, SUBSTRACT, MULTIPLY, DIVIDE, TO_FLOAT,
  the math extensions, RANDOM): `SUM(1, "2")` is `3.0`. Accepted: surrounding spaces, `_` between digits, exponents.
- **Numeric strings do NOT convert** in comparisons (`GREATER_THAN("10", 5)` is `None`), `ROUND/CEIL/FLOOR`
  (`ROUND("2.5")` is `None`) and `SQRT`. Wrap with `TO_FLOAT` / `TO_INT` first.
- Unusable arguments of `SUM`, `SUBSTRACT`, `MULTIPLY` and `DIVIDE` are **skipped silently**: `SUM(1, "x")` is `1.0`.
  Prefer converting explicitly so a bad value does not vanish quietly.
- `MULTIPLY("x", 3)` is `0.0` but `MULTIPLY(3, "x")` is `3.0`: an unusable **first** argument leaves the product at 0.
- An overflowing float result stays a float (`SUM(1e308, 1e308)` is infinity); the rounding functions turn it into `None`.

```lcl
SUM(1, 2)                              # → 3.0
SUM(1, "2")                            # → 3.0
SUM(1, "x")                            # → 1.0
SUM("x")                               # → 0
MULTIPLY("x", 3)                       # → 0.0
MULTIPLY(3, "x")                       # → 3.0
ROUND(SUM(1e308, 1e308))               # → None
TO_INT("3.14")                         # → 3
ABS(-5)                                # → 5
```

### Rendering to text (`TO_STR`, `CONCAT`)

Python `str()` rules: `True`/`False` capitalized, floats keep `.0` and use scientific notation outside
`1e-4 <= |x| < 1e16`.

```lcl
CONCAT("v=", 3.0)                      # → "v=3.0"
CONCAT("ok=", True)                    # → "ok=True"
TO_STR(0.00001)                        # → "1e-05"
```

---

## 3. None: propagation and fallbacks

**Rule:** if any argument of a call is `None`, the call returns `None` and its body does not run. It cascades up the
tree: one `None` leaf makes every call above it `None`, until something absorbs it.

**Exceptions (positions that accept `None`):**

| Function | `None` allowed in | Effect |
|---|---|---|
| `GET_PARAM`, `GET_SENSOR`, `GET_CUSTOM_FIELD`, `GET_PREVIOUS_SENSOR` | the fallback | `None` fallback is returned as is |
| `IS_NONE` | its only argument | returns `True` |
| `IF` | `ifTrue` and `ifFalse` | the chosen branch may be `None` |
| `CONSTANT` | its argument | returns `None` |

(A `None` **condition** in `IF`, or a `None` key in `GET_*`, still returns `None`.)

**Where `None` comes from:** a missing key without fallback (the fallback is optional and defaults to `None`), a failed
conversion (`TO_FLOAT("abc")`), an invalid operation at runtime (`DIVIDE` by a runtime zero, `SQRT(-1)`, `LN(0)`),
a comparison between incompatible types (`COMPARE("1", 1)`), an invalid regex.

**Absorbing it:** give `GET_*` a fallback, or test with `IS_NONE`:

```lcl
SUM(GET_PARAM("123456.missing"), 1)    # → None
SUM(GET_PARAM("123456.missing", 0), 1) # → 1.0
SUM(IF(IS_NONE(GET_PARAM("123456.missing")), 0, GET_PARAM("123456.missing")), 1)   # → 1.0
IF(GET_SENSOR("missing"), "ON", "OFF") # → None
IF(GET_PARAM("123456.missing", 0), "ON", "OFF")   # → "OFF"
GREATER_THAN(GET_SENSOR("missing"), 5) # → None
GREATER_THAN(GET_SENSOR("missing", 0), 5)   # → False
```

**Choosing the fallback.** It should be the value that makes the rest of the formula harmless: `0` for sums, `False`
for flags, `""` for text. A literal works directly (`GET_PARAM("k", 0)`); `CONSTANT(0)` is optional. A fallback is
used only when the key is **absent**: a key that exists with a null value yields `None`, not the fallback. To
treat both the same, wrap with `IS_NONE`.

**Runtime errors never surface.** A problem with the data (bad type, failed cast, runtime zero divisor, invalid
regex, domain error) yields `None`, never an error message and never error text as a value. The formula is
evaluated; the platform treats the `None` result as "no value".

---

## 4. Truthiness

Used by `IF` (condition), `NOT`, and as the base of `TO_BOOL` and the logical operators. Python rules:

| Falsy | Truthy |
|---|---|
| `False`, `0`, `0.0`, `""` | `True`, any other number (including `-1`), any non-empty string (including `"0"` and `"false"`) |

`None` is neither: a `None` condition makes `IF`/`NOT` return `None` (None propagation).

```lcl
IF(1, "a", "b")                        # → "a"
IF(0.0, "a", "b")                      # → "b"
IF("", "a", "b")                       # → "b"
IF("0", "a", "b")                      # → "a"
NOT("0")                               # → False
NOT("")                                # → True
```

### Exact algorithms

- **`IF(c, a, b)`**: `c` is `None` gives `None`; truthy `c` gives `a`; otherwise `b`.
- **`NOT(v)`**: `None` gives `None`; otherwise the boolean opposite of the truthiness of `v`.
- **`AND_OPERATOR(x1, x2, ..., xn)`** (any `None` argument gives `None` first): start with `result = False`;
  the first argument replaces it as is (**any type**, no conversion); then for each later argument that is a
  **boolean**, `result = xi` if `result` is truthy, else `result` stays; later **non-boolean** arguments are
  ignored. Consequences: `AND_OPERATOR(0, True)` is `0`, `AND_OPERATOR(True, 0)` is `True`,
  `AND_OPERATOR("x")` is `"x"`. Always feed it booleans.
- **`OR_OPERATOR(x1, ..., xn)`** (any `None` gives `None`): `True` if at least one argument is the boolean `True`,
  else `False`. Non-boolean arguments never count: `OR_OPERATOR(1, 0)` is `False`.

```lcl
AND_OPERATOR(True, False)              # → False
AND_OPERATOR(0, True)                  # → 0
AND_OPERATOR(True, 0)                  # → True
AND_OPERATOR("x")                      # → "x"
AND_OPERATOR(5, True)                  # → True
AND_OPERATOR(False, True)              # → False
OR_OPERATOR(1, 0)                      # → False
OR_OPERATOR(False, True)               # → True
AND_OPERATOR(None, True)               # → None
```

### `TO_BOOL`

1. A string equal (any case) to `"true"` or `"1"` is `True`; `"false"` or `"0"` is `False`.
2. Anything else uses Python `bool()`: `0`, `0.0`, `""` are `False`; other numbers and strings are `True`.
3. `None` gives `None`.

```lcl
TO_BOOL("false")                       # → False
TO_BOOL("0")                           # → False
TO_BOOL("yes")                         # → True
TO_BOOL("")                            # → False
TO_BOOL(0.0)                           # → False
TO_BOOL(None)                          # → None
```

---

## 5. Comparisons

- `COMPARE` / `DIFFERENT`: number vs number (booleans as 0/1, ints and floats equal when numerically equal), or string vs
  string (case-sensitive). A string against a number, or `None` with anything, gives `None`.
- `GREATER_THAN`, `GREATER_THAN_OR_EQUALS_TO`, `LESS_THAN`, `LESS_THAN_OR_EQUALS_TO`, `INSIDE_RANGE`: **numbers only** (booleans
  count). Strings are not ordered; text from a device must go through `TO_FLOAT` first.
- `OUTSIDE_RANGE(v, lo, hi)`: `True` when `lo > v` (hi is not examined), else `True` when `v > hi`; `v` and `lo` must
  both be numbers or both strings.
- A NaN operand makes every ordering test false.

```lcl
COMPARE(1, 1.0)                        # → True
COMPARE(True, 1)                       # → True
COMPARE("a", "a")                      # → True
COMPARE("1", 1)                        # → None
COMPARE(None, None)                    # → None
GREATER_THAN("b", "a")                 # → None
GREATER_THAN(TO_FLOAT("10"), 5)        # → True
OUTSIDE_RANGE(0, 1, 10)                # → True
```

For a trigger this means: a `None` from a comparison does not fire it. Make the comparison robust with a numeric
fallback or `TO_FLOAT`.

---

## 6. Strings and escapes

- Both quote styles work: `"x"` and `'x'`; a raw prefix `r"..."` keeps every backslash.
- Standard escapes work (`\n`, `\t`, `\\`, `\"`, `\'`, `\uXXXX`, `\xNN`).
- **Unknown escapes keep the backslash**, exactly like Python: `"\d"` is the two characters `\` and `d`, so regex
  patterns like `"\d{4}"` work without doubling. Likewise `"\."`, `"\w"`, `"\s"`.
- Careful with `\1` to `\7`: they are **octal escapes** (control characters), not regex backreferences. Write
  `"(ab)\\1"`.
- `SUBSTRING` indexes characters (not bytes), `"é"` is one character. `HEX_TO_STR` and `STR_TO_HEX` handle ASCII only.

```lcl
CONCAT("\d")                           # → "\d"
CONCAT(r"\d")                          # → "\d"
CONCAT('single')                       # → "single"
REGEX("ab1234", "\d{4}")               # → True
REGEX("abab", "(ab)\1")                # → False
REGEX("abab", "(ab)\\1")               # → True
```

---

## 7. Compile-time errors

`Compile` rejects a formula before it ever runs; the platform reports the message with line and column. This is the
complete list:

| Cause | Example | Message |
|---|---|---|
| Unknown function | `FOO(1)`, `sum(1)` | `unknown function "FOO"` |
| Function without parentheses | `GET_PARAM` | `function GET_PARAM must be called with parentheses` |
| Wrong argument count | `NOW(1)`, `IF(1, 2)`, `GET_SENSOR()` | `NOW expects 0 arguments, got 1` / `IF expects 3 arguments, got 2` / `GET_SENSOR expects 1 to 2 arguments, got 0` |
| Operators | `1 + 2` | `operators are not supported` |
| Variables | `x` | `unknown name "x" (variables are not supported)` |
| Keyword arguments, unpacking | `SUM(a=1)`, `SUM(*x)` | `keyword arguments are not supported`, `argument unpacking is not supported` |
| Other syntax | `SUM([1,2])`, `(1)`, `-(5)`, `SUM(1)(2)` | `list literals are not supported`, ... |
| Literal zero divisor in `DIVIDE`/`MOD` | `DIVIDE(1, 0)`, `MOD(5, CONSTANT(0))` | `division by zero is indeterminate` |
| Literal zero root index | `SQRT(9, 0)` | `root index must not be zero` |
| Non-integer literal `ROUND` digits | `ROUND(3.14, 1.5)` | `ROUND digits must be an integer` |
| Literal `FACTORIAL` argument out of 0..100 or fractional | `FACTORIAL(101)`, `FACTORIAL(2.5)` | `FACTORIAL argument must be an integer between 0 and 100` |
| Syntax error | `SUM(1,` | parser message |

Argument counts (min to max): `GET_PARAM`, `GET_SENSOR`, `GET_CUSTOM_FIELD`, `GET_PREVIOUS_SENSOR`: 1 to 2;
`UNIX_TO_STR`: 2 to 3; `SUBSTRING`: 2 to 3; `SQRT`: 1 to 2; `ROUND`: 1 to 2; `EXP`: 1 to 2; `SUM`, `SUBSTRACT`, `MULTIPLY`, `DIVIDE`,
`CONCAT`, `AND_OPERATOR`, `OR_OPERATOR`: any number; `IF`, `INSIDE_RANGE`, `OUTSIDE_RANGE`: 3; `COMPARE`, `DIFFERENT`,
the four orderings, `CONTAINS`, `STARTS_WITH`, `ENDS_WITH`, `REGEX`, `LOG`, `MOD`, `RANDOM`, `RANDOM_INT`: 2; the
no-argument functions (`NOW`, `PI`, `E`, `PRIMARY_DEVICE`, `VERSION`, `GET_TIME_DIFFERENCE`,
`GET_DISTANCE_TRAVELED`): 0; everything else: 1.

Compile errors only cover what is **literally visible**. The same bad value arriving from data is a runtime `None`:

```lcl
DIVIDE(1, 0)                           # → COMPILE ERROR: division by zero is indeterminate
DIVIDE(1, 0.0)                         # → COMPILE ERROR: division by zero is indeterminate
DIVIDE(1, CONSTANT(0))                 # → COMPILE ERROR: division by zero is indeterminate
DIVIDE(1, GET_SENSOR("zero", 0))       # → None
MOD(5, 0)                              # → COMPILE ERROR: division by zero is indeterminate
SQRT(9, 0)                             # → COMPILE ERROR: root index must not be zero
ROUND(3.14, 1.5)                       # → COMPILE ERROR: ROUND digits must be an integer
FACTORIAL(101)                         # → COMPILE ERROR: FACTORIAL argument must be an integer between 0 and 100
FACTORIAL(2.5)                         # → COMPILE ERROR: FACTORIAL argument must be an integer between 0 and 100
FOO(1)                                 # → COMPILE ERROR: unknown function "FOO"
1 + 2                                  # → COMPILE ERROR: operators are not supported
x                                      # → COMPILE ERROR: unknown name "x" (variables are not supported)
NOW(1)                                 # → COMPILE ERROR: NOW expects 0 arguments, got 1
IF(1, 2)                               # → COMPILE ERROR: IF expects 3 arguments, got 2
GET_SENSOR()                           # → COMPILE ERROR: GET_SENSOR expects 1 to 2 arguments, got 0
SUM(a=1)                               # → COMPILE ERROR: keyword arguments are not supported
SUM([1,2])                             # → COMPILE ERROR: list literals are not supported
GET_PARAM                              # → COMPILE ERROR: function GET_PARAM must be called with parentheses
```

Limits: expressions nested deeper than 200 levels are rejected, and each evaluation has a step budget, so
absurdly large formulas fail instead of hanging.

---

## 8. Differences from the legacy Python engine

Production Layrz historically ran LCL on the Python `layrz-sdk` engine. The Go engine matches it function by
function (result types, truthiness, numeric strings, quirks) except for the following deliberate fixes. A formula
that relies on any item behaves differently on the two engines:

1. `CONTAINS`, `STARTS_WITH`, `ENDS_WITH` take `(value, search)`; the legacy engine had them reversed. A host can opt into the legacy order with `lcl.WithPythonCompat()` (Python-compatibility mode): programs compiled with it take `(search, value)`, so formulas written for the legacy engine run unchanged. The mode changes only these three functions and is per compiled program. Write formulas for the default order unless the user says their platform runs in compatibility mode.
2. `REGEX` finds a match anywhere (`^`/`$` anchor if written); the legacy one only matched at the start.
3. `DIVIDE` by a runtime zero is `None`; the legacy engine ignored that division and returned the running value.
4. `TO_BOOL("false")` and `TO_BOOL("0")` are `False`; `TO_BOOL("true")` and `TO_BOOL("1")` are `True`.
5. `INT_TO_HEX(-255)` is `"-ff"`; the legacy one gave `"xff"`.
6. Invalid input gives `None`; the legacy engine returned error strings as values (`"Invalid argument 0 - must be real number, not str"`).
7. An exception inside one call (`TO_INT("abc")`, `SQRT(-1)`) makes that call `None`; the legacy engine turned the
   whole formula into an error string.
8. Unknown functions and wrong argument counts fail when the formula is compiled/saved; legacy failed at runtime.
9. The fallback of `GET_PARAM`, `GET_SENSOR`, `GET_CUSTOM_FIELD`, `GET_PREVIOUS_SENSOR` is optional (default `None`);
   the legacy `GET_CUSTOM_FIELD` defaulted to `""`.
10. `TO_INT("3.14")` is `3` (integer part); the legacy engine raised.
11. A literal zero divisor is a compile error (`division by zero is indeterminate`).
12. `NOW()` is a float of seconds; `VERSION()` reports the `lcl` module version; `RANDOM`/`RANDOM_INT` use Go's
    generator.
13. Go-only functions (`SIN`, `COS`, `TAN`, `TO_RAD`, `TO_DEG`, `LN`, `LOG`, `EXP`, `MOD`, `ABS`, `PI`, `E`,
    `FACTORIAL`, two-argument `SQRT`, two-argument `ROUND`) do not exist on the legacy engine: a formula using them cannot compile there.

Older documentation also says that literal fallbacks need `CONSTANT(...)` and that `GET_*` fallbacks are required.
Neither is true on the Go engine (`GET_PARAM("k", 0)` and `GET_PARAM("k")` are both valid), although the
`CONSTANT(...)` form is still accepted everywhere.
