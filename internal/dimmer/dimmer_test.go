package dimmer_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/BergCyrill/deck-dimmer/internal/dimmer"
)

type fakeApp struct {
	running   bool
	runErr    error
	quitErr   error
	launchErr error
	calls     []string
}

func (a *fakeApp) Running(context.Context) (bool, error) {
	a.calls = append(a.calls, "running")
	return a.running, a.runErr
}

func (a *fakeApp) Quit(context.Context) error {
	a.calls = append(a.calls, "quit")
	if a.quitErr == nil {
		a.running = false
	}
	return a.quitErr
}

func (a *fakeApp) Launch(context.Context) error {
	a.calls = append(a.calls, "launch")
	if a.launchErr == nil {
		a.running = true
	}
	return a.launchErr
}

type fakeDeck struct {
	failures int // fail this many calls before succeeding
	set      []int
}

func (d *fakeDeck) SetBrightness(p int) error {
	if d.failures > 0 {
		d.failures--
		return errors.New("device busy")
	}
	d.set = append(d.set, p)
	return nil
}

var _ = Describe("Controller", func() {
	var (
		app  *fakeApp
		deck *fakeDeck
		c    *dimmer.Controller
		ctx  context.Context
	)

	BeforeEach(func() {
		ctx = context.Background()
		app = &fakeApp{running: true}
		deck = &fakeDeck{}
		c = &dimmer.Controller{
			App:               app,
			Deck:              deck,
			Log:               slog.New(slog.NewTextHandler(io.Discard, nil)),
			RestoreBrightness: 50,
			Attempts:          3,
			RetryDelay:        time.Millisecond,
		}
	})

	Context("when the Stream Deck app is running at lock", func() {
		It("quits the app, then dims the deck", func() {
			c.Lock(ctx)
			Expect(app.calls).To(Equal([]string{"running", "quit"}))
			Expect(deck.set).To(Equal([]int{0}))
		})

		It("relaunches the app on unlock without touching the brightness", func() {
			c.Lock(ctx)
			c.Unlock(ctx)
			Expect(app.calls).To(Equal([]string{"running", "quit", "launch"}))
			Expect(deck.set).To(Equal([]int{0}))
		})

		It("still relaunches the app on unlock when dimming failed", func() {
			deck.failures = 10
			c.Lock(ctx)
			c.Unlock(ctx)
			Expect(app.calls).To(ContainElement("launch"))
		})

		It("retries the relaunch on the next unlock if it failed", func() {
			app.launchErr = errors.New("boom")
			c.Lock(ctx)
			c.Unlock(ctx)
			app.launchErr = nil
			c.Unlock(ctx)
			Expect(app.calls).To(Equal([]string{"running", "quit", "launch", "launch"}))
		})

		It("only relaunches once after a repeated lock event", func() {
			c.Lock(ctx)
			c.Lock(ctx)
			c.Unlock(ctx)
			c.Unlock(ctx)
			Expect(app.calls).To(Equal([]string{"running", "quit", "running", "launch"}))
			Expect(deck.set).To(Equal([]int{0, 0}))
		})
	})

	Context("when the app cannot be quit", func() {
		BeforeEach(func() { app.quitErr = errors.New("still running") })

		It("leaves the deck alone and does not relaunch on unlock", func() {
			c.Lock(ctx)
			c.Unlock(ctx)
			Expect(deck.set).To(BeEmpty())
			Expect(app.calls).NotTo(ContainElement("launch"))
		})
	})

	Context("when checking the app state fails", func() {
		BeforeEach(func() { app.runErr = errors.New("pgrep failed") })

		It("does nothing", func() {
			c.Lock(ctx)
			c.Unlock(ctx)
			Expect(deck.set).To(BeEmpty())
			Expect(app.calls).To(Equal([]string{"running"}))
		})
	})

	Context("when the app is not running at lock", func() {
		BeforeEach(func() { app.running = false })

		It("dims the deck and restores the configured brightness on unlock", func() {
			c.Lock(ctx)
			c.Unlock(ctx)
			Expect(app.calls).To(Equal([]string{"running"}))
			Expect(deck.set).To(Equal([]int{0, 50}))
		})

		It("does not restore anything if dimming failed", func() {
			deck.failures = 10
			c.Lock(ctx)
			c.Unlock(ctx)
			Expect(deck.set).To(BeEmpty())
		})
	})

	Context("when the deck is briefly unavailable after the app quits", func() {
		It("retries until it succeeds", func() {
			deck.failures = 2
			c.Lock(ctx)
			Expect(deck.set).To(Equal([]int{0}))
		})

		It("gives up after the configured number of attempts", func() {
			deck.failures = 3
			c.Lock(ctx)
			Expect(deck.set).To(BeEmpty())
			Expect(deck.failures).To(BeZero())
		})
	})

	It("stops retrying when the context is cancelled", func() {
		deck.failures = 10
		c.Attempts = 1000
		c.RetryDelay = time.Hour
		cctx, cancel := context.WithCancel(ctx)
		cancel()
		done := make(chan struct{})
		go func() { c.Lock(cctx); close(done) }()
		Eventually(done).Should(BeClosed())
	})
})
