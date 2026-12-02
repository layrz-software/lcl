# LCL Pattern Cookbook

Realistic sensor and trigger formulas. Replace slugs, parameter names and constants with the real ones. Every
result shown was evaluated by the engine against this sample message (the same one used in `functions.md`):

| Source | Contents |
|---|---|
| Parameters | `123456.temperature` = 21.5, `123456.speed` = 60, `123456.payload` = `"48656c6c6f"`, `123456.plate` = `"ABC123"`, `123456.ignition` = 1 |
| Sensors | `engine.temp` = 99, `status` = 1, `odometer` = 1500.0, `flow_rate` = 2.5, `total_liters` = 4200, `humidity` = 55 |
| Previous sensors | `odometer` = 1400.0 |
| Other | primary device `"123456"`, time difference 30 s, distance 12.5 m, `NOW()` = 1700000000, no `heading` or `maxCapacity` data |

Reminders: arithmetic returns floats; `ROUND(x)` takes one argument (`ROUND(x, digits)` is Go-only); give `GET_*` a fallback; literals work as
fallbacks and branches without `CONSTANT`. Patterns marked **Go-only** use functions the legacy Python engine
lacks.

---

## 1. Thresholds and labels

### Over-limit flag (boolean)
```lcl
GREATER_THAN(GET_PARAM(CONCAT(PRIMARY_DEVICE(), ".speed"), 0), 50)  # → True
```
`True` when the speed parameter of the primary device exceeds 50. The fallback `0` means "no data" is `False`, not
`None`.

### Two-state label
```lcl
IF(GREATER_THAN(GET_SENSOR("engine.temp", 0), 95), "OVERHEAT", "NORMAL")  # → "OVERHEAT"
```

### Cascading states
```lcl multi
IF(
  GREATER_THAN(GET_SENSOR("humidity", 0), 80),
  "HIGH",
  IF(
    GREATER_THAN(GET_SENSOR("humidity", 0), 40),
    "MEDIUM",
    "LOW"
  )
)  # → "MEDIUM"
```
Order the tests from the most to the least restrictive; the first true condition wins.

### Range check
```lcl
IF(INSIDE_RANGE(GET_SENSOR("humidity", 0), 30, 70), "VALID", "OUT_OF_RANGE")  # → "VALID"
```
Both ends are inclusive.

### Outside a window
```lcl
OUTSIDE_RANGE(GET_SENSOR("engine.temp", 0), 60, 95)  # → True
```

### Clamp a value to 0..100
```lcl multi
IF(
  GREATER_THAN(GET_SENSOR("humidity", 0), 100),
  100,
  IF(LESS_THAN(GET_SENSOR("humidity", 0), 0), 0, GET_SENSOR("humidity", 0))
)  # → 55
```

---

## 2. Multi-condition logic

### AND of two conditions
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
Feed `AND_OPERATOR` and `OR_OPERATOR` booleans only (comparison results). A `None` anywhere makes the result `None`,
so give every lookup a fallback.

### OR of two conditions
```lcl
OR_OPERATOR(GREATER_THAN(GET_SENSOR("engine.temp", 0), 95), GREATER_THAN(GET_SENSOR("humidity", 0), 90))  # → True
```

### Ignition on (flags that arrive as 0/1 or text)
```lcl
TO_BOOL(GET_PARAM("123456.ignition", 0))  # → True
```
`TO_BOOL` understands `1`/`0` and the strings `"true"`/`"false"`.

```lcl
IF(TO_BOOL(GET_PARAM("123456.ignition", 0)), "ON", "OFF")  # → "ON"
```

### Treat "missing" differently from "zero"
```lcl
IF(IS_NONE(GET_SENSOR("fuel.level")), "NO_DATA", IF(LESS_THAN(GET_SENSOR("fuel.level"), 10), "LOW", "OK"))  # → "NO_DATA"
```
Without a fallback `GET_SENSOR` returns `None`; `IS_NONE` catches it before any comparison.

### Sensor reporting at all
```lcl
IS_SENSOR_PRESENT("engine.temp")  # → True
```

---

## 3. Unit conversions

### Celsius to Fahrenheit
```lcl
SUM(MULTIPLY(GET_PARAM("123456.temperature", 0), 1.8), 32)  # → 70.7
```

### Fahrenheit to Celsius
```lcl
DIVIDE(SUBSTRACT(70.7, 32), 1.8)  # → 21.5
```

### km/h to m/s and back
```lcl
DIVIDE(GET_PARAM("123456.speed", 0), 3.6)  # → 16.666666666666668
```
```lcl
MULTIPLY(10, 3.6)  # → 36.0
```

### Raw counts to engineering units (linear scaling)
A battery reading in volts, mapped linearly from 3.0 V (0 %) to 4.2 V (100 %):
```lcl multi
ROUND(
  MULTIPLY(
    DIVIDE(SUBSTRACT(GET_PARAM("123456.battery", 3.9), 3.0), SUBSTRACT(4.2, 3.0)),
    100
  )
)  # → 75
```
The fallback `3.9` only makes the example evaluate; in production prefer `0` or a value that cannot be mistaken for
real data.

### Meters to kilometers
```lcl
DIVIDE(GET_DISTANCE_TRAVELED(), 1000)  # → 0.0125
```

---

## 4. Rounding

`ROUND(x)` rounds to a whole number, half to even (an int). `ROUND(x, digits)` rounds to decimals and returns a float,
like Python's `round()`. **Go-only** (the legacy Python engine takes one argument). For a portable formula, scale,
round and unscale.

```lcl
ROUND(GET_PARAM("123456.temperature", 0))  # → 22
```
```lcl
ROUND(GET_PARAM("123456.temperature", 0), 1)  # → 21.5
```
Go-only: one decimal (a float). `ROUND(x, 2)` gives two.

```lcl
DIVIDE(ROUND(MULTIPLY(GET_PARAM("123456.temperature", 0), 10)), 10)  # → 21.5
```
Portable alternative for one decimal. Use `100` for two decimals.

```lcl
FLOOR(DIVIDE(GET_SENSOR("odometer", 0), 1000))  # → 1
```
Whole kilometers from meters. `CEIL` for rounding up.

---

## 5. Accumulation, deltas and totals

### Volume from a flow rate (accumulate over time)
```lcl
MULTIPLY(GET_SENSOR("flow_rate", 0), GET_TIME_DIFFERENCE())  # → 75.0
```
Flow in liters per second times the seconds since the previous message gives the liters in this interval. The
platform sums the interval values over time when the sensor is configured as a totalizer.

### Delta between the current and the previous reading
```lcl
SUBSTRACT(GET_SENSOR("odometer", 0), GET_PREVIOUS_SENSOR("odometer", 0))  # → 100.0
```
`GET_PREVIOUS_SENSOR` needs value history on that sensor; without history you get the fallback (`0`), so the
first delta equals the whole reading. Guard against resets that make the delta negative:

```lcl multi
IF(
  LESS_THAN(SUBSTRACT(GET_SENSOR("odometer", 0), GET_PREVIOUS_SENSOR("odometer", 0)), 0),
  0,
  SUBSTRACT(GET_SENSOR("odometer", 0), GET_PREVIOUS_SENSOR("odometer", 0))
)  # → 100.0
```

### Average speed from distance and time
```lcl
MULTIPLY(DIVIDE(GET_DISTANCE_TRAVELED(), GET_TIME_DIFFERENCE()), 3.6)  # → 1.5
```
Meters per second times 3.6 is km/h. `GET_TIME_DIFFERENCE()` can be `0` at runtime, which makes `DIVIDE` return `None`
rather than fail.

### Tank totalizer
```lcl
SUM(GET_SENSOR("tank1.level", 0), GET_SENSOR("tank2.level", 0), GET_SENSOR("tank3.level", 0))  # → 0.0
```
A missing tank counts as `0` thanks to the fallbacks (the sample message has no tank sensors, hence `0.0`).

### Fill percentage against a capacity stored on the asset
```lcl multi
ROUND(
  MULTIPLY(
    DIVIDE(GET_SENSOR("total_liters", 0), GET_CUSTOM_FIELD("maxCapacity", 5000)),
    100
  )
)  # → 84
```
A custom field arrives with the type the asset defines; if it can be text, wrap it with `TO_FLOAT`. A capacity of `0`
gives `None` (runtime zero divisor), never a crash.

### Safe ratio
```lcl
IF(IS_NONE(DIVIDE(GET_SENSOR("total_liters", 0), GET_SENSOR("zero", 0))), 0, DIVIDE(GET_SENSOR("total_liters", 0), GET_SENSOR("zero", 0)))  # → 0
```
`DIVIDE` returns `None` for a divisor that is zero at runtime; `IS_NONE` lets you substitute a default.

---

## 6. Decoding payloads

### Hex payload to text
```lcl
HEX_TO_STR(GET_PARAM("123456.payload", ""))  # → "Hello"
```
The decoded bytes must be ASCII; otherwise `None`.

### A byte field as a number
```lcl
HEX_TO_INT(SUBSTRING(GET_PARAM("123456.payload", "00"), 0, 4))  # → 18533
```
Characters 0 to 4 of the hex string are the first two bytes, read big-endian.

### Little-endian 16-bit value
```lcl
HEX_TO_INT(CONCAT(SUBSTRING("e803", 2, 4), SUBSTRING("e803", 0, 2)))  # → 1000
```
Swap the byte pairs before converting: `e803` is `0x03e8`.

### Signed 8-bit value
```lcl
IF(GREATER_THAN(HEX_TO_INT("ff"), 127), SUBSTRACT(HEX_TO_INT("ff"), 256), HEX_TO_INT("ff"))  # → -1.0
```
Two's complement by hand: values above 127 subtract 256.

### Integer to hex for display
```lcl
CONCAT("0x", INT_TO_HEX(GET_SENSOR("engine.temp", 0)))  # → "0x63"
```
`INT_TO_HEX` returns lowercase digits without a prefix.

---

## 7. Time

### Timestamp as local text
```lcl
UNIX_TO_STR(NOW(), "%Y-%m-%d %H:%M:%S", "America/Panama")  # → "2023-11-14 17:13:20"
```
`NOW()` is seconds since the UNIX epoch (UTC); the third argument selects the zone.

### Hour of the day, as a number
```lcl
TO_INT(UNIX_TO_STR(NOW(), "%H", "America/Panama"))  # → 17
```

### Business-hours flag (08:00 to 17:59 local)
```lcl multi
AND_OPERATOR(
  GREATER_THAN_OR_EQUALS_TO(TO_INT(UNIX_TO_STR(NOW(), "%H", "America/Panama")), 8),
  LESS_THAN(TO_INT(UNIX_TO_STR(NOW(), "%H", "America/Panama")), 18)
)  # → True
```

### Timestamp from a device parameter
```lcl
UNIX_TO_STR(GET_PARAM("123456.timestamp", 1700000000), "%d/%m/%Y %H:%M", "Europe/Madrid")  # → "14/11/2023 23:13"
```
Devices that report milliseconds need `DIVIDE(value, 1000)` first.

### Seconds into the current day (UTC)
```lcl
MOD(NOW(), 86400)  # → 80000.0
```
**Go-only** (`MOD`).

---

## 8. Text labels and validation

### Label with the current value
```lcl
CONCAT("Speed: ", GET_PARAM("123456.speed", 0), " km/h")  # → "Speed: 60 km/h"
```
`CONCAT` renders numbers itself; no `TO_STR` needed.

### Label with rounded value and unit
```lcl
CONCAT("Temp: ", ROUND(GET_PARAM("123456.temperature", 0)), " C")  # → "Temp: 22 C"
```

### Prefix of an identifier
```lcl
SUBSTRING(GET_PARAM("123456.plate", ""), 0, 3)  # → "ABC"
```

### Contains / starts with
```lcl
IF(CONTAINS(GET_PARAM("123456.plate", ""), "ABC"), "known", "unknown")  # → "known"
```
```lcl
STARTS_WITH(GET_PARAM("123456.plate", ""), "AB")  # → True
```
The order is always `(value, search)`.

### Regex validation
```lcl
IF(REGEX(GET_PARAM("123456.plate", ""), "^[A-Z]{3}[0-9]{3}$"), "VALID", "INVALID")  # → "VALID"
```
Anchors (`^`, `$`) make it a full match; without them the pattern may match anywhere. `\d` works without doubling the
backslash.

---

## 9. Trigonometry and geometry (**Go-only**)

### Components of a velocity vector from speed and heading
```lcl
ROUND(MULTIPLY(GET_PARAM("123456.speed", 0), SIN(TO_RAD(GET_PARAM("123456.heading", 90)))))  # → 60
```
East component of the speed for a heading in degrees (clockwise from north). The fallback heading `90` is only for
the example. Use `COS` for the north component.

```lcl
ROUND(MULTIPLY(GET_PARAM("123456.speed", 0), COS(TO_RAD(60))))  # → 30
```
`SIN`/`COS` results carry floating-point noise (`COS(TO_RAD(90))` is about `6e-17`), so wrap with `ROUND` when you
compare them with whole numbers.

### Normalize an angle to 0..360
```lcl
MOD(SUM(GET_PARAM("123456.heading", 90), 450), 360)  # → 180.0
```
`MOD` returns a result with the divisor's sign, so negative angles wrap correctly too:

```lcl
MOD(-10, 360)  # → 350.0
```

### Compass sector (8 sectors)
```lcl
FLOOR(DIVIDE(MOD(SUM(GET_PARAM("123456.heading", 90), 22.5), 360), 45))  # → 2
```
Sector `0` = N, `1` = NE, `2` = E, and so on; map it to a label with a cascading `IF` if needed.

### Distance between two close points (equirectangular approximation, meters)
```lcl multi
MULTIPLY(
  6371000,
  SQRT(
    SUM(
      EXP(TO_RAD(SUBSTRACT(9.1, 9.0)), 2),
      EXP(MULTIPLY(TO_RAD(SUBSTRACT(-79.4, -79.5)), COS(TO_RAD(DIVIDE(SUM(9.0, 9.1), 2)))), 2)
    )
  )
)  # → 15627.765023665926
```
Point 1 (9.0, -79.5), point 2 (9.1, -79.4); replace the literals with parameters. The mean latitude is
`(lat1 + lat2) / 2`. This is a rough planar formula: fine below a few tens of kilometers, wrong near the poles
and across the antimeridian.

### Inside a circular geofence of 500 m around a known point
```lcl multi
LESS_THAN(
  MULTIPLY(
    6371000,
    SQRT(
      SUM(
        EXP(TO_RAD(SUBSTRACT(9.0001, 9.0)), 2),
        EXP(MULTIPLY(TO_RAD(SUBSTRACT(-79.5001, -79.5)), COS(TO_RAD(9.0))), 2)
      )
    )
  ),
  500
)  # → True
```
For real geofences use the platform's geofence features; this is only for lightweight checks inside a formula.

### Hypotenuse (magnitude of a 3-axis acceleration)
```lcl
SQRT(SUM(EXP(0.1, 2), EXP(0.2, 2), EXP(0.98, 2)))  # → 1.005186549850325
```
The same shape also works with `MULTIPLY(x, x)` and needs no Go-only function: `SQRT(SUM(MULTIPLY(3, 3), MULTIPLY(4, 4)))`.

---

## 10. Scenarios that mix everything

### Alert text for a dashboard
```lcl multi
IF(
  AND_OPERATOR(
    GREATER_THAN(GET_SENSOR("engine.temp", 0), 95),
    TO_BOOL(GET_PARAM(CONCAT(PRIMARY_DEVICE(), ".ignition"), 0))
  ),
  CONCAT("Engine overheating at ", ROUND(GET_SENSOR("engine.temp", 0)), " C"),
  "Engine OK"
)  # → "Engine overheating at 99 C"
```

### Per-asset threshold with a global default
```lcl
GREATER_THAN(GET_SENSOR("engine.temp", 0), GET_CUSTOM_FIELD("maxTemp", 95))  # → True
```
The asset can override the limit with a custom field; assets without it use `95`.
