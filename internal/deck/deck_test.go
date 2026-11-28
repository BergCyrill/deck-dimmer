package deck_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/BergCyrill/deck-dimmer/internal/deck"
)

var _ = Describe("BrightnessReport", func() {
	It("is a 32-byte feature report with ID 0x03 and command 0x08", func() {
		r := deck.BrightnessReport(50)
		Expect(r).To(HaveLen(32))
		Expect(r[:3]).To(Equal([]byte{0x03, 0x08, 50}))
		Expect(r[3:]).To(Equal(make([]byte, 29)))
	})

	DescribeTable("clamps the percentage",
		func(in int, want byte) { Expect(deck.BrightnessReport(in)[2]).To(Equal(want)) },
		Entry("below 0", -5, byte(0)),
		Entry("0", 0, byte(0)),
		Entry("100", 100, byte(100)),
		Entry("above 100", 250, byte(100)),
	)
})
