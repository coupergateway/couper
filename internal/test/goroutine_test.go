package test

import (
	"runtime"
	"testing"
)

//go:noinline
func parkedAt(ch chan struct{}, first bool) {
	if first {
		<-ch
		return
	}
	<-ch
}

func TestNumGoroutines_SumsRecordsWithDifferentStacks(t *testing.T) {
	ch := make(chan struct{})
	defer close(ch)

	go parkedAt(ch, true)
	go parkedAt(ch, false)
	go parkedAt(ch, false)

	for i := 0; i < 100 && NumGoroutines("test.parkedAt") < 3; i++ {
		runtime.Gosched()
	}

	if n := NumGoroutines("test.parkedAt"); n != 3 {
		t.Errorf("expected 3 goroutines, got: %d", n)
	}
}
