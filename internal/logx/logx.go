// Package logx is a small thread-safe logger with plain text output, optional
// JSON Lines output, level colors, file mirroring and folding of consecutive
// identical records.
package logx

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Level is a log verbosity level.
type Level int

const (
	Debug Level = iota
	Info
	Warn
	Error
)

// ParseLevel parses debug, info, warning or error (case-insensitive).
func ParseLevel(s string) (Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return Debug, nil
	case "info":
		return Info, nil
	case "warning":
		return Warn, nil
	case "error":
		return Error, nil
	default:
		return Info, fmt.Errorf("invalid log level %q (allowed: debug, info, warning, error)", s)
	}
}

// Label returns the uppercase display name.
func (l Level) Label() string {
	switch l {
	case Debug:
		return "DEBUG"
	case Info:
		return "INFO"
	case Warn:
		return "WARNING"
	case Error:
		return "ERROR"
	default:
		return "INFO"
	}
}

// Field is an extra structured field for JSON output.
type Field struct {
	Key   string
	Value any
}

// Event names used for the JSON "event" field.
const (
	EventLog        = "log"
	EventConnection = "connection"
)

// Log sources used in the "source" field and the text prefix.
const (
	SourcePBR    = "pbr"
	SourceCheck  = "check"
	SourceEngine = "engine"
	SourceConn   = "conn"
)

// DefaultFlushDelay is how long a pending folded record waits before it is
// written when no other record arrives.
const DefaultFlushDelay = 300 * time.Millisecond

// Options configures a Logger.
type Options struct {
	Level      Level
	File       string
	JSON       bool
	Color      bool
	Out        io.Writer
	Now        func() time.Time
	Source     string
	FlushDelay time.Duration
}

type record struct {
	time   time.Time
	level  Level
	source string
	event  string
	msg    string
	fields []Field
	key    string
}

type pendingRecord struct {
	rec   record
	count int
}

// Logger writes formatted entries to Out and, optionally, to a file.
type Logger struct {
	mu         sync.Mutex
	level      Level
	source     string
	out        io.Writer
	file       *os.File
	json       bool
	color      bool
	now        func() time.Time
	flushDelay time.Duration

	pending    *pendingRecord
	pendingGen uint64
	timer      *time.Timer
	closed     bool
}

// ANSI colors.
const (
	ansiReset  = "\x1b[0m"
	ansiGray   = "\x1b[90m"
	ansiCyan   = "\x1b[36m"
	ansiYellow = "\x1b[33m"
	ansiRed    = "\x1b[31m"
)

// New creates a Logger. When File is non-empty, the file is opened in append
// mode and all entries are mirrored there (without colors).
func New(opts Options) (*Logger, error) {
	if opts.Out == nil {
		opts.Out = os.Stdout
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Source == "" {
		opts.Source = SourcePBR
	}
	if opts.FlushDelay <= 0 {
		opts.FlushDelay = DefaultFlushDelay
	}
	l := &Logger{
		level:      opts.Level,
		source:     opts.Source,
		out:        opts.Out,
		json:       opts.JSON,
		color:      opts.Color && !opts.JSON,
		now:        opts.Now,
		flushDelay: opts.FlushDelay,
	}
	if opts.File != "" {
		dir := filepath.Dir(opts.File)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("failed to create directory for log file %q: %w", opts.File, err)
			}
		}
		f, err := os.OpenFile(opts.File, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file %q: %w", opts.File, err)
		}
		l.file = f
	}
	return l, nil
}

// Close flushes pending output and closes the log file, if any.
func (l *Logger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.flushLocked()
	l.closed = true
	if l.file != nil {
		err := l.file.Close()
		l.file = nil
		return err
	}
	return nil
}

// Flush writes any pending folded record immediately.
func (l *Logger) Flush() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.flushLocked()
}

// Enabled reports whether entries of level lv are written.
func (l *Logger) Enabled(lv Level) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return lv >= l.level
}

// Level returns the configured minimum level.
func (l *Logger) Level() Level {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.level
}

// Log writes one entry using the logger's default source.
func (l *Logger) Log(lv Level, event, msg string, fields ...Field) {
	l.LogFrom(l.source, lv, event, msg, fields...)
}

// LogFrom writes one entry with an explicit source.
func (l *Logger) LogFrom(source string, lv Level, event, msg string, fields ...Field) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed || lv < l.level {
		return
	}
	if source == "" {
		source = SourcePBR
	}
	rec := record{
		time:   l.now(),
		level:  lv,
		source: source,
		event:  event,
		msg:    msg,
		fields: append([]Field(nil), fields...),
	}
	rec.key = recordKey(rec)
	if l.pending != nil && l.pending.rec.key == rec.key {
		l.pending.count++
		return
	}
	l.flushLocked()
	l.pending = &pendingRecord{rec: rec, count: 1}
	l.pendingGen++
	gen := l.pendingGen
	l.timer = time.AfterFunc(l.flushDelay, func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.pending != nil && l.pendingGen == gen {
			l.flushLocked()
		}
	})
}

// flushLocked writes the pending record, if any. The caller must hold l.mu.
func (l *Logger) flushLocked() {
	if l.timer != nil {
		l.timer.Stop()
		l.timer = nil
	}
	if l.pending == nil {
		return
	}
	p := l.pending
	l.pending = nil
	l.pendingGen++
	l.writeLocked(p.rec, p.count)
}

func (l *Logger) writeLocked(rec record, count int) {
	if l.json {
		line := formatJSON(rec.time, rec.level, rec.source, rec.event, rec.msg, rec.fields, count) + "\n"
		if l.file != nil {
			_, _ = io.WriteString(l.file, line)
		}
		_, _ = io.WriteString(l.out, line)
		return
	}
	if l.file != nil {
		_, _ = io.WriteString(l.file, formatText(rec.time, rec.level, rec.source, rec.msg, count, false)+"\n")
	}
	_, _ = io.WriteString(l.out, formatText(rec.time, rec.level, rec.source, rec.msg, count, l.color)+"\n")
}

// Debug logs at debug level.
func (l *Logger) Debug(msg string, fields ...Field) {
	l.LogFrom(l.source, Debug, EventLog, msg, fields...)
}

// Info logs at info level.
func (l *Logger) Info(msg string, fields ...Field) {
	l.LogFrom(l.source, Info, EventLog, msg, fields...)
}

// Warn logs at warning level.
func (l *Logger) Warn(msg string, fields ...Field) {
	l.LogFrom(l.source, Warn, EventLog, msg, fields...)
}

// Error logs at error level.
func (l *Logger) Error(msg string, fields ...Field) {
	l.LogFrom(l.source, Error, EventLog, msg, fields...)
}

// Connection logs a routed connection event (source "conn").
func (l *Logger) Connection(msg string, fields ...Field) {
	l.LogFrom(SourceConn, Info, EventConnection, msg, fields...)
}

// oneLine keeps each text record on a single line.
func oneLine(s string) string {
	if !strings.ContainsAny(s, "\r\n") {
		return s
	}
	s = strings.ReplaceAll(s, "\r\n", " | ")
	s = strings.ReplaceAll(s, "\n", " | ")
	s = strings.ReplaceAll(s, "\r", " | ")
	return s
}

func levelColor(lv Level) string {
	switch lv {
	case Debug:
		return ansiGray
	case Info:
		return ansiCyan
	case Warn:
		return ansiYellow
	case Error:
		return ansiRed
	default:
		return ""
	}
}

func formatText(t time.Time, lv Level, source, msg string, count int, color bool) string {
	msg = oneLine(msg)
	if count > 1 {
		msg += fmt.Sprintf(" (x%d)", count)
	}
	if source == "" {
		source = SourcePBR
	}
	prefix := "[" + lv.Label() + "]"
	if color {
		if col := levelColor(lv); col != "" {
			prefix = col + prefix + ansiReset
		}
	}
	return fmt.Sprintf("%s [%s] [%s] %s", prefix, t.Format("2006-01-02 15:04:05"), source, msg)
}

func formatJSON(t time.Time, lv Level, source, event, msg string, fields []Field, count int) string {
	base := map[string]any{
		"time":   t.Format("2006-01-02T15:04:05.000Z07:00"),
		"level":  lv.Label(),
		"source": source,
		"event":  event,
		"msg":    msg,
	}
	for _, f := range fields {
		if f.Key == "" {
			continue
		}
		base[f.Key] = f.Value
	}
	if count > 1 {
		base["count"] = count
	}
	b, err := json.Marshal(base)
	if err != nil {
		b, _ = json.Marshal(map[string]any{
			"time":   t.Format("2006-01-02T15:04:05.000Z07:00"),
			"level":  lv.Label(),
			"source": source,
			"event":  event,
			"msg":    msg,
		})
	}
	return string(b)
}

func recordKey(rec record) string {
	var b strings.Builder
	b.WriteString(strconv.Itoa(int(rec.level)))
	b.WriteByte(0x1f)
	b.WriteString(rec.source)
	b.WriteByte(0x1f)
	b.WriteString(rec.event)
	b.WriteByte(0x1f)
	b.WriteString(rec.msg)
	for _, f := range rec.fields {
		b.WriteByte(0x1f)
		b.WriteString(f.Key)
		b.WriteByte('=')
		b.WriteString(fmt.Sprintf("%#v", f.Value))
	}
	return b.String()
}

// FormatTextLine renders a plain (colorless) text line, exported for tests.
func FormatTextLine(t time.Time, lv Level, source, msg string) string {
	return formatText(t, lv, source, msg, 1, false)
}
