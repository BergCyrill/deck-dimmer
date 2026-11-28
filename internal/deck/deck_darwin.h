#ifndef DECK_DARWIN_H
#define DECK_DARWIN_H

#include <stdint.h>

// Returned when no matching device is connected.
#define DECK_NOT_FOUND 0xdeadbeef

// Sends a feature report (first byte = report ID) to every connected HID
// device matching vendor/product. Returns 0 (kIOReturnSuccess), DECK_NOT_FOUND
// or the first IOReturn error.
int deck_set_feature_report(int vendor, int product, const uint8_t *report, long len);

#endif
