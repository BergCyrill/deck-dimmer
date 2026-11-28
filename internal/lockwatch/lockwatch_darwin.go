// Package lockwatch delivers macOS screen lock/unlock events.
package lockwatch

/*
#cgo LDFLAGS: -framework CoreFoundation
#include "lockwatch_darwin.h"
*/
import "C"

import "sync"

// Event is a screen lock state change.
type Event int

const (
	// Locked is sent when the screen gets locked.
	Locked Event = iota
	// Unlocked is sent when the screen gets unlocked.
	Unlocked
)

func (e Event) String() string {
	if e == Locked {
		return "locked"
	}
	return "unlocked"
}

var (
	mu     sync.Mutex
	events chan<- Event
)

//export goLockEvent
func goLockEvent(locked C.int) {
	mu.Lock()
	ch := events
	mu.Unlock()
	if ch == nil {
		return
	}
	if locked != 0 {
		ch <- Locked
	} else {
		ch <- Unlocked
	}
}

// Run subscribes to the system's com.apple.screenIsLocked and
// com.apple.screenIsUnlocked notifications, sends them to ch and blocks
// running the main CoreFoundation run loop until Stop is called.
//
// It must be called from the main OS thread (call runtime.LockOSThread in
// the main package's init). Sends to ch block the run loop, so the receiver
// should keep up.
func Run(ch chan<- Event) {
	mu.Lock()
	events = ch
	mu.Unlock()
	C.lockwatch_run()
}

// Stop makes Run return. It is safe to call from any goroutine.
func Stop() {
	C.lockwatch_stop()
}
