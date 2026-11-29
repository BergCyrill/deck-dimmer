package elgato_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/BergCyrill/deck-dimmer/internal/elgato"
)

var _ = Describe("LaunchArgs", func() {
	It("opens the app without activating it and asks it to stay in the background", func() {
		Expect(elgato.LaunchArgs("com.elgato.StreamDeck")).To(Equal([]string{
			"-g", "-b", "com.elgato.StreamDeck", "--args", "--runinbk",
		}))
	})
})
