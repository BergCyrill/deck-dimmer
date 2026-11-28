#include "deck_darwin.h"

#include <stdlib.h>

#include <CoreFoundation/CoreFoundation.h>
#include <IOKit/hid/IOHIDManager.h>

static void set_int(CFMutableDictionaryRef d, CFStringRef key, int v) {
    CFNumberRef n = CFNumberCreate(kCFAllocatorDefault, kCFNumberIntType, &v);
    CFDictionarySetValue(d, key, n);
    CFRelease(n);
}

int deck_set_feature_report(int vendor, int product, const uint8_t *report, long len) {
    IOHIDManagerRef mgr = IOHIDManagerCreate(kCFAllocatorDefault, kIOHIDOptionsTypeNone);
    CFMutableDictionaryRef match = CFDictionaryCreateMutable(kCFAllocatorDefault, 2,
        &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
    set_int(match, CFSTR(kIOHIDVendorIDKey), vendor);
    set_int(match, CFSTR(kIOHIDProductIDKey), product);
    IOHIDManagerSetDeviceMatching(mgr, match);
    CFRelease(match);

    int result = DECK_NOT_FOUND;
    CFSetRef set = IOHIDManagerCopyDevices(mgr);
    if (set != NULL) {
        CFIndex n = CFSetGetCount(set);
        if (n > 0) {
            const void **devs = malloc(sizeof(void *) * n);
            CFSetGetValues(set, devs);
            result = kIOReturnSuccess;
            for (CFIndex i = 0; i < n; i++) {
                IOHIDDeviceRef dev = (IOHIDDeviceRef)devs[i];
                IOReturn r = IOHIDDeviceOpen(dev, kIOHIDOptionsTypeNone);
                if (r == kIOReturnSuccess) {
                    r = IOHIDDeviceSetReport(dev, kIOHIDReportTypeFeature, report[0], report, len);
                    IOHIDDeviceClose(dev, kIOHIDOptionsTypeNone);
                }
                if (r != kIOReturnSuccess && result == kIOReturnSuccess) {
                    result = r;
                }
            }
            free(devs);
        }
        CFRelease(set);
    }
    CFRelease(mgr);
    return result;
}
