package collections

import "testing"

func TestDoubleSet_ZeroValueAdd(t *testing.T) {
	var d DoubleSet[string, int] // nil map
	d.Add("a", 1)
	d.Add("a", 2)
	d.Add("b", 1)

	for _, p := range []struct {
		k string
		v int
	}{{"a", 1}, {"a", 2}, {"b", 1}} {
		if !d.Has(p.k, p.v) {
			t.Fatalf("expected (%q, %d) to be present", p.k, p.v)
		}
	}
	if d.Has("b", 2) || d.Has("c", 1) {
		t.Fatal("unexpected pair reported as present")
	}
}

func TestDoubleSet_AddIdempotent(t *testing.T) {
	var d DoubleSet[string, int]
	d.Add("a", 1)
	d.Add("a", 1)
	if got := len(d["a"]); got != 1 {
		t.Fatalf("expected 1 element for key a, got %d", got)
	}
}

func TestDoubleSet_HasOnNil(t *testing.T) {
	var d DoubleSet[string, int]
	if d.Has("a", 1) {
		t.Fatal("nil DoubleSet should not contain anything")
	}
}

func TestDoubleSet_Del(t *testing.T) {
	var d DoubleSet[string, int]
	d.Add("a", 1)
	d.Add("a", 2)

	d.Del("a", 1)
	if d.Has("a", 1) {
		t.Fatal("expected (a, 1) to be removed")
	}
	if !d.Has("a", 2) {
		t.Fatal("expected (a, 2) to remain")
	}

	d.Del("a", 2)
	if _, ok := d["a"]; ok {
		t.Fatal("expected key a to be removed once its set is empty")
	}

	// Deleting missing pairs, including on a nil DoubleSet, must not panic.
	d.Del("missing", 1)
	var empty DoubleSet[string, int]
	empty.Del("a", 1)
}
