package closestmatch

import "testing"

func TestTiedMatches(t *testing.T) {
	cm := New([]string{"com-c", "com-a", "com-b"}, []int{3})
	for i := 0; i < 50; i++ {
		if got := cm.ClosestN("com", 2); len(got) != 2 || got[0] != "com-a" || got[1] != "com-b" {
			t.Fatalf("ClosestN returned %v, want [com-a com-b]", got)
		}
		if got := cm.Closest("com"); got != "com-a" {
			t.Fatalf("Closest returned %q, want com-a", got)
		}
	}
}

func TestHigherScorePrecedesAlphabeticalOrder(t *testing.T) {
	got := rankByWordCount(map[string]int{"a": 1, "b": 2})
	if got[0].Key != "b" {
		t.Errorf("highest ranked match = %q, want b", got[0].Key)
	}
}
