// Command deck-dimmer darkens an Elgato Stream Deck while the Mac is locked.
//
// It is meant to run as a launchd user agent. See README.md.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/BergCyrill/deck-dimmer/internal/deck"
	"github.com/BergCyrill/deck-dimmer/internal/dimmer"
	"github.com/BergCyrill/deck-dimmer/internal/elgato"
	"github.com/BergCyrill/deck-dimmer/internal/lockwatch"
)

// The CoreFoundation run loop that delivers lock notifications must run on
// the main OS thread.
func init() { runtime.LockOSThread() }

func main() {
	productID := flag.Int("product-id", deck.ProductMK2, "USB product ID of the Stream Deck")
	restore := flag.Int("restore-brightness", 50, "brightness (%) to restore on unlock if the Stream Deck app was not running at lock")
	bundleID := flag.String("bundle-id", elgato.DefaultBundleID, "bundle ID of the Stream Deck app")
	process := flag.String("process-name", elgato.DefaultProcessName, "process name of the Stream Deck app")
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))

	ctrl := &dimmer.Controller{
		App: elgato.App{
			BundleID:    *bundleID,
			ProcessName: *process,
			QuitTimeout: 10 * time.Second,
		},
		Deck:              deck.HID{VendorID: deck.VendorID, ProductID: *productID},
		Log:               log,
		RestoreBrightness: *restore,
		Attempts:          10,
		RetryDelay:        300 * time.Millisecond,
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	events := make(chan lockwatch.Event, 16)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case ev := <-events:
				log.Info("screen event", "event", ev)
				if ev == lockwatch.Locked {
					ctrl.Lock(ctx)
				} else {
					ctrl.Unlock(ctx)
				}
			}
		}
	}()

	go func() {
		<-done
		lockwatch.Stop()
	}()

	log.Info("waiting for screen lock events", "product_id", *productID)
	lockwatch.Run(events)
	log.Info("shutting down")
}
