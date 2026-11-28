// Package dimmer reacts to screen lock/unlock events by darkening the
// Stream Deck and restoring it afterwards.
//
// The Elgato Stream Deck app opens the deck exclusively, so nothing else can
// talk to it while the app runs. On lock the controller therefore quits the
// app, then sets the deck brightness to 0. On unlock it relaunches the app,
// which restores its own brightness and profiles.
package dimmer

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// App controls the Elgato Stream Deck application.
type App interface {
	// Running reports whether the app is currently running.
	Running(ctx context.Context) (bool, error)
	// Quit asks the app to quit and returns once it has exited.
	Quit(ctx context.Context) error
	// Launch starts the app.
	Launch(ctx context.Context) error
}

// Deck sets the brightness of the Stream Deck hardware.
type Deck interface {
	SetBrightness(percent int) error
}

// Controller turns lock/unlock events into app and deck actions.
// Its methods must not be called concurrently.
type Controller struct {
	App  App
	Deck Deck
	Log  *slog.Logger

	// RestoreBrightness is applied on unlock when the app was not running at
	// lock time (so there is no app to relaunch that would restore it).
	RestoreBrightness int

	// Attempts and RetryDelay control how often setting the brightness is
	// retried: right after the app quits, the deck may need a moment before
	// it can be opened.
	Attempts   int
	RetryDelay time.Duration

	quitApp bool // the app was running at lock and we quit it
	dimmed  bool // we set the brightness to 0
}

// Lock quits the app (if running) and darkens the deck.
func (c *Controller) Lock(ctx context.Context) {
	running, err := c.App.Running(ctx)
	if err != nil {
		c.Log.Error("checking whether the Stream Deck app is running", "err", err)
		return
	}
	if running {
		if err := c.App.Quit(ctx); err != nil {
			c.Log.Error("quitting the Stream Deck app", "err", err)
			return
		}
		c.quitApp = true
		c.Log.Info("quit the Stream Deck app")
	}

	if err := c.setBrightness(ctx, 0); err != nil {
		c.Log.Error("dimming the deck", "err", err)
		return
	}
	c.dimmed = true
	c.Log.Info("deck dimmed")
}

// Unlock relaunches the app if Lock quit it, otherwise restores the
// brightness Lock changed.
func (c *Controller) Unlock(ctx context.Context) {
	defer func() { c.dimmed = false }()

	if c.quitApp {
		if err := c.App.Launch(ctx); err != nil {
			c.Log.Error("relaunching the Stream Deck app", "err", err)
			return
		}
		c.quitApp = false
		c.Log.Info("relaunched the Stream Deck app")
		return
	}

	if c.dimmed {
		if err := c.setBrightness(ctx, c.RestoreBrightness); err != nil {
			c.Log.Error("restoring deck brightness", "err", err)
			return
		}
		c.Log.Info("deck brightness restored", "percent", c.RestoreBrightness)
	}
}

func (c *Controller) setBrightness(ctx context.Context, percent int) error {
	attempts := max(c.Attempts, 1)
	var errs []error
	for i := range attempts {
		err := c.Deck.SetBrightness(percent)
		if err == nil {
			return nil
		}
		errs = append(errs, err)
		if i == attempts-1 {
			break
		}
		select {
		case <-ctx.Done():
			return errors.Join(append(errs, ctx.Err())...)
		case <-time.After(c.RetryDelay):
		}
	}
	return fmt.Errorf("after %d attempts: %w", attempts, errors.Join(errs...))
}
