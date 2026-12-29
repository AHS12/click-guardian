package logger

import (
	"fmt"
	"testing"
	"time"
)

func TestParseReadsKindAndRemovesEmoji(t *testing.T) {
	tests := []struct {
		msg  string
		kind Kind
		text string
	}{
		{"✅ ALLOWED: Left button press", Allowed, "Allowed: Left button press"},
		{"🛑 STRICT BLOCK: Left spurious UP (3ms after previous UP)", Blocked, "Blocked: Left spurious UP (3ms after previous UP)"},
		{"🚫 STRICT BLOCK: Right button", Blocked, "Blocked: Right button"},
		{"🛡️ DRAG FIX: Blocked bounce", Blocked, "Drag fix: Blocked bounce"},
		{"🛑 Mouse hook removed - protection stopped", Info, "Mouse hook removed - protection stopped"},
		{"⚠️ High privilege window detected", Warning, "High privilege window detected"},
		{"❌ Failed to start protection: x", Error, "Failed to start protection: x"},
		{"🖱️  Left button drag operation detected", Info, "Left button drag operation detected"},
		{"Click Guardian application started", Info, "Click Guardian application started"},
	}
	for _, tt := range tests {
		if kind, text := parse(tt.msg); kind != tt.kind || text != tt.text {
			t.Errorf("parse(%q) = %v, %q; want %v, %q", tt.msg, kind, text, tt.kind, tt.text)
		}
	}
}

func TestLoggerKeepsOnlyTheNewestEntries(t *testing.T) {
	l := NewLogger(3)
	for i := 1; i <= 5; i++ {
		l.add(fmt.Sprint("m", i), time.Now())
	}
	entries, version, ok := l.Since(0)
	if !ok || len(entries) != 3 || entries[0].Text != "m3" || entries[2].ID != 5 {
		t.Fatalf("got %+v", entries)
	}
	if _, _, ok := l.Since(version); ok {
		t.Error("reported a change when nothing changed")
	}
	l.Clear()
	if entries, _, ok := l.Since(version); !ok || len(entries) != 0 {
		t.Errorf("after Clear: %v, changed %v", entries, ok)
	}
}
