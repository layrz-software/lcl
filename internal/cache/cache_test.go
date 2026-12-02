package cache

import "testing"

func TestBounded(t *testing.T) {
	c := New[int](2)
	if _, ok := c.Get("a"); ok {
		t.Fatal("empty cache returned a value")
	}
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3) // dropped: cache is full
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Errorf("Get(a) = %v, %v", v, ok)
	}
	if _, ok := c.Get("c"); ok {
		t.Error("cache accepted an entry beyond its bound")
	}
}
