package pokecache

import (
	"bytes"
	"testing"
	"time"
)

func TestCache(t *testing.T) {
	basicTestInterval := 1 * time.Second
	cachetest := NewCache(basicTestInterval)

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

func TestCacheFresh(t *testing.T) {
	FreshEntryInterval := 2 * time.Second
	cachetestFresh := NewCache(FreshEntryInterval)
	cachetestFresh.Add("a", []byte("one"))
	val, ok := cachetestFresh.Get("a")
	if !ok || bytes.Equal(val, []byte("one")) != true {
		t.Errorf("expected 'true', got %v (ok=%v)", val, ok)
	}
}

func TestCacheOld(t *testing.T) {
	OldEntryInterval := 50 * time.Millisecond
	cachetestOld := NewCache(OldEntryInterval)
	cachetestOld.Add("a", []byte("one"))
	time.Sleep(OldEntryInterval * 5)
	val, ok := cachetestOld.Get("a")
	if ok != false || val != nil {
		t.Errorf("expected 'false', got %v (ok=%v)", val, ok)
	}
}
