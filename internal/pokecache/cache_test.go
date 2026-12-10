package pokecache

import (
	"bytes"
	"testing"
)

func TestCache(t *testing.T) {
	cachetest := NewCache()

	cachetest.Add("a", []byte("one"))
	cachetest.Add("b", []byte("two"))

	val, ok := cachetest.Get("a")
	if !ok || bytes.Equal(val, []byte("one")) != true {
		t.Errorf("expected 'one', got %v (ok=%v)", val, ok)
	}

	val1, ok := cachetest.Get("b")
	if !ok || bytes.Equal(val1, []byte("two")) != true {
		t.Errorf("expected 'one', got %v (ok=%v)", val1, ok)
	}

	val2, ok := cachetest.Get("c")
	if ok != false || val2 != nil {
		t.Errorf("expected 'false' and 'nil', got %v (ok=%v)", val2, ok)
	}

	cachetest.Add("a", []byte("three"))
	val3, ok := cachetest.Get("a")
	if !ok || bytes.Equal(val3, []byte("three")) != true {
		t.Errorf("expected 'three', got %v (ok=%v)", val3, ok)
	}
}
