package lcl

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestCacheHitReturnsSameProgram(t *testing.T) {
	c := NewCache(8)
	a, err := c.Compile(`SUM(1, 2)`)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := c.Compile(`SUM(1, 2)`)
	if a != b {
		t.Error("second Compile did not return the cached program")
	}
	if other, _ := c.Compile(`SUM(1, 3)`); other == a {
		t.Error("different sources must not share a program")
	}
	if c.Len() != 2 {
		t.Errorf("Len() = %d, want 2", c.Len())
	}
}

func TestCacheKeyIncludesOptions(t *testing.T) {
	c := NewCache(8)
	def, _ := c.Compile(`SUM(1, 2)`)
	low, _ := c.Compile(`SUM(1, 2)`, WithMaxSteps(3))
	if def == low {
		t.Fatal("programs compiled with different step budgets were shared")
	}
	if again, _ := c.Compile(`SUM(1, 2)`, WithMaxSteps(3)); again != low {
		t.Error("same options must hit the cache")
	}
	if c.Len() != 2 {
		t.Errorf("Len() = %d, want 2", c.Len())
	}
}

func TestCacheNegativeCaching(t *testing.T) {
	c := NewCache(8)
	_, err1 := c.Compile(`1 + 2`)
	_, err2 := c.Compile(`1 + 2`)
	var ce *CompileError
	if !errors.As(err1, &ce) || err1 != err2 {
		t.Fatalf("want the same *CompileError twice, got %v and %v", err1, err2)
	}
	if c.Len() != 1 {
		t.Errorf("Len() = %d, want the failure cached", c.Len())
	}
}

func TestCacheEvictsLeastRecentlyUsed(t *testing.T) {
	c := NewCache(2)
	a, _ := c.Compile(`SUM(1, 1)`)
	b, _ := c.Compile(`SUM(2, 2)`)
	if hit, _ := c.Compile(`SUM(1, 1)`); hit != a { // touch a: b is now the oldest
		t.Fatal("expected a hit")
	}
	c.Compile(`SUM(3, 3)`) // evicts b
	if c.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", c.Len())
	}
	if hit, _ := c.Compile(`SUM(1, 1)`); hit != a {
		t.Error("most recently used entry was evicted")
	}
	if again, _ := c.Compile(`SUM(2, 2)`); again == b {
		t.Error("least recently used entry survived")
	}
}

func TestCacheWithoutCacheBypasses(t *testing.T) {
	c := NewCache(8)
	a, _ := c.Compile(`SUM(1, 2)`, WithoutCache())
	b, _ := c.Compile(`SUM(1, 2)`, WithoutCache())
	if a == b {
		t.Error("WithoutCache must compile every time")
	}
	if c.Len() != 0 {
		t.Errorf("WithoutCache stored %d entries", c.Len())
	}
	if _, err := c.Compile(`1 + 2`, WithoutCache()); err == nil {
		t.Error("WithoutCache must still report compile errors")
	}
	if c.Len() != 0 {
		t.Error("WithoutCache cached a failure")
	}
}

func TestCachePurge(t *testing.T) {
	c := NewCache(8)
	old, _ := c.Compile(`SUM(1, 2)`)
	c.Purge()
	if c.Len() != 0 {
		t.Fatalf("Len() after Purge = %d", c.Len())
	}
	fresh, _ := c.Compile(`SUM(1, 2)`)
	if fresh == old {
		t.Error("Purge kept the entry")
	}
	// A program handed out before the purge stays usable.
	if v, err := old.Eval(nil, nil); err != nil || v != 3.0 { //nolint:staticcheck // nil context is supported
		t.Errorf("old program: %v, %v", v, err)
	}
}

func TestCacheMinimumCapacity(t *testing.T) {
	c := NewCache(0)
	c.Compile(`SUM(1, 1)`)
	c.Compile(`SUM(2, 2)`)
	if c.Len() != 1 {
		t.Errorf("Len() = %d, want capacity clamped to 1", c.Len())
	}
}

func TestCacheShardedBoundsSize(t *testing.T) {
	c := NewCache(1024)
	if len(c.shards) != maxShards {
		t.Fatalf("expected %d shards, got %d", maxShards, len(c.shards))
	}
	for i := 0; i < 3000; i++ {
		c.Compile(fmt.Sprintf(`SUM(%d, 1)`, i))
	}
	if n := c.Len(); n > 1024 || n < 900 {
		t.Errorf("Len() = %d, want close to the capacity of 1024", n)
	}
}

func TestDefaultCache(t *testing.T) {
	c := DefaultCache()
	c.Purge()
	a, _ := Compile(`SUM(7, 7)`)
	b, _ := Compile(`SUM(7, 7)`)
	if a != b || c.Len() != 1 {
		t.Errorf("Compile is not cached by default (len %d)", c.Len())
	}
	if u, _ := Compile(`SUM(7, 7)`, WithoutCache()); u == a {
		t.Error("WithoutCache returned the cached program")
	}
	c.Purge()
}

func TestCacheConcurrentCompile(t *testing.T) {
	c := NewCache(256)
	var wg sync.WaitGroup
	for g := 0; g < 32; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 400; i++ {
				src := fmt.Sprintf(`SUM(%d, 1)`, (g+i)%300) // more distinct formulas than slots
				p, err := c.Compile(src)
				if err != nil {
					t.Error(err)
					return
				}
				v, err := p.Eval(nil, nil) //nolint:staticcheck // nil context is supported
				if err != nil || v != float64((g+i)%300+1) {
					t.Errorf("%s = %v, %v", src, v, err)
					return
				}
				if i%97 == 0 {
					c.Len()
				}
			}
		}(g)
	}
	wg.Wait()
	if c.Len() > 256 {
		t.Errorf("Len() = %d exceeds the capacity", c.Len())
	}
}
