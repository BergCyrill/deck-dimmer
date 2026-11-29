// Package elgato starts and stops the Elgato Stream Deck app.
package elgato

/*
#cgo LDFLAGS: -framework AppKit -framework Foundation
#include <stdlib.h>
int elgato_terminate(const char *bundleID);
*/
import "C"

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"
	"unsafe"
)

// Defaults for the Elgato Stream Deck app on macOS.
const (
	DefaultBundleID    = "com.elgato.StreamDeck"
	DefaultProcessName = "Stream Deck"
)

// App controls the Stream Deck app.
type App struct {
	BundleID    string
	ProcessName string
	// QuitTimeout is how long to wait for a graceful quit before sending
	// SIGTERM (and again after SIGTERM before giving up).
	QuitTimeout time.Duration
}

// Running reports whether a process named ProcessName exists.
func (a App) Running(ctx context.Context) (bool, error) {
	err := exec.CommandContext(ctx, "pgrep", "-x", a.ProcessName).Run()
	if err == nil {
		return true, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		return false, nil
	}
	return false, fmt.Errorf("pgrep: %w", err)
}

// Quit asks the app to quit like the Dock's "Quit" does, falls back to
// SIGTERM, and returns once the process is gone.
func (a App) Quit(ctx context.Context) error {
	id := C.CString(a.BundleID)
	defer C.free(unsafe.Pointer(id))
	C.elgato_terminate(id)
	if a.waitGone(ctx) {
		return nil
	}

	_ = exec.CommandContext(ctx, "pkill", "-TERM", "-x", a.ProcessName).Run()
	if a.waitGone(ctx) {
		return nil
	}
	return fmt.Errorf("%q still running after %s", a.ProcessName, 2*a.QuitTimeout)
}

// Launch starts the app in the background without activating it.
func (a App) Launch(ctx context.Context) error {
	if out, err := exec.CommandContext(ctx, "open", LaunchArgs(a.BundleID)...).CombinedOutput(); err != nil {
		return fmt.Errorf("open -b %s: %w: %s", a.BundleID, err, out)
	}
	return nil
}

// LaunchArgs returns the arguments for open(1) that start the app in the
// background. `open -g` alone is not enough: the Stream Deck app activates
// its own window shortly after start. The (undocumented) --runinbk flag,
// which the app uses when started at login, keeps it in the background.
func LaunchArgs(bundleID string) []string {
	return []string{"-g", "-b", bundleID, "--args", "--runinbk"}
}

func (a App) waitGone(ctx context.Context) bool {
	deadline := time.Now().Add(a.QuitTimeout)
	for time.Now().Before(deadline) {
		if running, err := a.Running(ctx); err == nil && !running {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(200 * time.Millisecond):
		}
	}
	return false
}
