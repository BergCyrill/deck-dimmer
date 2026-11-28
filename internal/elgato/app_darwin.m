#import <AppKit/AppKit.h>

// Asks every running instance of bundleID to quit normally. Returns the
// number of instances asked.
int elgato_terminate(const char *bundleID) {
    @autoreleasepool {
        NSString *bid = [NSString stringWithUTF8String:bundleID];
        NSArray<NSRunningApplication *> *apps =
            [NSRunningApplication runningApplicationsWithBundleIdentifier:bid];
        for (NSRunningApplication *app in apps) {
            [app terminate];
        }
        return (int)apps.count;
    }
}
