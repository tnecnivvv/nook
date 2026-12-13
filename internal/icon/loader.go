package icon

import (
	"log"
	"runtime"

	"nook/internal/com"
	"nook/internal/win"
)

// Result is a loaded icon or the error, with the key it was asked for with.
type Result[K any] struct {
	Key K
	Img *Image
	Err error
}

type job[K any] struct {
	key  K
	path string
	size int
}

// Loader loads icons on a background thread, one batch at a time, and posts a message to a window for every icon that is ready; its methods belong to the thread of that window.
type Loader[K any] struct {
	hwnd    uintptr
	msg     uint32
	waiting []job[K]
	results chan Result[K]
	left    int // results the running batch still owes
}

// NewLoader returns a loader that posts msg to hwnd.
func NewLoader[K any](hwnd uintptr, msg uint32) *Loader[K] {
	return &Loader[K]{hwnd: hwnd, msg: msg}
}

// Add puts the icon of path at size pixels in line; Run starts loading.
func (l *Loader[K]) Add(key K, path string, size int) {
	l.waiting = append(l.waiting, job[K]{key: key, path: path, size: size})
}

// Run starts a batch with every waiting icon, unless one runs.
func (l *Loader[K]) Run() {
	if l.left > 0 || len(l.waiting) == 0 {
		return
	}
	jobs := l.waiting
	l.waiting = nil
	l.left = len(jobs)
	l.results = make(chan Result[K], len(jobs))
	go load(jobs, l.results, l.hwnd, l.msg)
}

// Take returns every icon that arrived since the last call; when the batch is done the next one starts.
func (l *Loader[K]) Take() []Result[K] {
	var got []Result[K]
	for l.left > 0 {
		select {
		case r := <-l.results:
			l.left--
			got = append(got, r)
		default:
			return got
		}
	}
	l.Run()
	return got
}

// load runs on its own thread with its own com apartment and ends after the batch.
func load[K any](jobs []job[K], out chan<- Result[K], hwnd uintptr, msg uint32) {
	runtime.LockOSThread()
	// the thread ends with the goroutine, because it stays locked.
	err := com.Init()
	if err == nil {
		defer com.Uninit()
	}
	for _, j := range jobs {
		r := Result[K]{Key: j.key, Err: err}
		if err == nil {
			r.Img, r.Err = Load(j.path, j.size)
		}
		out <- r
		if e := win.PostMessage(hwnd, msg, 0, 0); e != nil {
			log.Printf("icon loader: %v", e)
		}
	}
}
