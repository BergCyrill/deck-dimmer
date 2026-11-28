// Package deck talks to the Stream Deck hardware over USB HID.
package deck

const (
	// VendorID is Elgato's USB vendor ID.
	VendorID = 0x0fd9
	// ProductMK2 is the USB product ID of the Stream Deck MK.2.
	ProductMK2 = 0x0080

	brightnessReportID  = 0x03
	brightnessReportLen = 32
)

// BrightnessReport builds the HID feature report that sets the brightness of
// a Stream Deck MK.2 (and other second-generation decks using the same
// protocol). The first byte is the report ID. percent is clamped to 0..100.
func BrightnessReport(percent int) []byte {
	r := make([]byte, brightnessReportLen)
	r[0] = brightnessReportID
	r[1] = 0x08
	r[2] = byte(min(max(percent, 0), 100))
	return r
}
