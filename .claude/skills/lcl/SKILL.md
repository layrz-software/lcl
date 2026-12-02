---
name: lcl
description: >
  Authoritative guide for writing LCL (Layrz Compute Language) formulas: sensors and triggers on the Layrz
  platform. Invoke this skill whenever the user wants to write, build, create, debug, fix or understand an LCL
  formula, a sensor formula, a trigger formula or an "LCL expression"; says "/lcl"; mentions any LCL function by
  name (GET_PARAM, GET_SENSOR, GET_CUSTOM_FIELD, GET_PREVIOUS_SENSOR, IF, SUM, SUBSTRACT, MULTIPLY, DIVIDE,
  COMPARE, GREATER_THAN, AND_OPERATOR, CONCAT, REGEX, UNIX_TO_STR, HEX_TO_STR, PRIMARY_DEVICE, ROUND, MOD, SIN,
  and so on); wants to compute a value from device parameters or from other sensors; wants an alert, flag or
  label "when X" (for example "alert when temperature is above 95", "fire when the door is open"); or asks how
  to convert units, accumulate over time, decode a hex payload or format a timestamp inside Layrz. Even if the
  user just says "create a sensor that does X" or "write a formula for Y" in a Layrz context, load this skill
  first. This skill is the sole source of truth for the LCL language as the Go engine runs it: it is about
  writing formulas, NOT about embedding or running the Go runtime (no Go API here). Do NOT guess function
  behaviour from other documentation, read the references.
---

> **This skill is the authoritative reference for writing LCL formulas.** Function signatures and results are in
> `references/functions.md`, exact language rules in `references/semantics.md`, ready-to-adapt formulas in
> `references/patterns.md`, and trigger specifics in `references/triggers.md`. Every example in those files was
> evaluated by the engine. Do not rely on older LCL documentation when it disagrees: this skill describes the
> current engine.

---

## What is LCL?

LCL (Layrz Compute Language) is our interpretation of a calculation language (like the formulas in Microsoft Excel
or Google Sheets) to perform mathematical and logical operations within Layrz. Its motto: *easy to learn, easy to
use, and powerful enough to solve any problem*, even for people without a technical background. Full reference
site: <https://developers.layrz.com/lcl/>.

On the platform an LCL formula is used for:

- **Sensors**: the formula runs whenever a device message arrives and its result becomes the sensor value.
- **Triggers**: the formula must evaluate to a boolean; `True` fires the trigger (see `references/triggers.md`).

---

## Core rules

**1. One expression, nested calls only.** A formula is a single function call whose arguments are literals or more
calls. There are **no operators** (`+`, `>`, `==`, `and`), **no variables**, no assignments, no loops, no lists.
Write `SUM(a, b)` not `a + b`, `GREATER_THAN(a, b)` not `a > b`, `IF(...)` not `x if c else y`. Line breaks and `#`
comments are fine inside the parentheses.

**2. Literals:** `"text"` or `'text'`, integers (`5`), decimals (`2.5`), `True`, `False`, `None`, and a minus sign
on a number (`-5`).

**3. `None` propagates.** If any argument of a call is `None`, the call returns `None`; it cascades up the whole
tree. Only the fallback of the `GET_*` functions, `IS_NONE`, the two branches of `IF` and `CONSTANT` accept `None`.
Always give `GET_PARAM`, `GET_SENSOR`, `GET_CUSTOM_FIELD` and `GET_PREVIOUS_SENSOR` a **fallback** that keeps the
rest of the formula harmless (`0` for sums, `False` for flags, `""` for text).

```lcl
SUM(GET_PARAM("123456.missing"), 1)       # → None
SUM(GET_PARAM("123456.missing", 0), 1)    # → 1.0
```

**4. Fallbacks are optional, and literals work.** `GET_SENSOR("slug")` is valid (the fallback defaults to `None`),
and `GET_SENSOR("slug", 0)` needs no `CONSTANT(0)`. `CONSTANT(x)` is still accepted anywhere, it just returns `x`.
A fallback only applies when the key is **absent**; a key present with a null value yields `None`.

**5. Device nomenclature.** Device parameters are `{device_ident}.{parameter}`. Use `PRIMARY_DEVICE()` to make a
formula portable across cloned assets:

```lcl
GET_PARAM(CONCAT(PRIMARY_DEVICE(), ".speed"), 0)    # → 60
```

**6. Types and truthiness.** Types: integer, float, string, boolean, `None`. `"10"` is not `10`.
Arithmetic (`SUM`, `SUBSTRACT`, `MULTIPLY`, `DIVIDE`, `SQRT`) returns **floats** (`SUM(1, 2)` is `3.0`); `ROUND`,
`CEIL`, `FLOOR` and `TO_INT` return integers; `ROUND(x)` rounds half to even (the two-argument `ROUND(x, digits)` is Go-only and returns a float). Numeric
strings convert in arithmetic (`SUM(1, "2")` is `3.0`) but **not** in comparisons or rounding: wrap with
`TO_FLOAT` / `TO_INT`. `IF` and `NOT` use Python truthiness: `0`, `0.0`, `""`, `False` are false; `"0"` is true.
Comparison functions order **numbers only** (`GREATER_THAN("b", "a")` is `None`).

**7. Compile errors vs runtime `None`.** Problems visible in the text fail when the formula is compiled/saved:
unknown function, wrong argument count, operators or variables, a literal zero divisor in `DIVIDE`/`MOD`
(`division by zero is indeterminate`), a literal zero `SQRT` index, a non-integer literal `ROUND` digits, a literal `FACTORIAL` argument outside 0 to 100.
Everything that depends on data (a missing key, a failed cast, a divisor that is zero at runtime, an invalid regex)
**never raises and never returns error text**: the result is `None`.

```lcl
DIVIDE(1, 0)                              # → COMPILE ERROR: division by zero is indeterminate
DIVIDE(1, GET_SENSOR("zero", 0))          # → None
```

**8. Case sensitivity.** Function names must be UPPER_CASE; custom field names, sensor slugs and every string
comparison are case-sensitive.

**9. Strings and escapes.** `"\d"` works as in Python (unknown escapes keep the backslash), so regex patterns need
no doubling. `\1` to `\7` are octal escapes, write backreferences as `\\1`.

**10. Multi-level sensors need an iteration cycle** (see below).

---

## Required intake: ask before writing

When the user has **not** provided the following, ask for it (all missing items in one message) before writing a
formula. Never guess missing details.

1. **What should the formula compute or detect?** Plain-language goal (e.g. "humidity percent from a BLE
   peripheral", "overheat alert when temperature is above 95").
2. **What is the source parameter or sensor?** Full parameter name (e.g. `FE:D7:0C:C1:4B:43.humidity.percent`) or
   the slug of the upstream sensor.
3. **Is the parameter from the primary device?** If yes, build the key with `PRIMARY_DEVICE()`.
4. **What is the expected output type?** Numeric, string (label) or boolean (flag/alert; always boolean for a trigger).
5. **What is the measuring unit?** `%`, `°C`, `km/h`, `L`, `V`... Required even for dimensionless ratios (`ratio`,
   `count`). Not needed for a trigger.

If the user's message already answers some of these, ask only for the rest. If everything is present, do not delay:
write the formula.

---

## Workflow

1. Run the intake above.
2. Pick the data source: `GET_PARAM` (raw device value) or `GET_SENSOR` (another sensor), with a fallback.
3. Build the formula inside out: extraction, conversion (`TO_FLOAT`, `TO_INT`), computation, rounding, labelling.
4. Check the failure paths: what happens when the parameter is missing (`None` or the fallback), when it is text, when
   a divisor is zero.
5. Choose the iteration cycle (sensors) and slugs, then deliver in the output format below.
6. Look functions up in `references/functions.md`; adapt a recipe from `references/patterns.md` when one fits.

---

## Iteration cycle (sensors)

The **iteration cycle** is a per-sensor ordering number (1 to 15) that controls the evaluation order within an asset.
Sensors run from the lowest to the highest cycle before the platform stores any result.

If sensor B reads `GET_SENSOR("a.slug", 0)` and A has the same or a higher cycle than B, B reads A's value from the
*previous* message, not the current one. Raising B's cycle above A's fixes it.

**Rule:** a sensor's cycle must be **strictly greater** than the cycle of every sensor it reads via `GET_SENSOR`.

**Common practice, four tiers with gaps** (so you can insert sensors later without renumbering):

| Tier | Cycle | Use |
|---|---|---|
| Base | 1 | Reads only `GET_PARAM` or position fields |
| Derived | 5 | Reads cycle-1 sensors with `GET_SENSOR` |
| Aggregated | 10 | Reads cycle-5 sensors |
| Top level | 15 | Alerts, totals or labels built from cycle-10 sensors |

**Always suggest an iteration cycle** with a sensor. Only `GET_PARAM`: suggest **1**. Reads another sensor: ask for (or
infer) its cycle and suggest the next tier up. Triggers have no iteration cycle.

---

## Slug suggestions (sensors)

Always suggest **3 to 5 slug options**, best first, and let the user choose. Slugs:

- use `dot.notation`, all segments lowercase, no underscores (`vehicle.speed`, `engine.oil.pressure`);
- describe **what** the value is, not its source (`vehicle.speed`, not `canbus.speed`);
- are concise and unambiguous;
- reflect the output type: measurement is noun-based (`fuel.level`), a boolean is condition-based
  (`engine.overheat`, `door.open`), a status label is state-based (`vehicle.status`).

```markdown
Suggested slugs (best → alternative):
1. vehicle.speed          ← recommended
2. vehicle.speed.kmh
3. asset.speed
4. gps.speed
5. telemetry.speed

Measuring unit: km/h
```

---

## Output format for a delivered formula

Deliver, in this order:

1. **The formula**, in a fenced `lcl` block, indented one argument per line when it nests more than two levels.
2. **Explanation**: one or two sentences on what it computes and what it returns when data is missing.
3. **Iteration cycle** with the reason (sensors).
4. **Slug suggestions** with the recommended one marked, and the **measuring unit** (sensors).
5. **Test values**: two or three sample inputs with the expected result, including a missing-data case.
6. **Warnings**, if any: Go-only functions used, assumptions about parameter types, history required for
   `GET_PREVIOUS_SENSOR`.

For a trigger: the formula, one sentence on when it fires, trigger kind `FORMULA`, test values
(see `references/triggers.md`).

---

## Common patterns

(Results shown against the sample message described in `references/functions.md`; more in `references/patterns.md`.)

Threshold label:

```lcl
IF(GREATER_THAN(GET_SENSOR("engine.temp", 0), 95), "OVERHEAT", "NORMAL")    # → "OVERHEAT"
```

Multi-condition:

```lcl multi
IF(
  AND_OPERATOR(
    GREATER_THAN(GET_SENSOR("engine.temp", 0), 90),
    COMPARE(GET_SENSOR("status", 0), 1)
  ),
  "CRITICAL",
  "OK"
)  # → "CRITICAL"
```

Unit conversion (°C to °F), and rounding to one decimal:

```lcl
SUM(MULTIPLY(GET_PARAM("123456.temperature", 0), 1.8), 32)                        # → 70.7
DIVIDE(ROUND(MULTIPLY(GET_PARAM("123456.temperature", 0), 10)), 10)               # → 21.5
```

Accumulation (liters in this interval from a flow in L/s) and delta against the previous reading:

```lcl
MULTIPLY(GET_SENSOR("flow_rate", 0), GET_TIME_DIFFERENCE())                       # → 75.0
SUBSTRACT(GET_SENSOR("odometer", 0), GET_PREVIOUS_SENSOR("odometer", 0))          # → 100.0
```

Hex payload and timestamp:

```lcl
HEX_TO_STR(GET_PARAM("123456.payload", ""))                                       # → "Hello"
UNIX_TO_STR(NOW(), "%Y-%m-%d %H:%M:%S", "America/Panama")                         # → "2023-11-14 17:13:20"
```

Label and validation:

```lcl
CONCAT("Speed: ", GET_PARAM("123456.speed", 0), " km/h")                          # → "Speed: 60 km/h"
IF(REGEX(GET_PARAM("123456.plate", ""), "^[A-Z]{3}[0-9]{3}$"), "VALID", "INVALID")    # → "VALID"
```

Cascading states: nest `IF` (first true condition wins); see `references/patterns.md`.

---

## Common mistakes

| Mistake | Fix |
|---|---|
| Writing `a + b`, `a > b`, a variable, or Python syntax | Nested calls only: `SUM`, `GREATER_THAN`, `IF`; compile error otherwise |
| Arithmetic on a text parameter | Wrap with `TO_FLOAT()` / `TO_INT()`; unconvertible text is silently skipped by `SUM` |
| Comparing a text number: `GREATER_THAN(GET_PARAM("k", "0"), 5)` returns `None` | `TO_FLOAT(...)` first |
| Comparing strings with `GREATER_THAN` | Strings are not ordered (`None`); only `COMPARE`/`DIFFERENT` work on text |
| `ROUND(x, 2)` on a formula that must also run on the legacy engine | Two-argument `ROUND` is Go-only; portable form: `DIVIDE(ROUND(MULTIPLY(x, 100)), 100)` |
| `SUBTRACT(...)` | The function is spelled `SUBSTRACT` |
| `CONTAINS("search", value)` reversed | The default order is `(value, search)`; the `(search, value)` order of the legacy engine exists only on a runtime started with `WithPythonCompat` |
| Forgetting the fallback, getting `None` all the way up | Add one, or test with `IS_NONE` |
| `LESS_THAN` with a `0` fallback fires on missing data (triggers) | High fallback or an `IS_SENSOR_PRESENT` guard |
| `AND_OPERATOR`/`OR_OPERATOR` fed numbers or strings | Feed booleans (comparison results) |
| `DIVIDE(x, 0)` with a typed-in zero | Compile error; a zero from data gives `None` |
| Hardcoded device ident | `CONCAT(PRIMARY_DEVICE(), ".param")` |
| Wrong custom field casing | Match the exact name defined on the asset |
| Reading a sensor with the same or higher iteration cycle | Give the reader a strictly higher cycle |
| `GET_PREVIOUS_SENSOR` returns the fallback | The sensor needs value history enabled |
| Expecting `"\1"` to be a regex backreference | Write `"\\1"` |
| Using `RANDOM` / `NOW` where a reproducible value is required | They change on every evaluation |

---

## Go-only extensions: warning

LCL historically ran on the Python `layrz-sdk` engine, and the Go engine matches it function by function except for
a short list of deliberate fixes (`references/semantics.md` section 8). It also adds functions that exist **only on
the Go engine**:

`SIN`, `COS`, `TAN`, `TO_RAD`, `TO_DEG`, `LN`, `LOG`, `EXP`, `MOD`, `ABS`, `PI`, `E`, `FACTORIAL`, and the
two-argument forms `SQRT(x, n)` (the n-th root) and `ROUND(x, digits)` (round to decimals).

A formula that uses any of them **only runs on the Go engine**; on the legacy Python engine it cannot compile or
evaluate. Therefore:

- **State it** when you deliver such a formula ("uses Go-only functions: MOD, SIN").
- **Avoid them** when the user cannot confirm their platform runs the Go engine, or when the formula must also run on
  the legacy engine. Offer the portable alternative when one exists: `MULTIPLY(x, x)` instead of `EXP(x, 2)`,
  `IF(GREATER_THAN(x, 0), x, MULTIPLY(x, -1))` instead of `ABS(x)`, `SUBSTRACT(x, MULTIPLY(FLOOR(DIVIDE(x, n)), n))`
  instead of `MOD(x, n)` for positive operands.
- Behaviours that also differ on the legacy engine even without Go-only functions (reversed `CONTAINS` arguments,
  start-anchored `REGEX`, a runtime division by zero returning the running value, `TO_INT("3.14")` raising, mandatory
  `GET_*` fallbacks, error strings as values) are listed in `references/semantics.md` section 8.

---

## References

Read these when you need detail:

| File | Contents |
|---|---|
| `references/functions.md` | Complete catalog of all 63 functions by category (data extraction, logical, arithmetic, math extensions, type transformers, strings, randomizers, utilities): signature, parameters, return type, None and invalid-input behaviour, compile errors, verified examples. Go-only functions marked |
| `references/semantics.md` | Types and numeric coercion, truthiness and the exact `IF`/`AND_OPERATOR`/`OR_OPERATOR`/`NOT`/`TO_BOOL` algorithms, comparisons, None propagation and fallbacks, string escapes, the full compile-error list, differences from the legacy Python engine |
| `references/patterns.md` | Cookbook: thresholds, multi-condition alerts, cascading `IF`, unit conversions, accumulation with `GET_TIME_DIFFERENCE`, deltas with `GET_PREVIOUS_SENSOR`, totalizers, hex decoding, timestamps, labels, regex, trigonometry and geometry |
| `references/triggers.md` | LCL as trigger formulas: the boolean contract, missing-data traps, patterns, mistakes, deliverable format |
