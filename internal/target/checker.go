package target

import (
	"log"
	"runtime"

	"nook/internal/com"
	"nook/internal/win"
)

// Result is the state of a checked shortcut, with the key it was asked for with.
type Result[K comparable] struct {
	Key   K
	State State
}

type job[K comparable] struct {
	key    K
	path   string
	search bool
}

// Checker checks shortcuts on a background thread, one batch at a time, and posts a message to a window for every shortcut that is done; its methods belong to the thread of that window.
type Checker[K comparable] struct {
	hwnd    uintptr
	msg     uint32
	waiting []job[K]
	results chan Result[K]
	left    int // results the running batch still owes
}

// NewChecker returns a checker that posts msg to hwnd.
func NewChecker[K comparable](hwnd uintptr, msg uint32) *Checker[K] {
	return &Checker[K]{hwnd: hwnd, msg: msg}
}

// Add puts the shortcut file at path in line, a waiting key only once.
// search is passed to [Scan.Check]; a waiting key keeps it if either asked.
func (c *Checker[K]) Add(key K, path string, search bool) {
	for i := range c.waiting {
		if c.waiting[i].key == key {
			c.waiting[i].search = c.waiting[i].search || search
			return
		}
	}
	c.waiting = append(c.waiting, job[K]{key: key, path: path, search: search})
}

// Run starts a batch with every waiting shortcut, unless one runs.
func (c *Checker[K]) Run() {
	if c.left > 0 || len(c.waiting) == 0 {
		return
	}
	jobs := c.waiting
	c.waiting = nil
	c.left = len(jobs)
	c.results = make(chan Result[K], len(jobs))
	go check(jobs, c.results, c.hwnd, c.msg)
}

// Take returns every result that arrived since the last call; when the batch is done the next one starts.
func (c *Checker[K]) Take() []Result[K] {
	var got []Result[K]
	for c.left > 0 {
		select {
		case r := <-c.results:
			c.left--
			got = append(got, r)
		default:
			return got
		}
	}
	c.Run()
	return got
}

// check runs on its own thread with its own com apartment and ends after the batch; without com every shortcut counts as alive.
func check[K comparable](jobs []job[K], out chan<- Result[K], hwnd uintptr, msg uint32) {
	runtime.LockOSThread()
	// the thread ends with the goroutine, because it stays locked.
	err := com.Init()
	if err == nil {
		defer com.Uninit()
	} else {
		log.Printf("target checker: %v", err)
	}
	var s Scan
	for _, j := range jobs {
		r := Result[K]{Key: j.key}
		if err == nil {
			r.State = s.Check(j.path, j.search)
		}
		out <- r
		if e := win.PostMessage(hwnd, msg, 0, 0); e != nil {
			log.Printf("target checker: %v", e)
		}
	}
}
