# LCL Function Catalog

Every function the engine registers (63), grouped by category. Written against the Go engine
(`github.com/layrz-software/lcl`). Functions marked **Go-only** do not exist on the legacy Python
(`layrz-sdk`) engine, see the warning in `SKILL.md`.

Conventions used below:

- `# → value` after a formula is its verified result. `None` is the LCL null, `True`/`False` are booleans.
  Integers print without a dot (`5`), floats with one (`5.0`).
- Results involving data use this **sample message** (the same one the engine's lab uses):

  | Source | Contents |
  |---|---|
  | Parameters (`GET_PARAM`) | `123456.temperature` = 21.5, `123456.speed` = 60, `123456.payload` = `"48656c6c6f"`, `123456.plate` = `"ABC123"`, `123456.ignition` = 1 |
  | Sensors (`GET_SENSOR`) | `engine.temp` = 99, `status` = 1, `odometer` = 1500.0, `flow_rate` = 2.5, `total_liters` = 4200, `humidity` = 55 |
  | Previous sensors | `odometer` = 1400.0 |
  | Custom fields | `Tank ID` = `"T-9"` |
  | Primary device | `"123456"`; time difference 30 s; distance traveled 12.5 m; `NOW()` = 1700000000 |

- **None rule (all functions):** if any argument is `None`, the call returns `None` without running. Only these
  positions accept `None`: the fallback of the four `GET_*` lookups, the argument of `IS_NONE`, the two branches of
  `IF`, and the argument of `CONSTANT`.
- **Invalid input never raises and never produces error text:** a type mismatch, failed cast or invalid regex gives `None`.
- **Compile errors** exist only for problems visible in the formula text: an unknown function, a wrong argument count,
  operators or variables, and the literal checks listed in `semantics.md`.
- "Numeric" below means an integer, a float or a boolean (`True` = 1). Where a function says **numeric strings**, text
  such as `"2.5"` is also accepted (Python `float()` rules: surrounding spaces, `_` between digits, exponents).

---

## Data extraction

### `GET_PARAM(key, fallback?)`
Reads a raw parameter of the current message. Keys use `{device_ident}.{parameter}`.

- `key` — String. A non-string key gives `None`.
- `fallback` — any value, optional, default `None`. Returned when the key is absent.
- Returns: the stored value (any type), or the fallback.
- A key that exists with a null value returns `None` (the fallback is only for absent keys).

```lcl
GET_PARAM("123456.temperature")        # → 21.5
GET_PARAM("123456.missing", 5)         # → 5
GET_PARAM("123456.missing")            # → None
GET_PARAM("123456.speed", 0)           # → 60
GET_PARAM(CONCAT(PRIMARY_DEVICE(), ".speed"), 0)   # → 60
GET_PARAM(1, 5)                        # → None
```

### `GET_SENSOR(sensor, fallback?)`
Reads the current value of another sensor of the same asset.

- `sensor` — String. A non-string name returns the fallback.
- `fallback` — any value, optional, default `None`.
- Multi-level sensors need a higher iteration cycle than the sensor they read (see `SKILL.md`).

```lcl
GET_SENSOR("engine.temp", 0)           # → 99
GET_SENSOR("engine.temp")              # → 99
GET_SENSOR("missing", 0)               # → 0
GET_SENSOR("missing")                  # → None
```

### `GET_CUSTOM_FIELD(field, fallback?)`
Reads a custom field of the asset. Names are **case-sensitive**.

- `field` — String. `fallback` — any value, optional, default `None` (the legacy engine defaulted to `""`).

```lcl
GET_CUSTOM_FIELD("Tank ID", "unknown")   # → "T-9"
GET_CUSTOM_FIELD("tank id", "unknown")   # → "unknown"
GET_CUSTOM_FIELD("Tank ID")              # → "T-9"
```

### `GET_PREVIOUS_SENSOR(sensor, fallback?)`
The previous (last saved) value of a sensor. Needs value history on that sensor; otherwise you get the fallback.

```lcl
GET_PREVIOUS_SENSOR("odometer", 0)     # → 1400.0
GET_PREVIOUS_SENSOR("missing", 0)      # → 0
SUBSTRACT(GET_SENSOR("odometer", 0), GET_PREVIOUS_SENSOR("odometer", 0))   # → 100.0
```

### `GET_DISTANCE_TRAVELED()`
Distance, in meters, the asset moved since the previous message. No arguments. Returns a float.

```lcl
GET_DISTANCE_TRAVELED()                # → 12.5
```

### `IS_PARAMETER_PRESENT(key)` / `IS_SENSOR_PRESENT(sensor)`
True when the key exists in the message parameters / the sensors, whatever its value (even a null). A
non-string key is never present. Returns a boolean.

```lcl
IS_PARAMETER_PRESENT("123456.speed")   # → True
IS_PARAMETER_PRESENT("123456.gps")     # → False
IS_SENSOR_PRESENT("humidity")          # → True
IS_SENSOR_PRESENT("missing")           # → False
```

### `IS_NONE(value)`
True when the value is `None`. It is the only function that tests for `None` without propagating it.

```lcl
IS_NONE(None)                          # → True
IS_NONE(0)                             # → False
IS_NONE("")                            # → False
IS_NONE(GET_SENSOR("missing"))         # → True
```

---

## Logical operations

All comparisons return `True`/`False`, or `None` when the operands cannot be compared.

### `COMPARE(a, b)` / `DIFFERENT(a, b)`
Equality / inequality. Two numbers (booleans count as 0/1, `1` equals `1.0` equals `True`) compare numerically,
two strings compare as text (case-sensitive). A string against a number gives `None`.

```lcl
COMPARE(1, 1.0)                        # → True
COMPARE("ON", "ON")                    # → True
COMPARE(True, 1)                       # → True
COMPARE("1", 1)                        # → None
DIFFERENT(1, 2)                        # → True
DIFFERENT("a", 1)                      # → None
COMPARE(GET_SENSOR("status", 0), 1)    # → True
```

### `GREATER_THAN(a, b)`, `GREATER_THAN_OR_EQUALS_TO(a, b)`, `LESS_THAN(a, b)`, `LESS_THAN_OR_EQUALS_TO(a, b)`
Ordering of **numbers only**. Strings are not ordered: `GREATER_THAN("b", "a")` is `None`. Convert text first
with `TO_FLOAT`.

```lcl
GREATER_THAN(5, 3)                     # → True
GREATER_THAN_OR_EQUALS_TO(5, 5)        # → True
LESS_THAN(2, 3)                        # → True
LESS_THAN_OR_EQUALS_TO(3, 3)           # → True
GREATER_THAN("10", 5)                  # → None
GREATER_THAN(TO_FLOAT("10"), 5)        # → True
GREATER_THAN("b", "a")                 # → None
GREATER_THAN(GET_SENSOR("missing", 0), 5)   # → False
GREATER_THAN(GET_SENSOR("missing"), 5)      # → None
```

### `INSIDE_RANGE(value, min, max)` / `OUTSIDE_RANGE(value, min, max)`
`INSIDE_RANGE` is `min <= value <= max` (both ends inclusive) over numbers; anything else is `None`.
`OUTSIDE_RANGE` is its negation (`value < min` or `value > max`). It is `True` as soon as `min > value`, without
looking at `max`; text values compare as text only when value and min are both strings.

```lcl
INSIDE_RANGE(5, 1, 10)                 # → True
INSIDE_RANGE(10, 1, 10)                # → True
INSIDE_RANGE("5", 1, 10)               # → None
OUTSIDE_RANGE(15, 1, 10)               # → True
OUTSIDE_RANGE(0, 1, 10)                # → True
OUTSIDE_RANGE(5, 1, 10)                # → False
INSIDE_RANGE(GET_SENSOR("humidity", 0), 30, 70)    # → True
```

### `AND_OPERATOR(a, b, ...)` / `OR_OPERATOR(a, b, ...)`
Variadic (zero or more arguments). Exact algorithms in `semantics.md`; the practical rule: **pass booleans**
(comparison results). Any `None` argument makes the whole call `None`.

- `AND_OPERATOR`: the first argument seeds the result as is (any type); each later *boolean* argument is combined
  with "and"; later non-boolean arguments are ignored. With no arguments it is `False`.
- `OR_OPERATOR`: `True` if any argument is the boolean `True`; non-booleans are ignored. With no arguments, `False`.

```lcl
AND_OPERATOR(True, True)               # → True
AND_OPERATOR(True, False)              # → False
AND_OPERATOR(GREATER_THAN(1, 0), GREATER_THAN(2, 1), GREATER_THAN(3, 2))   # → True
AND_OPERATOR()                         # → False
OR_OPERATOR(False, True)               # → True
OR_OPERATOR(False, False)              # → False
OR_OPERATOR(1, 0)                      # → False
AND_OPERATOR(0, True)                  # → 0
AND_OPERATOR(True, 0)                  # → True
AND_OPERATOR(GREATER_THAN(1, 0), GREATER_THAN("a", 1))   # → None
```

### `NOT(value)`
Negation with Python truthiness: `0`, `0.0`, `""` and `False` are falsy, everything else truthy. Always a boolean
(except `None` in gives `None`).

```lcl
NOT(True)                              # → False
NOT(1)                                 # → False
NOT(0.0)                               # → True
NOT("")                                # → True
NOT("0")                               # → False
NOT(None)                              # → None
```

### `IF(condition, ifTrue, ifFalse)`
Returns `ifTrue` when the condition is truthy, otherwise `ifFalse`. The condition uses Python truthiness
(`""`, `0`, `0.0`, `False` are false; the string `"0"` is true). A `None` condition returns `None`; the branches
may be `None`. Both branches are always written, but only the chosen one is returned.

```lcl
IF(GREATER_THAN(GET_SENSOR("engine.temp", 0), 95), "OVERHEAT", "NORMAL")   # → "OVERHEAT"
IF(1, "a", "b")                        # → "a"
IF("", "a", "b")                       # → "b"
IF("0", "a", "b")                      # → "a"
IF(None, "a", "b")                     # → None
IF(True, None, 5)                      # → None
IF(GREATER_THAN("x", 1), "a", "b")     # → None
IF(IS_NONE(GET_SENSOR("missing")), "none", "present")   # → "none"
```

---

## Arithmetic

Arithmetic functions return **floats**. Their arguments convert like Python `float()`: numbers, booleans and
numeric strings work; anything else is **skipped** (not an error). Only a `None` argument makes the call `None`.
If nothing could be folded in (`SUM()`, `SUM("x")`) the result is the integer `0`.

### `SUM(a, b, ...)`
Total of all convertible arguments.

```lcl
SUM(1, 2, 3)                           # → 6.0
SUM(1, 2.5)                            # → 3.5
SUM(1, "2")                            # → 3.0
SUM(True, True)                        # → 2.0
SUM(1, "x")                            # → 1.0
SUM("x")                               # → 0
SUM()                                  # → 0
SUM(1, None)                           # → None
SUM(GET_SENSOR("humidity", 0), GET_SENSOR("status", 0))   # → 56.0
```

### `SUBSTRACT(a, b, ...)`
Note the historical spelling (`SUBSTRACT`, not `SUBTRACT`). First convertible argument minus every later one.
Unconvertible arguments are skipped.

```lcl
SUBSTRACT(10, 3, 2)                    # → 5.0
SUBSTRACT(5)                           # → 5.0
SUBSTRACT("x", 5, 2)                   # → 3.0
```

### `MULTIPLY(a, b, ...)`
Product. Quirk (legacy parity): if the **first** argument is unconvertible, the running value stays 0 and the
result is `0.0`; an unconvertible later argument is skipped.

```lcl
MULTIPLY(2, 3, 4)                      # → 24.0
MULTIPLY(3, "x")                       # → 3.0
MULTIPLY("x", 3)                       # → 0.0
MULTIPLY()                             # → 0
MULTIPLY(GET_SENSOR("flow_rate", 0), GET_TIME_DIFFERENCE())   # → 75.0
```

### `DIVIDE(a, b, ...)`
First argument divided by each later one, left to right. Same skipping rules as `MULTIPLY`.

- Divisor that is **literally zero** in the formula (`0`, `0.0`, `-0`, `CONSTANT(0)`): **compile error**
  `division by zero is indeterminate`.
- Divisor that is zero **at runtime** (from data, or `SUM(0)`): the call returns `None`.

```lcl
DIVIDE(10, 4)                          # → 2.5
DIVIDE(10, 2, 5)                       # → 1.0
DIVIDE(10)                             # → 10.0
DIVIDE(0, 5)                           # → 0.0
DIVIDE(GET_SENSOR("total_liters", 0), 1000)   # → 4.2
DIVIDE(1, GET_SENSOR("zero", 0))       # → None
DIVIDE(1, SUM(0))                      # → None
DIVIDE(1, 0)                           # → COMPILE ERROR: division by zero is indeterminate
DIVIDE(1, CONSTANT(0))                 # → COMPILE ERROR: division by zero is indeterminate
```

### `CEIL(x)`, `FLOOR(x)`, `ROUND(value, digits?)` — the `digits` argument is **Go-only**
`CEIL`, `FLOOR` and one-argument `ROUND` return **integers**; `ROUND(x)` rounds half to even ("banker's rounding"):
`ROUND(2.5)` is 2, `ROUND(3.5)` is 4. Integers pass through. Numeric strings are **not** accepted here (use
`TO_FLOAT` first). A non-finite float gives `None`.

`ROUND(value, digits)` (Go-only) rounds to `digits` decimals, like Python's `round(float(value), digits)`: it
returns a **float**, correctly rounded half to even on the exact binary value (`2.675` is stored as
`2.67499999...`, so `ROUND(2.675, 2)` is `2.67`). A negative `digits` rounds to tens, hundreds, and so on.
`digits` must be an integer (or boolean); any other type gives `None`. A literal non-integer `digits`
(`ROUND(3.14, 1.5)`, `ROUND(3.14, CONSTANT(1.5))`) is a compile error. A huge `digits` returns the value unchanged
and a hugely negative one returns `0.0`. For a formula that must also run on the legacy engine, scale, round and
unscale: `DIVIDE(ROUND(MULTIPLY(x, 100)), 100)`.

```lcl
CEIL(2.1)                              # → 3
CEIL(-2.1)                             # → -2
FLOOR(2.9)                             # → 2
FLOOR(-2.1)                            # → -3
ROUND(2.5)                             # → 2
ROUND(3.5)                             # → 4
ROUND(-2.5)                            # → -2
ROUND(2.567)                           # → 3
ROUND(5)                               # → 5
ROUND(True)                            # → 1
ROUND("2.5")                           # → None
ROUND(TO_FLOAT("2.5"))                 # → 2
DIVIDE(ROUND(MULTIPLY(2.567, 100)), 100)    # → 2.57
ROUND(3.14159, 2)                      # → 3.14   (Go-only, float)
ROUND(2.675, 2)                        # → 2.67
ROUND(1234.5, -2)                      # → 1200.0
ROUND(-2.5, 0)                         # → -2.0
ROUND(5, 1)                            # → 5.0
ROUND(DIVIDE(2, 3), 2)                 # → 0.67
ROUND(GET_PARAM("123456.temperature", 0), 1)    # → 21.5
ROUND(2.5, "1")                        # → None
ROUND(3.14, 1.5)                       # → COMPILE ERROR: ROUND digits must be an integer
```

### `SQRT(x)` / `SQRT(x, index)` — the two-argument form is **Go-only**
Square root as a float; arguments must be numeric (numeric **strings are not accepted**). Negative `x` gives `None`.
With `index`, the index-th root: a negative `x` has a real root only for an odd whole index.
A **literal** zero index is a compile error (`root index must not be zero`); zero at runtime gives `None`.

```lcl
SQRT(9)                                # → 3.0
SQRT(2)                                # → 1.4142135623730951
SQRT(-1)                               # → None
SQRT("9")                              # → None
SQRT(27, 3)                            # → 3.0
SQRT(16, 4)                            # → 2.0
SQRT(8, 1.5)                           # → 4.0
SQRT(-8, 3)                            # → -2.0
SQRT(-4, 2)                            # → None
SQRT(9, 0)                             # → COMPILE ERROR: root index must not be zero
SQRT(9, GET_SENSOR("zero", 0))         # → None
SQRT(SUM(MULTIPLY(3, 3), MULTIPLY(4, 4)))   # → 5.0
```

---

## Math extensions (all **Go-only**)

These exist only in the Go engine. Arguments convert like `SUM` (numbers, booleans, numeric strings); an invalid
domain or a non-finite result (overflow, NaN) is `None`.

### `SIN(x)`, `COS(x)`, `TAN(x)`
Trigonometry in **radians**. Use `TO_RAD` for degrees. Floating-point noise is normal
(`SIN(TO_RAD(30))` is `0.49999999999999994`), so round or compare with a tolerance.

```lcl
SIN(0)                                 # → 0.0
SIN(DIVIDE(PI(), 2))                   # → 1.0
SIN(TO_RAD(30))                        # → 0.49999999999999994
COS(0)                                 # → 1.0
COS(PI())                              # → -1.0
COS(TO_RAD(60))                        # → 0.5000000000000001
TAN(0)                                 # → 0.0
TAN(TO_RAD(45))                        # → 1.0
```

### `TO_RAD(degrees)`, `TO_DEG(radians)`
Angle conversion.

```lcl
TO_RAD(180)                            # → 3.141592653589793
TO_RAD(90)                             # → 1.5707963267948966
TO_DEG(PI())                           # → 180.0
TO_DEG(1)                              # → 57.29577951308232
```

### `LN(x)`
Natural logarithm. `x <= 0` gives `None`.

```lcl
LN(E())                                # → 1.0
LN(1)                                  # → 0.0
LN(0)                                  # → None
```

### `LOG(x, base)`
Logarithm of `x` in `base`. `x > 0`, `base > 0` and `base != 1`, otherwise `None`. Exact powers snap to whole numbers.

```lcl
LOG(8, 2)                              # → 3.0
LOG(1000, 10)                          # → 3.0
LOG(9, 3)                              # → 2.0
LOG(10, 2.5)                           # → 2.51294159473206
LOG(8, 1)                              # → None
```

### `EXP(x)` / `EXP(base, exponent)`
One argument: e to the power `x`. Two arguments: `base ** exponent`. Overflow or non-real results (negative base
with a fractional exponent) give `None`.

```lcl
EXP(1)                                 # → 2.718281828459045
EXP(2, 10)                             # → 1024.0
EXP(9, 0.5)                            # → 3.0
EXP(-8, 0.5)                           # → None
EXP(1000)                              # → None
EXP(GET_SENSOR("humidity", 0), 2)      # → 3025.0
```

### `MOD(a, b)`
Remainder with Python `%` semantics: the result takes the sign of the **divisor**. Returns a float. A literal zero
divisor is a compile error (`division by zero is indeterminate`); zero at runtime gives `None`. Handy for angle
wrap-around and time of day.

```lcl
MOD(10, 3)                             # → 1.0
MOD(-7, 3)                             # → 2.0
MOD(7, -3)                             # → -2.0
MOD(5.5, 2)                            # → 1.5
MOD("10", 3)                           # → 1.0
MOD(-10, 360)                          # → 350.0
MOD(5, 0)                              # → COMPILE ERROR: division by zero is indeterminate
MOD(5, GET_SENSOR("zero", 0))          # → None
```

### `ABS(x)`
Absolute value. Integers stay integers, floats stay floats, numeric strings become floats. Other text gives `None`.

```lcl
ABS(-5)                                # → 5
ABS(-5.2)                              # → 5.2
ABS(3)                                 # → 3
ABS("-2.5")                            # → 2.5
ABS(True)                              # → 1
ABS("x")                               # → None
```

### `PI()`, `E()`
The constants as floats. No arguments.

```lcl
PI()                                   # → 3.141592653589793
E()                                    # → 2.718281828459045
```

### `FACTORIAL(n)`
Exact factorial of a whole number from 0 to 100, as an integer (arbitrary size). A decimal with no fraction (`5.0`)
and a numeric string (`"5"`) are accepted. A **literal** argument that is negative, above 100 or fractional is a
compile error (`FACTORIAL argument must be an integer between 0 and 100`); the same value at runtime gives `None`.

```lcl
FACTORIAL(0)                           # → 1
FACTORIAL(5)                           # → 120
FACTORIAL(5.0)                         # → 120
FACTORIAL("5")                         # → 120
FACTORIAL(20)                          # → 2432902008176640000
FACTORIAL(25)                          # → 15511210043330985984000000
FACTORIAL(101)                         # → COMPILE ERROR: FACTORIAL argument must be an integer between 0 and 100
FACTORIAL(2.5)                         # → COMPILE ERROR: FACTORIAL argument must be an integer between 0 and 100
```

---

## Type transformers

### `TO_BOOL(value)`
The strings `"true"` and `"1"` (any case) are `True`, `"false"` and `"0"` (any case) are `False`. Everything else follows
Python `bool()`: non-zero numbers and non-empty strings are `True` (so `"yes"` is `True`), `0`, `0.0` and `""`
are `False`.

```lcl
TO_BOOL(1)                             # → True
TO_BOOL(0)                             # → False
TO_BOOL("false")                       # → False
TO_BOOL("FALSE")                       # → False
TO_BOOL("0")                           # → False
TO_BOOL("true")                        # → True
TO_BOOL("yes")                         # → True
TO_BOOL("")                            # → False
TO_BOOL(2.5)                           # → True
TO_BOOL(0.0)                           # → False
TO_BOOL(GET_PARAM("123456.ignition", 0))   # → True
```

### `TO_STR(value)`
Python `str()` rendering: `True`/`False` capitalized, floats keep their `.0`, large and tiny floats use scientific
notation.

```lcl
TO_STR(42)                             # → "42"
TO_STR(3.0)                            # → "3.0"
TO_STR(1.5)                            # → "1.5"
TO_STR(True)                           # → "True"
TO_STR(100000.0)                       # → "100000.0"
TO_STR(0.00001)                        # → "1e-05"
TO_STR(1e16)                           # → "1e+16"
```

### `TO_INT(value)`
Integers pass through, booleans become 0/1, floats truncate toward zero, strings parse as integers or, if decimal,
keep the integer part. Text that is not a number gives `None`.

```lcl
TO_INT("42")                           # → 42
TO_INT(" 7 ")                          # → 7
TO_INT("3.14")                         # → 3
TO_INT("-3.7")                         # → -3
TO_INT("1e3")                          # → 1000
TO_INT(3.9)                            # → 3
TO_INT(-3.9)                           # → -3
TO_INT(True)                           # → 1
TO_INT("abc")                          # → None
```

### `TO_FLOAT(value)`
Python `float()` rules. Text that is not a number gives `None`.

```lcl
TO_FLOAT("2.5")                        # → 2.5
TO_FLOAT(3)                            # → 3.0
TO_FLOAT(" 1_000.5 ")                  # → 1000.5
TO_FLOAT(True)                         # → 1.0
TO_FLOAT("abc")                        # → None
```

### `UNIX_TO_STR(unix, format, timezone?)`
Formats a UNIX timestamp (seconds). The timestamp goes through `int()` (floats truncate, numeric strings work).

- `format` — Python `strftime` directives in the C locale: `%Y %m %d %H %M %S %f %z %Z %a %A %b %B %p %I %j %U %W %w
  %u %V %G %g %y %C %c %x %X %D %F %T %R %e %k %l %s %n %t %%`, plus the `-` flag (`%-d` = no zero padding).
  An unknown directive is emitted unchanged.
- `timezone` — IANA name, optional, default `"UTC"`. A well-formed but unknown name falls back to UTC; a malformed
  name (empty, absolute, containing `..`) gives `None`.
- Years 1 to 9999 only.

```lcl
UNIX_TO_STR(1700000000, "%Y-%m-%d %H:%M:%S")                          # → "2023-11-14 22:13:20"
UNIX_TO_STR(1700000000, "%Y-%m-%d %H:%M:%S", "America/Panama")        # → "2023-11-14 17:13:20"
UNIX_TO_STR(1700000000, "%d/%m/%Y %H:%M", "Europe/Madrid")            # → "14/11/2023 23:13"
UNIX_TO_STR(1700000000, "%A %B %d", "UTC")                            # → "Tuesday November 14"
UNIX_TO_STR(1700000000, "%I:%M %p", "America/Bogota")                 # → "05:13 PM"
UNIX_TO_STR(1700000000, "%y %j %z %Z", "America/Panama")              # → "23 318 -0500 EST"
UNIX_TO_STR(1700000000.9, "%H:%M:%S")                                 # → "22:13:20"
UNIX_TO_STR("1700000000", "%Y")                                       # → "2023"
UNIX_TO_STR(1700000000, "%Y-%m-%d", "Nowhere/Land")                   # → "2023-11-14"
UNIX_TO_STR(1700000000, "%Y-%m-%d", "")                               # → None
UNIX_TO_STR(NOW(), "%Y-%m-%d")                                        # → "2023-11-14"
```

### `HEX_TO_STR(hex)`
Decodes hex byte pairs into text. Optional `0x` prefix; ASCII whitespace between bytes is allowed. The decoded
bytes must be ASCII, otherwise `None`. Only strings are accepted.

```lcl
HEX_TO_STR("48656c6c6f")               # → "Hello"
HEX_TO_STR("0x48656c6c6f")             # → "Hello"
HEX_TO_STR("48 65 6c")                 # → "Hel"
HEX_TO_STR("zz")                       # → None
HEX_TO_STR("486")                      # → None
HEX_TO_STR("c3a9")                     # → None
HEX_TO_STR(GET_PARAM("123456.payload", ""))   # → "Hello"
```

### `STR_TO_HEX(value)`
Renders the value with `str()` and returns its ASCII bytes as lowercase hex without prefix. Non-ASCII text gives `None`.

```lcl
STR_TO_HEX("Hello")                    # → "48656c6c6f"
STR_TO_HEX(255)                        # → "323535"
STR_TO_HEX("é")                        # → None
```

### `HEX_TO_INT(hex)`
Parses a hexadecimal string (optional sign, optional `0x`) as an integer of any size. Only strings are accepted
(a number gives `None`).

```lcl
HEX_TO_INT("ff")                       # → 255
HEX_TO_INT("0xFF")                     # → 255
HEX_TO_INT("-ff")                      # → -255
HEX_TO_INT("ffffffffffffffffff")       # → 4722366482869645213695
HEX_TO_INT("zz")                       # → None
HEX_TO_INT(255)                        # → None
```

### `INT_TO_HEX(value)`
`int()` of the value, as lowercase hex without prefix. Negative numbers keep the sign (`"-ff"`).

```lcl
INT_TO_HEX(255)                        # → "ff"
INT_TO_HEX(-255)                       # → "-ff"
INT_TO_HEX(255.9)                      # → "ff"
INT_TO_HEX("16")                       # → "10"
INT_TO_HEX(0)                          # → "0"
```

---

## String operations

### `CONCAT(a, b, ...)`
Joins its arguments after rendering each with `TO_STR` rules (numbers and booleans are fine, no `TO_STR` needed).
No arguments give `""`. A `None` argument gives `None`.

```lcl
CONCAT("a", 1, 2.5, True)              # → "a12.5True"
CONCAT()                               # → ""
CONCAT("a", None)                      # → None
CONCAT("Speed: ", GET_PARAM("123456.speed", 0), " km/h")   # → "Speed: 60 km/h"
CONCAT("Temp: ", ROUND(21.5), "C")     # → "Temp: 22C"
```

### `SUBSTRING(value, start, end?)`
Python slice semantics over characters: negative indices count from the end, out-of-range indices are clamped,
`start >= end` gives `""`. `value` must be a **string** (a number gives `None`, convert with `TO_STR`); indices must be
integers.

```lcl
SUBSTRING("Hello, World!", 0, 5)       # → "Hello"
SUBSTRING("Hello, World!", 7)          # → "World!"
SUBSTRING("Hello", -3)                 # → "llo"
SUBSTRING("Hello", 1, -1)              # → "ell"
SUBSTRING("Hello", 3, 1)               # → ""
SUBSTRING("Hello", 0, 100)             # → "Hello"
SUBSTRING("Héllo", 0, 2)               # → "Hé"
SUBSTRING(12345, 0, 2)                 # → None
SUBSTRING(TO_STR(12345), 0, 2)         # → "12"
SUBSTRING("Hello", 1.5)                # → None
```

### `CONTAINS(value, search)`, `STARTS_WITH(value, search)`, `ENDS_WITH(value, search)`
The default order is `(value, search)`: text first, then what to look for (the legacy engine had it reversed).
Case-sensitive. Both arguments are rendered with `str()`, so numbers work. Returns a boolean.

**Python-compatibility mode.** A runtime that compiles with `lcl.WithPythonCompat()` takes these three functions as
`(search, value)`, the legacy engine's order, so formulas written for the legacy engine evaluate identically:
`CONTAINS("PUMP", GET_PARAM("dev.event.type", ""))` is then True for the event `EVT_PUMP_DELIVERY_PROGRESS_ID_003`.
Non-string arguments still give `None` in both modes. The mode is fixed per compiled program and affects nothing else
(`REGEX`, `DIVIDE`, `TO_BOOL`, `TO_INT` keep their documented behaviour). The examples below use the default order.

```lcl
CONTAINS("Hello", "ell")               # → True
CONTAINS("Hello", "xyz")               # → False
CONTAINS("Hello", "")                  # → True
CONTAINS(12345, 23)                    # → True
STARTS_WITH("Hello", "He")             # → True
STARTS_WITH("Hello", "he")             # → False
ENDS_WITH("Hello", "lo")               # → True
CONTAINS("Hello", None)                # → None
```

### `REGEX(value, pattern)`
True when the pattern matches **anywhere** in the string (use `^` and `$` to anchor). Both arguments must be
strings. Python-flavored: `\d`, lookarounds, inline flags such as `(?i)`, and `(?P<name>...)` groups work. An
invalid pattern, a non-string or a timeout (1 s) gives `None`. In a non-raw string `\1` is the control character
U+0001 (Python parity), so write backreferences as `\\1`.

```lcl
REGEX("ABC123", "^[A-Z]{3}[0-9]{3}$")  # → True
REGEX("xxAB12", "[A-Z]{2}")            # → True
REGEX("ab1234", "\d{4}")               # → True
REGEX("abc", "ABC")                    # → False
REGEX("abc", "(?i)ABC")                # → True
REGEX("ab12", "(?P<l>[a-z]+)(?P<n>\d+)")   # → True
REGEX("foobar", "foo(?=bar)")          # → True
REGEX("abab", "(ab)\\1")               # → True
REGEX("a.b", "a\.b")                   # → True
REGEX("abc", "(")                      # → None
REGEX(123, "1")                        # → None
```

---

## Randomizers

Values are drawn from Go's generator, so they differ from the legacy engine by nature. Do not use them for results
that must be reproducible.

### `RANDOM(min, max)`
A random float between the bounds (Python `random.uniform`); bounds go through `float()`.

```lcl
RANDOM(1, 2)                           # → 1.0540703142767676
RANDOM("1", "2")                       # → 1.0540703142767676
```

(The shown value belongs to the lab's fixed seed; real evaluations vary.)

### `RANDOM_INT(min, max)`
A random integer in `[min, max]`, both ends inclusive; bounds go through `int()` (floats truncate). `min > max`
gives `None`.

```lcl
RANDOM_INT(1, 10)                      # → 10
RANDOM_INT(5, 1)                       # → None
RANDOM_INT(1.9, 3.2)                   # → 3
```

(Again the seeded lab value; real results are any integer in range.)

---

## Utilities

### `CONSTANT(value)`
Returns its argument. It exists for readability and is **not required**: literals work directly as fallbacks and
branches. It is the one place where `None` passes through.

```lcl
CONSTANT(5)                            # → 5
CONSTANT("x")                          # → "x"
CONSTANT(None)                         # → None
```

### `NOW()`
The current UNIX time in seconds, as a float. No arguments.

```lcl
NOW()                                  # → 1700000000.0
```

### `GET_TIME_DIFFERENCE()`
Seconds, as an integer, between the previous and the current message of the asset. No arguments.

```lcl
GET_TIME_DIFFERENCE()                  # → 30
```

### `PRIMARY_DEVICE()`
The identifier of the asset's primary device, as a string (`None` if the asset has none). Use it to build portable
parameter keys. Not usable with asset cluster mode or static asset mode.

```lcl
PRIMARY_DEVICE()                       # → "123456"
CONCAT(PRIMARY_DEVICE(), ".speed")     # → "123456.speed"
```

### `VERSION()`
The engine banner, `"LCL <version> - Layrz SDK Runtime"`. On the Go engine `<version>` is the release tag of the
`lcl` module.

---

## Quick index

| Category | Functions |
|---|---|
| Data extraction | `GET_PARAM`, `GET_SENSOR`, `GET_CUSTOM_FIELD`, `GET_PREVIOUS_SENSOR`, `GET_DISTANCE_TRAVELED`, `IS_PARAMETER_PRESENT`, `IS_SENSOR_PRESENT`, `IS_NONE` |
| Logical | `COMPARE`, `DIFFERENT`, `GREATER_THAN`, `GREATER_THAN_OR_EQUALS_TO`, `LESS_THAN`, `LESS_THAN_OR_EQUALS_TO`, `INSIDE_RANGE`, `OUTSIDE_RANGE`, `AND_OPERATOR`, `OR_OPERATOR`, `NOT`, `IF` |
| Arithmetic | `SUM`, `SUBSTRACT`, `MULTIPLY`, `DIVIDE`, `CEIL`, `FLOOR`, `ROUND`, `SQRT` (2-arg `SQRT` and 2-arg `ROUND` are Go-only) |
| Math extensions (Go-only) | `SIN`, `COS`, `TAN`, `TO_RAD`, `TO_DEG`, `LN`, `LOG`, `EXP`, `MOD`, `ABS`, `PI`, `E`, `FACTORIAL` |
| Type transformers | `TO_BOOL`, `TO_STR`, `TO_INT`, `TO_FLOAT`, `UNIX_TO_STR`, `HEX_TO_STR`, `STR_TO_HEX`, `HEX_TO_INT`, `INT_TO_HEX` |
| Strings | `CONCAT`, `SUBSTRING`, `CONTAINS`, `STARTS_WITH`, `ENDS_WITH`, `REGEX` |
| Randomizers | `RANDOM`, `RANDOM_INT` |
| Utilities | `CONSTANT`, `NOW`, `GET_TIME_DIFFERENCE`, `PRIMARY_DEVICE`, `VERSION` |
