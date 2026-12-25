package hfd

import "sync"

// uiQueue hands work from any goroutine to the UI thread.
//
// post never blocks. This matters because the UI thread is the only consumer:
// if a producer could wait for room while the UI thread waited on that producer,
// the app would freeze for good.
//
// Each scheduled callback runs one task, and schedules the next one before
// running it. So tasks start in FIFO order, native events get a turn in between,
// and a task that runs a nested main loop (a modal dialog) does not stall the
// tasks behind it.
type uiQueue struct {
	mu        sync.Mutex
	tasks     []func()
	scheduled bool
	// schedule asks the UI loop to call runNext once. It must not block.
	schedule func()
}

func (q *uiQueue) post(task func()) {
	q.mu.Lock()
	q.tasks = append(q.tasks, task)
	wake := !q.scheduled
	q.scheduled = true
	q.mu.Unlock()
	if wake {
		q.schedule()
	}
}

// runNext runs the oldest task. Call it only on the UI thread.
func (q *uiQueue) runNext() {
	q.mu.Lock()
	if len(q.tasks) == 0 {
		q.scheduled = false
		q.mu.Unlock()
		return
	}
	task := q.tasks[0]
	q.tasks[0] = nil // let the closure be collected
	q.tasks = q.tasks[1:]
	more := len(q.tasks) > 0
	q.scheduled = more
	q.mu.Unlock()

	if more {
		q.schedule()
	}
	task()
}
