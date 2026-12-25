package main

import (
	"global-clock/clock"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestCoalesceAppliesLatestInOrder(t *testing.T) {
	var mu sync.Mutex
	var got []int
	done := make(chan struct{})
	apply := coalesce(func(v int) {
		mu.Lock()
		got = append(got, v)
		mu.Unlock()
		if v == 199 {
			close(done)
		}
	})
	for i := range 100 {
		apply(i)
	}
	apply(199)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("coalesce did not apply the final value")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(got) == 0 || got[len(got)-1] != 199 {
		t.Fatalf("coalesce applied %v, want the final value 199", got)
	}
	for i := 1; i < len(got); i++ {
		if got[i] <= got[i-1] {
			t.Fatalf("coalesce applied values out of order: %v", got)
		}
	}
}

func TestDataDirOverride(t *testing.T) {
	if dir, err := dataDirOverride(""); err != nil || dir != "" {
		t.Fatalf("empty env: dir=%q err=%v", dir, err)
	}

	base := t.TempDir()
	want := filepath.Join(base, "isolated")
	dir, err := dataDirOverride(want)
	if err != nil {
		t.Fatalf("absolute dir: %v", err)
	}
	if dir != want {
		t.Fatalf("absolute dir: got %q, want %q", dir, want)
	}
	if fi, err := os.Stat(want); err != nil || !fi.IsDir() {
		t.Fatalf("directory %q was not created", want)
	}

	t.Chdir(base)
	dir, err = dataDirOverride("leaf")
	if err != nil {
		t.Fatalf("relative dir: %v", err)
	}
	if dir != filepath.Join(base, "leaf") {
		t.Fatalf("relative dir: got %q, want %q", dir, filepath.Join(base, "leaf"))
	}
}

func TestFixedTimeRendersTheSameInstantEveryRun(t *testing.T) {
	want := time.Date(2026, 1, 15, 2, 30, 0, 0, clock.Places[0].Zone)
	got, err := fixedTime("02:30:00", clock.Places[0])
	if err != nil {
		t.Fatalf("fixedTime: %v", err)
	}
	if !got.Equal(want) {
		t.Fatalf("fixedTime(\"02:30:00\") = %s, want the anchored instant %s", got, want)
	}
	again, _ := fixedTime("02:30:00", clock.Places[0])
	if !got.Equal(again) {
		t.Fatalf("fixedTime is not stable across calls: %s then %s", got, again)
	}
	if _, err := fixedTime("not-a-time", clock.Places[0]); err == nil {
		t.Fatal("fixedTime accepted a bogus wall time")
	}
}
