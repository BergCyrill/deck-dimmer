package deck

/*
#cgo LDFLAGS: -framework IOKit -framework CoreFoundation
#include "deck_darwin.h"
*/
import "C"

import (
	"fmt"
	"unsafe"
)

// HID is a Stream Deck reached through IOKit. Each call opens the device,
// sends one report and closes it again, so the deck is never held longer
// than necessary.
type HID struct {
	VendorID  int
	ProductID int
}

// SetBrightness sets the deck brightness in percent (0..100).
func (h HID) SetBrightness(percent int) error {
	r := BrightnessReport(percent)
	ret := C.deck_set_feature_report(C.int(h.VendorID), C.int(h.ProductID),
		(*C.uint8_t)(unsafe.Pointer(&r[0])), C.long(len(r)))
	switch uint32(ret) {
	case 0:
		return nil
	case C.DECK_NOT_FOUND:
		return fmt.Errorf("no Stream Deck with product ID 0x%04x found", h.ProductID)
	case 0xe00002c5: // kIOReturnExclusiveAccess
		return fmt.Errorf("deck is held exclusively by another process (is the Stream Deck app running?)")
	default:
		return fmt.Errorf("IOKit error 0x%08x", uint32(ret))
	}
}
