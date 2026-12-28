#include "hook_darwin.h"
#include <ApplicationServices/ApplicationServices.h>
#include "_cgo_export.h"

// Marks the releases that drag fix sends, so that they aren't filtered again.
static const int64_t sentByUs = 0x436c6b47;

static CFMachPortRef tap;
static CFRunLoopSourceRef source;
static CFRunLoopRef loop;

static CGEventRef onEvent(CGEventTapProxy proxy, CGEventType type, CGEventRef event, void *info) {
	if (type == kCGEventTapDisabledByTimeout || type == kCGEventTapDisabledByUserInput) {
		CGEventTapEnable(tap, true);
		return event;
	}
	if (CGEventGetIntegerValueField(event, kCGEventSourceUserData) == sentByUs) {
		return event;
	}
	if (type == kCGEventScrollWheel) {
		// Touchpads scroll continuously, and turning sideways gives 0 here
		int64_t turned = CGEventGetIntegerValueField(event, kCGScrollWheelEventDeltaAxis1);
		bool touchpad = CGEventGetIntegerValueField(event, kCGScrollWheelEventIsContinuous) != 0;
		return touchpad || turned == 0 || goWheelEvent(turned > 0) ? event : NULL;
	}
	bool down = type == kCGEventLeftMouseDown || type == kCGEventRightMouseDown || type == kCGEventOtherMouseDown;
	int button = (int)CGEventGetIntegerValueField(event, kCGMouseEventButtonNumber);
	return goMouseEvent(button, down) ? event : NULL;
}

int cgTapStart(bool wheel) {
	if (!AXIsProcessTrusted()) {
		return cgTapNoPermission;
	}
	CGEventMask mask = CGEventMaskBit(kCGEventLeftMouseDown) | CGEventMaskBit(kCGEventLeftMouseUp) |
		CGEventMaskBit(kCGEventRightMouseDown) | CGEventMaskBit(kCGEventRightMouseUp) |
		CGEventMaskBit(kCGEventOtherMouseDown) | CGEventMaskBit(kCGEventOtherMouseUp);
	if (wheel) {
		mask |= CGEventMaskBit(kCGEventScrollWheel);
	}
	tap = CGEventTapCreate(kCGHIDEventTap, kCGHeadInsertEventTap, kCGEventTapOptionDefault, mask, onEvent, NULL);
	if (tap == NULL) {
		return cgTapFailed;
	}
	source = CFMachPortCreateRunLoopSource(kCFAllocatorDefault, tap, 0);
	loop = CFRunLoopGetCurrent();
	CFRetain(loop);
	CFRunLoopAddSource(loop, source, kCFRunLoopCommonModes);
	CGEventTapEnable(tap, true);
	return cgTapOK;
}

void cgTapRun(void) {
	CFRunLoopRun();
	CGEventTapEnable(tap, false);
	CFRunLoopRemoveSource(loop, source, kCFRunLoopCommonModes);
	CFMachPortInvalidate(tap);
	CFRelease(source);
	CFRelease(tap);
	CFRelease(loop);
	tap = NULL;
}

void cgTapStop(void) {
	// Queued rather than a plain CFRunLoopStop, which is lost if the loop isn't running yet
	CFRunLoopPerformBlock(loop, kCFRunLoopCommonModes, ^{ CFRunLoopStop(CFRunLoopGetCurrent()); });
	CFRunLoopWakeUp(loop);
}

void cgAskPermission(void) {
	const void *keys[] = {kAXTrustedCheckOptionPrompt};
	const void *values[] = {kCFBooleanTrue};
	CFDictionaryRef options = CFDictionaryCreate(kCFAllocatorDefault, keys, values, 1,
		&kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
	AXIsProcessTrustedWithOptions(options);
	CFRelease(options);
}

void cgSendRelease(int button) {
	CGEventRef now = CGEventCreate(NULL);
	CGPoint pointer = CGEventGetLocation(now);
	CFRelease(now);
	CGEventType type = button == 0 ? kCGEventLeftMouseUp : button == 1 ? kCGEventRightMouseUp : kCGEventOtherMouseUp;
	CGEventRef event = CGEventCreateMouseEvent(NULL, type, pointer, (CGMouseButton)button);
	CGEventSetIntegerValueField(event, kCGMouseEventClickState, 1);
	CGEventSetIntegerValueField(event, kCGEventSourceUserData, sentByUs);
	CGEventPost(kCGHIDEventTap, event);
	CFRelease(event);
}
