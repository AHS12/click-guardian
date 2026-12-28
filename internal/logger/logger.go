// Package logger keeps the recent activity in memory for the window to show.
package logger

import (
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode"
)

// Kind says what an entry is about, so the window can colour it.
type Kind int

const (
	Info Kind = iota
	Allowed
	Blocked
	Warning
	Error
)

// Entry is one line of the activity log.
type Entry struct {
	ID   uint64 // rises by one with each entry
	Time time.Time
	Kind Kind
	Text string
}

// Logger collects messages from the application and the mouse hook. It never waits
// for the window: messages are dropped when they arrive faster than they are read.
type Logger struct {
	logChannel chan string
	maxEntries int
	once       sync.Once

	mu      sync.Mutex
	entries []Entry
	lastID  uint64
	version uint64
}

// NewLogger creates a logger that keeps the last maxEntries messages.
func NewLogger(maxEntries int) *Logger {
	if maxEntries <= 0 {
		maxEntries = 100
	}
	return &Logger{logChannel: make(chan string, 100), maxEntries: maxEntries}
}

// GetChannel returns the log channel for sending messages
func (l *Logger) GetChannel() chan string {
	return l.logChannel
}

// Start begins processing log messages
func (l *Logger) Start() {
	go func() {
		for msg := range l.logChannel {
			l.add(msg, time.Now())
		}
	}()
}

// Stop closes the log channel
func (l *Logger) Stop() {
	l.once.Do(func() {
		close(l.logChannel)
	})
}

// Clear forgets every entry.
func (l *Logger) Clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = nil
	l.version++
}

// Log sends a message to the log
func (l *Logger) Log(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	select {
	case l.logChannel <- msg:
	default:
		// Channel is full, drop the message
	}
}

// Since returns a copy of the entries and their version, or ok = false when nothing
// has changed since the version given.
func (l *Logger) Since(version uint64) (entries []Entry, current uint64, ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if version == l.version {
		return nil, version, false
	}
	return append([]Entry(nil), l.entries...), l.version, true
}

func (l *Logger) add(msg string, now time.Time) {
	kind, text := parse(msg)
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lastID++
	l.version++
	l.entries = append(l.entries, Entry{ID: l.lastID, Time: now, Kind: kind, Text: text})
	if extra := len(l.entries) - l.maxEntries; extra > 0 {
		l.entries = append([]Entry(nil), l.entries[extra:]...)
	}
}

// parse reads the kind from the markers the hook and application put in a message,
// and returns the message without its emoji.
func parse(msg string) (Kind, string) {
	text := strings.TrimLeftFunc(msg, func(r rune) bool { return r > unicode.MaxASCII || unicode.IsSpace(r) })
	switch {
	case strings.HasPrefix(text, "STRICT BLOCK: "):
		return Blocked, "Blocked: " + strings.TrimPrefix(text, "STRICT BLOCK: ")
	case strings.HasPrefix(text, "DRAG FIX: "):
		return Blocked, "Drag fix: " + strings.TrimPrefix(text, "DRAG FIX: ")
	case strings.HasPrefix(text, "ALLOWED: "):
		return Allowed, "Allowed: " + strings.TrimPrefix(text, "ALLOWED: ")
	case strings.HasPrefix(msg, "❌"):
		return Error, text
	case strings.HasPrefix(msg, "⚠"):
		return Warning, text
	}
	return Info, text
}
