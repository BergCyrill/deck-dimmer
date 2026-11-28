#ifndef LOCKWATCH_DARWIN_H
#define LOCKWATCH_DARWIN_H

// Registers for lock/unlock notifications and runs the main run loop.
void lockwatch_run(void);

// Stops the main run loop, making lockwatch_run return.
void lockwatch_stop(void);

#endif
