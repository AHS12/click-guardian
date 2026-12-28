#pragma once

#include <CoreGraphics/CoreGraphics.h>
#include <stdbool.h>

// What cgTapStart reports.
enum { cgTapOK = 0, cgTapNoPermission = 1, cgTapFailed = 2 };

int cgTapStart(bool wheel);  // installs the tap on the calling thread
void cgTapRun(void);         // handles events until cgTapStop
void cgTapStop(void);        // may be called from any thread
void cgAskPermission(void);  // shows the system's own request
void cgSendRelease(int button);
