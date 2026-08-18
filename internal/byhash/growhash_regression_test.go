package byhash

import "testing"

// TestGrowHashNoAliasRegression guards against the write-through bug fixed in
// GrowHash: when dst still has spare capacity, append would reuse its backing
// array and the returned slice would alias the caller's digest buffer. Writes
// to the grown slice must never corrupt the original buffer.
func TestGrowHashNoAliasRegression(t *testing.T) {
	// dst has len 3 but cap 8: lots of spare capacity that triggers the old bug.
	dst := make([]byte, 3, 8)
	copy(dst, []byte("abc"))

	got := GrowHash(dst, 'Z')
	if len(got) != len(dst)+1 {
		t.Fatalf("len(got)=%d, want %d", len(got), len(dst)+1)
	}
	if got[len(dst)] != 'Z' {
		t.Fatalf("tail byte=%q, want 'Z'", got[len(dst)])
	}

	// Mutating the returned slice must not touch the digest buffer.
	got[0] = 'X'
	got[1] = 'Y'
	if dst[0] != 'a' || dst[1] != 'b' {
		t.Fatalf("GrowHash aliased dst; dst=%q", dst)
	}
	// dst length is unchanged too.
	if len(dst) != 3 {
		t.Fatalf("GrowHash mutated dst length; len=%d", len(dst))
	}
}

// TestGrowHashFullCapNoAlias covers the zero-spare-capacity path: even though
// append would have to reallocate here, the contract (independence of the
// returned slice) must still hold and must be implemented explicitly.
func TestGrowHashFullCapNoAlias(t *testing.T) {
	dst := []byte("ab") // len==cap==2, no spare capacity
	got := GrowHash(dst, 'c')
	if string(got) != "abc" {
		t.Fatalf("got=%q, want \"abc\"", got)
	}
	got[0] = 'Z'
	if dst[0] != 'a' {
		t.Fatalf("full-cap path also aliased dst; dst=%q", dst)
	}
}

// TestGrowHashEmptyDst covers the empty-input edge case.
func TestGrowHashEmptyDst(t *testing.T) {
	var dst []byte
	got := GrowHash(dst, 'Q')
	if len(got) != 1 || got[0] != 'Q' {
		t.Fatalf("got=%q, want [Q]", got)
	}
	if len(dst) != 0 {
		t.Fatalf("empty dst length changed; len=%d", len(dst))
	}
}
