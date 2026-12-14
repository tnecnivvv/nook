package target

import (
	"log"
	"runtime"
	"slices"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"nook/internal/win"
)

// uninstallList is a registry key with one subkey for every installed program.
type uninstallList struct {
	root registry.Key
	path string
}

// uninstallLists are the lists for 64 bit programs, 32 bit programs and programs installed only for this user; steam keeps its games there too.
var uninstallLists = []uninstallList{
	{registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`},
	{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`},
	{registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Uninstall`},
}

// Watcher posts a message to a window for every change in the lists of installed programs.
type Watcher struct {
	stop windows.Handle // event that ends the thread
	done chan struct{}
}

// Watch starts a thread that sleeps until a program is installed, updated or uninstalled and then posts msg to hwnd, many times in a row for one program.
func Watch(hwnd uintptr, msg uint32) (*Watcher, error) {
	stop, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return nil, err
	}
	w := &Watcher{stop: stop, done: make(chan struct{})}
	go w.run(hwnd, msg)
	return w, nil
}

// Close ends the thread and waits for it; it does nothing on a nil watcher.
func (w *Watcher) Close() {
	if w == nil {
		return
	}
	if err := windows.SetEvent(w.stop); err != nil {
		log.Printf("uninstall watcher: %v", err)
		return
	}
	<-w.done
	_ = windows.CloseHandle(w.stop)
}

// run watches every list that can be opened.
// Note: a list that does not exist when nook starts is not watched until the next start.
func (w *Watcher) run(hwnd uintptr, msg uint32) {
	defer close(w.done)
	// windows drops a registration when its thread ends, so all of them stay on this one.
	runtime.LockOSThread()
	var keys []registry.Key
	// the stop event comes first, so the event of keys[i] is events[i+1].
	events := []windows.Handle{w.stop}
	defer func() {
		for i, k := range keys {
			_ = k.Close()
			_ = windows.CloseHandle(events[i+1])
		}
	}()
	for _, l := range uninstallLists {
		k, event, err := l.open()
		if err != nil {
			log.Printf("uninstall watcher %s: %v", l.path, err)
			continue
		}
		keys = append(keys, k)
		events = append(events, event)
	}
	for {
		n, err := windows.WaitForMultipleObjects(events, false, windows.INFINITE)
		if err != nil {
			log.Printf("uninstall watcher: %v", err)
			return
		}
		if n == windows.WAIT_OBJECT_0 {
			return
		}
		i := int(n-windows.WAIT_OBJECT_0) - 1
		// a registration reports one change only, and renewing it before the message keeps a change in between from getting lost.
		if err := register(keys[i], events[i+1]); err != nil {
			log.Printf("uninstall watcher: %v", err)
			_ = keys[i].Close()
			_ = windows.CloseHandle(events[i+1])
			keys = slices.Delete(keys, i, i+1)
			events = slices.Delete(events, i+1, i+2)
		}
		if err := win.PostMessage(hwnd, msg, 0, 0); err != nil {
			log.Printf("uninstall watcher: %v", err)
		}
	}
}

// open opens the list and returns it with an event that is set on its next change.
func (l uninstallList) open() (registry.Key, windows.Handle, error) {
	k, err := registry.OpenKey(l.root, l.path, registry.NOTIFY)
	if err != nil {
		return 0, 0, err
	}
	event, err := windows.CreateEvent(nil, 0, 0, nil)
	if err != nil {
		_ = k.Close()
		return 0, 0, err
	}
	if err := register(k, event); err != nil {
		_ = k.Close()
		_ = windows.CloseHandle(event)
		return 0, 0, err
	}
	return k, event, nil
}

// register sets event once on the next subkey or value that is added, changed or deleted anywhere below k.
func register(k registry.Key, event windows.Handle) error {
	return windows.RegNotifyChangeKeyValue(windows.Handle(k), true, windows.REG_NOTIFY_CHANGE_NAME|windows.REG_NOTIFY_CHANGE_LAST_SET, event, true)
}
