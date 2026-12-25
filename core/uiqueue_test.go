package hfd

import (
	"slices"
	"sync"
	"testing"
)

// fakeLoop stands in for the GTK main loop: it counts pending wake-ups.
type fakeLoop struct {
	mu      sync.Mutex
	pending int
}

func (l *fakeLoop) queue() *uiQueue {
	return &uiQueue{schedule: func() {
		l.mu.Lock()
		l.pending++
		l.mu.Unlock()
	}}
}

// step dispatches one wake-up, reporting false when there is none.
func (l *fakeLoop) step(q *uiQueue) bool {
	l.mu.Lock()
	if l.pending == 0 {
		l.mu.Unlock()
		return false
	}
	l.pending--
	l.mu.Unlock()
	q.runNext()
	return true
}

func TestUIQueuePostNeverBlocksAndKeepsOrder(t *testing.T) {
	var l fakeLoop
	q := l.queue()
	var got, want []int
	for i := range 10000 { // nothing is draining yet
		q.post(func() { got = append(got, i) })
		want = append(want, i)
	}
	if l.pending != 1 {
		t.Fatalf("pending wake-ups = %d, want 1", l.pending)
	}
	for l.step(q) {
	}
	if !slices.Equal(got, want) {
		t.Fatalf("ran %d tasks out of order or incompletely", len(got))
	}
}

func TestUIQueueNestedLoop(t *testing.T) {
	var l fakeLoop
	q := l.queue()
	var got []string
	q.post(func() { // like a modal dialog: runs the loop from inside a task
		got = append(got, "dialog opened")
		q.post(func() { got = append(got, "posted while open") })
		for l.step(q) {
		}
		got = append(got, "dialog closed")
	})
	q.post(func() { got = append(got, "already queued") })
	for l.step(q) {
	}
	want := []string{"dialog opened", "already queued", "posted while open", "dialog closed"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestUIQueueConcurrentPost(t *testing.T) {
	var l fakeLoop
	q := l.queue()
	ran := 0 // only the "UI thread" (this goroutine) touches it
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			for range 200 {
				q.post(func() { ran++ })
			}
		})
	}
	finished := make(chan struct{})
	go func() { wg.Wait(); close(finished) }()
	for done := false; !done; {
		select {
		case <-finished:
			done = true
		default:
		}
		for l.step(q) {
		}
	}
	if ran != 50*200 {
		t.Fatalf("ran %d tasks, want %d", ran, 50*200)
	}
}
