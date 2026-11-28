#include "lockwatch_darwin.h"

#include <CoreFoundation/CoreFoundation.h>

#include "_cgo_export.h"

static const CFStringRef kLocked = CFSTR("com.apple.screenIsLocked");
static const CFStringRef kUnlocked = CFSTR("com.apple.screenIsUnlocked");

static void on_notification(CFNotificationCenterRef center, void *observer,
                            CFNotificationName name, const void *object,
                            CFDictionaryRef info) {
    goLockEvent(CFStringCompare(name, kLocked, 0) == kCFCompareEqualTo ? 1 : 0);
}

void lockwatch_run(void) {
    CFNotificationCenterRef center = CFNotificationCenterGetDistributedCenter();
    CFNotificationCenterAddObserver(center, NULL, on_notification, kLocked, NULL,
                                    CFNotificationSuspensionBehaviorDeliverImmediately);
    CFNotificationCenterAddObserver(center, NULL, on_notification, kUnlocked, NULL,
                                    CFNotificationSuspensionBehaviorDeliverImmediately);
    CFRunLoopRun();
}

void lockwatch_stop(void) {
    CFRunLoopStop(CFRunLoopGetMain());
}
