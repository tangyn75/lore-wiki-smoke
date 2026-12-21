package cache

import "testing"

func TestLRUEviction(t *testing.T) {
	l := NewLRU(2)
	l.Set("a", "1")
	l.Set("b", "2")
	l.Get("a")
	l.Set("c", "3")
	if _, ok := l.Get("b"); ok {
		t.Fatal("b 应被淘汰")
	}
	if v, _ := l.Get("a"); v != "1" {
		t.Fatal("a 应保留")
	}
}
