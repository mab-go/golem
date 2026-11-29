package main

import (
	"fmt"
	"maps"
	"os"
	"time"

	"github.com/mab-go/logging"
)

// LogEntry is the structured payload sent to a TUILogSink.
type LogEntry struct {
	Time    time.Time
	Level   logging.Level
	Event   string
	Message string
	Fields  logging.Fields
}

// TUILogSink is a callback that receives structured log entries.
// It must be safe for concurrent calls.
type TUILogSink func(LogEntry)

// tuiLogger is a logging.Logger that hands each entry to a sink instead of
// writing text, so the TUI can render it in the log pane.
type tuiLogger struct {
	sink     TUILogSink
	minLevel logging.Level
	fields   logging.Fields
}

// NewTUILogger returns a Logger that sends every entry at minLevel or above to
// sink. The sink is called synchronously from the logging goroutine; it should
// be non-blocking (e.g. tea.Program.Send).
func NewTUILogger(minLevel logging.Level, sink TUILogSink) logging.Logger {
	return &tuiLogger{
		sink:     sink,
		minLevel: minLevel,
		fields:   make(logging.Fields),
	}
}

var _ logging.Logger = (*tuiLogger)(nil)

func (log *tuiLogger) Debug(args ...any) { log.emit(logging.DebugLevel, args) }
func (log *tuiLogger) Info(args ...any)  { log.emit(logging.InfoLevel, args) }
func (log *tuiLogger) Warn(args ...any)  { log.emit(logging.WarnLevel, args) }
func (log *tuiLogger) Error(args ...any) { log.emit(logging.ErrorLevel, args) }

func (log *tuiLogger) Fatal(args ...any) {
	log.emit(logging.FatalLevel, args)
	os.Exit(1)
}

func (log *tuiLogger) Panic(args ...any) {
	log.emit(logging.PanicLevel, args)
	panic(formatArgs(args))
}

func (log *tuiLogger) WithField(key string, value any) logging.Logger {
	return log.withFields(log.copyFieldsWith(key, value))
}

func (log *tuiLogger) WithFields(fields logging.Fields) logging.Logger {
	merged := log.copyFields()
	maps.Copy(merged, fields)
	return log.withFields(merged)
}

func (log *tuiLogger) WithError(err error) logging.Logger {
	return log.WithField("error", err.Error())
}

func (log *tuiLogger) Copy() logging.Logger {
	return log.withFields(log.copyFields())
}

func (log *tuiLogger) withFields(fields logging.Fields) *tuiLogger {
	return &tuiLogger{sink: log.sink, minLevel: log.minLevel, fields: fields}
}

func (log *tuiLogger) emit(level logging.Level, args []any) {
	if level < log.minLevel {
		return
	}
	event, msg := extractEventAndFormat(args)
	log.sink(LogEntry{
		Time:    time.Now(),
		Level:   level,
		Event:   event,
		Message: msg,
		Fields:  log.copyFields(),
	})
}

// extractEventAndFormat lifts a leading logging.Event out of args, matching
// the mab-go/logging convention: the event becomes the entry's Event, and also
// its message when nothing else follows.
func extractEventAndFormat(args []any) (event, message string) {
	if len(args) > 0 {
		if e, ok := args[0].(logging.Event); ok {
			event = string(e)
			args = args[1:]
			if len(args) == 0 {
				return event, event
			}
		}
	}
	return event, formatArgs(args)
}

func formatArgs(args []any) string {
	if len(args) == 0 {
		return ""
	}
	if len(args) == 1 {
		return fmt.Sprint(args[0])
	}
	if fmtStr, ok := args[0].(string); ok {
		return fmt.Sprintf(fmtStr, args[1:]...)
	}
	return fmt.Sprint(args...)
}

func (log *tuiLogger) copyFields() logging.Fields {
	cp := make(logging.Fields, len(log.fields))
	maps.Copy(cp, log.fields)
	return cp
}

func (log *tuiLogger) copyFieldsWith(key string, value any) logging.Fields {
	cp := make(logging.Fields, len(log.fields)+1)
	maps.Copy(cp, log.fields)
	cp[key] = value
	return cp
}
