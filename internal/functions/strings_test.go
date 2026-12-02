package functions_test

import "testing"

func TestStrings(t *testing.T) {
	runCases(t, []evalCase{
		{`CONCAT("a", "b", "c")`, "abc"},
		{`CONCAT("Speed: ", TO_STR(60), " km/h")`, "Speed: 60 km/h"},
		{`CONCAT("x", 1, 2.0, True)`, "x12.0True"},
		{`CONCAT(PRIMARY_DEVICE(), ".temperature")`, "123456.temperature"},
		{`CONCAT()`, ""},
		{`CONCAT(1.5)`, "1.5"},
		{`CONCAT("a", None)`, nil},
		{`SUBSTRING("Hello, World!", 0, 5)`, "Hello"},
		{`SUBSTRING("Hello, World!", 7)`, "World!"},
		{`SUBSTRING("Hello", -3)`, "llo"},
		{`SUBSTRING("Hello", 0, -1)`, "Hell"},
		{`SUBSTRING("Hello", 3, 1)`, ""},
		{`SUBSTRING("Hello", 10)`, ""},
		{`SUBSTRING("Hello", -10, 2)`, "He"},
		{`SUBSTRING("héllo", 1, 2)`, "é"},
		{`SUBSTRING("abc", True)`, "bc"}, // a bool is an int in Python
		{`SUBSTRING("abc", 0, True)`, "a"},
		{`SUBSTRING("abc", 1.0)`, nil},
		{`SUBSTRING("abc", 0, "2")`, nil},
		{`SUBSTRING(5, 0)`, nil},
		{`CONTAINS("ERROR: boom", "ERROR")`, true}, // text first, then the search term
		{`CONTAINS("ERROR", "ERROR: boom")`, false},
		{`CONTAINS("error", "ERROR")`, false},
		{`CONTAINS(12345, 34)`, true}, // values go through str()
		{`CONTAINS(5, "5")`, true},
		{`CONTAINS("abc", True)`, false},
		{`STARTS_WITH("TRUCK-1", "TRUCK-")`, true},
		{`STARTS_WITH("TRUCK-", "TRUCK-1")`, false},
		{`STARTS_WITH("truck-1", "TRUCK-")`, false},
		{`STARTS_WITH(123, 12)`, true},
		{`ENDS_WITH("pump_active", "_active")`, true},
		{`ENDS_WITH("pump", "_active")`, false},
		{`ENDS_WITH(1.5, "5")`, true},
		{`REGEX("ABC123", "^[A-Z]{3}[0-9]{3}$")`, true},
		{`REGEX("abc123", "^[A-Z]{3}[0-9]{3}$")`, false},
		{`REGEX("xxAB12", "[A-Z]{2}")`, true}, // search semantics: the match may start anywhere
		{`REGEX("a1", "^1")`, false},
		{`REGEX("xx", "(")`, nil},
		{`REGEX(5, "a")`, nil},
		{`REGEX("a", 5)`, nil},
		{`REGEX("foobar", "foo(?=bar)")`, true},
		{`REGEX("foobaz", "foo(?=bar)")`, false},
		{`REGEX("abab", "(ab)\\1")`, true},
		{`REGEX("abab", "(?P<x>ab)(?P=x)")`, true},
		{`REGEX("hello world", "wor")`, true},
	})
}
