# LCL Triggers

How LCL is used for **formula triggers** (trigger kind `FORMULA`). A trigger evaluates one LCL expression on
every device message and fires an action when the result says "yes". The language, functions and rules are the
same as for sensors (`functions.md`, `semantics.md`); only the expected output changes. Results below use the
sample message of `functions.md` (sensors `engine.temp` = 99, `status` = 1, `humidity` = 55, parameters
`123456.speed` = 60, `123456.ignition` = 1, ...).

---

## 1. The contract

- The formula must evaluate to a **boolean**. `True` fires the trigger; `False` does not.
- **`None` does not fire** (the platform treats a missing result like `False`), and so does any non-boolean you
  did not intend. Do not rely on truthiness of numbers or strings: end the formula with a comparison.
- A trigger has **no iteration cycle**. `GET_SENSOR` reads the sensor values already computed for the current
  message, so a trigger can read any sensor regardless of its cycle.
- Evaluation happens on every message: keep the formula cheap and deterministic.
- The formula text is validated when you save it; compile errors (unknown function, wrong argument count,
  operators, literal zero divisors) are reported then.

Prefer **sensor-level logic** when the same condition feeds several consumers: compute a boolean or label sensor once
(with its iteration cycle) and make the trigger a plain `COMPARE` on it.

## 2. Shape of a good trigger

1. Read data with fallbacks that make "no data" evaluate to `False`.
2. Compare with `GREATER_THAN`, `LESS_THAN`, `COMPARE`, `INSIDE_RANGE`, `OUTSIDE_RANGE`, `CONTAINS`, `REGEX`, ...
3. Combine booleans with `AND_OPERATOR`, `OR_OPERATOR`, `NOT`.
4. The outermost call returns a boolean: a comparison, a logical operator, `NOT`, `TO_BOOL`, `IS_*` or an `IF` whose
   branches are `True` and `False`.

The fallback decides what a missing value means. Pick it on purpose:

```lcl
GREATER_THAN(GET_SENSOR("missing", 0), 5)    # → False
GREATER_THAN(GET_SENSOR("missing"), 5)       # → None
LESS_THAN(GET_SENSOR("missing", 0), 5)       # → True
```

The last line shows the trap: a `0` fallback makes `LESS_THAN(x, 5)` true when the sensor is absent, so a "low
level" trigger fires for a device that simply stopped reporting. For "less than" conditions use a fallback that is
**high** or use `None` plus an explicit presence check (section 4).

## 3. Common patterns

### Speed over a limit
```lcl
GREATER_THAN(GET_SENSOR("vehicle.speed", 0), 100)    # → False
```
```lcl
GREATER_THAN(GET_PARAM(CONCAT(PRIMARY_DEVICE(), ".speed"), 0), 50)    # → True
```

### Value outside a safe window
```lcl
OUTSIDE_RANGE(GET_SENSOR("engine.temp", 0), 60, 95)    # → True
```
A missing sensor gives `0`, which is below 60, so this fires without data. Add a presence guard (section 4) if
that is not what you want.

### Two conditions together
```lcl
AND_OPERATOR(
  COMPARE(GET_SENSOR("status", 0), 1),
  GREATER_THAN(GET_SENSOR("engine.temp", 0), 90)
)
```
Written on one line to be verified here:
```lcl
AND_OPERATOR(COMPARE(GET_SENSOR("status", 0), 1), GREATER_THAN(GET_SENSOR("engine.temp", 0), 90))    # → True
```

### Either condition
```lcl
OR_OPERATOR(GREATER_THAN(GET_SENSOR("engine.temp", 0), 120), GREATER_THAN(GET_SENSOR("humidity", 0), 50))    # → True
```

### Ignition flag from a 0/1 or text parameter
```lcl
TO_BOOL(GET_PARAM("123456.ignition", 0))    # → True
```
```lcl
NOT(TO_BOOL(GET_PARAM("123456.ignition", 0)))    # → False
```

### Boolean sensor
```lcl
COMPARE(GET_SENSOR("door.open", False), True)    # → False
```
Booleans compare with numbers (`True` equals `1`), so this also works for sensors stored as 0/1.

### Per-asset threshold with a default
```lcl
GREATER_THAN(GET_SENSOR("engine.temp", 0), GET_CUSTOM_FIELD("maxTemp", 95))    # → True
```
Custom field names are case-sensitive.

### Text conditions
```lcl
CONTAINS(GET_PARAM("123456.plate", ""), "ABC")    # → True
```
```lcl
REGEX(GET_PARAM("123456.plate", ""), "^[A-Z]{3}[0-9]{3}$")    # → True
```
`CONTAINS`, `STARTS_WITH`, `ENDS_WITH` take `(value, search)` by default, or `(search, value)` when the runtime is in Python-compatibility mode (`WithPythonCompat`). `REGEX` matches anywhere unless anchored.

### Several states, one alert level
```lcl
IF(GREATER_THAN(GET_SENSOR("engine.temp", 0), 95), True, IF(GREATER_THAN(GET_SENSOR("humidity", 0), 90), True, False))    # → True
```
Equivalent to an `OR_OPERATOR`; use `IF` only when branches really differ, and keep both branches boolean.

### Business hours only (Panama time)
```lcl
AND_OPERATOR(
  GREATER_THAN_OR_EQUALS_TO(TO_INT(UNIX_TO_STR(NOW(), "%H", "America/Panama")), 8),
  LESS_THAN(TO_INT(UNIX_TO_STR(NOW(), "%H", "America/Panama")), 18)
)
```
One-line form, evaluated at the sample time (17:13 local):
```lcl
AND_OPERATOR(GREATER_THAN_OR_EQUALS_TO(TO_INT(UNIX_TO_STR(NOW(), "%H", "America/Panama")), 8), LESS_THAN(TO_INT(UNIX_TO_STR(NOW(), "%H", "America/Panama")), 18))    # → True
```

### Change detection against the previous value
```lcl
DIFFERENT(GET_SENSOR("status", 0), GET_PREVIOUS_SENSOR("status", 0))    # → True
```
Fires when the sensor changed since the previous message. The sensor needs value history. The sample message has no
previous `status`, so the fallback `0` is compared with the current `1` and the result is `True`: that is exactly
what happens on the first message of a sensor. Choose the fallback (or add a presence check) so the first message
behaves as you want.

### Sudden jump
```lcl
GREATER_THAN(ABS(SUBSTRACT(GET_SENSOR("odometer", 0), GET_PREVIOUS_SENSOR("odometer", 0))), 50)    # → True
```
`ABS` is **Go-only**; without it use `OR_OPERATOR` of the two directions.

## 4. Handling missing data

| Intent | Formula shape |
|---|---|
| "No data means no alert" (greater-than checks) | fallback `0` (or any low value) |
| "No data means no alert" (less-than checks) | high fallback, or guard with `IS_SENSOR_PRESENT` |
| "No data is itself an alert" | `NOT(IS_SENSOR_PRESENT("slug"))` |
| Ignore `None` explicitly | `AND_OPERATOR(NOT(IS_NONE(x)), <comparison on x>)` — careful: `x` appears twice, and a `None` anywhere in `AND_OPERATOR` still makes it `None`; prefer a fallback |

```lcl
NOT(IS_SENSOR_PRESENT("engine.temperature"))    # → True
```
```lcl
AND_OPERATOR(IS_SENSOR_PRESENT("humidity"), LESS_THAN(GET_SENSOR("humidity", 100), 20))    # → False
```
The guard plus a high fallback gives a "low level" trigger that stays silent for absent sensors.

## 5. Common mistakes

| Mistake | Fix |
|---|---|
| The formula returns a number or string | End it with a comparison, or `TO_BOOL(...)` |
| Comparing text numbers: `GREATER_THAN(GET_PARAM("k", "0"), 5)` returns `None` | Wrap with `TO_FLOAT(...)` |
| `LESS_THAN` with fallback `0` fires when the sensor is missing | High fallback or presence guard |
| `IF` with non-boolean branches | Both branches `True` / `False` |
| Passing numbers or strings to `AND_OPERATOR` / `OR_OPERATOR` | Pass comparison results; `OR_OPERATOR(1, 0)` is `False` |
| Missing fallback leaves `None`, silently never fires | Add a fallback, or accept and test with `IS_NONE` |
| Hardcoded device ident in `GET_PARAM` | `CONCAT(PRIMARY_DEVICE(), ".param")` |
| Using Go-only functions where the legacy engine may still evaluate the trigger | See the warning in `SKILL.md` |

## 6. Deliverable format

1. The formula, indented for readability.
2. One sentence: when it fires (and when it deliberately does not, e.g. missing data).
3. Trigger kind to select on the platform: `FORMULA`.
4. A couple of test inputs and the expected `True`/`False` (include a missing-data case).
