// Package logger provides a minimal, zero-dependency logging implementation
// using Go's standard library. Supports log levels, basic file output,
// timestamp formatting, and optional JSON lines.
//
// Filtering policy: a message is written when its severity is at or above the
// configured level, so the levels behave as the usual severity thresholds:
//
//	trace: trace, debug, info, warn, error, fatal
//	debug: debug, info, warn, error, fatal
//	info:  info, warn, error, fatal
//	warn:  warn, error, fatal
//	error: error, fatal
//	fatal: fatal only
//
// A warning is therefore visible at the default info level, and errors stay
// visible at warn.

package logger

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// Level represents log severity
type Level int

const (
	TraceLevel Level = iota
	DebugLevel
	InfoLevel
	WarnLevel
	ErrorLevel
	FatalLevel
)

// noCopy marks a type as non-copyable. go vet's copylocks analyzer reports
// copies of values that embed it.
type noCopy struct{}

func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}

// Logger writes level-filtered, timestamped log lines. It is safe for
// concurrent use, but must not be copied after first use.
type Logger struct {
	noCopy     noCopy
	mu         sync.Mutex
	level      Level
	out        io.Writer
	file       *os.File // file handle for cleanup, nil if stdout/stderr
	colors     bool
	jsonOutput bool
	closed     bool // track if already closed
	format     string
	maxBytes   int64 // rotate the log file at this size, 0 disables
	size       int64 // bytes written to the current log file
	writeErr   error // first write failure, reported by Close
}

// NewLogger creates a logger with the given level and output. An unknown level
// and a log file that cannot be opened are returned as errors, so the caller
// decides how to report them instead of the process dying inside the
// constructor.
func NewLogger(levelStr string, logFile string, jsonOutput bool, colorMode string) (*Logger, error) {
	level, err := parseLevel(levelStr)
	if err != nil {
		return nil, err
	}

	// Set output destination. The standard streams are used directly, so no
	// file has to exist; any other name is opened for appending. A single dash
	// means stdout, as usual for command line tools.
	output := os.Stdout
	file := (*os.File)(nil)
	switch logFile {
	case "", "-", "stdout", "/dev/stdout":
	case "stderr", "/dev/stderr":
		output = os.Stderr
	default:
		f, err := os.OpenFile(logFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			return nil, fmt.Errorf("open log file: %w", err)
		}
		output = f
		file = f // store file handle for later cleanup
	}

	format := "%-14s %s %-32s %s"
	colors := colorsEnabled(colorMode, isTerminal(output))
	if !colors {
		format = "%-5s %s %-32s %s"
	}

	lg := &Logger{
		level:      level,
		out:        output,
		file:       file,
		colors:     colors,
		jsonOutput: jsonOutput,
		format:     format,
	}
	if file != nil {
		if info, statErr := file.Stat(); statErr == nil {
			lg.size = info.Size()
		}
	}
	return lg, nil
}

// parseLevel maps a level name to its severity. The empty string selects the
// default level, so callers that do not expose a level still get info.
func parseLevel(s string) (Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "info":
		return InfoLevel, nil
	case "trace":
		return TraceLevel, nil
	case "debug":
		return DebugLevel, nil
	case "warn":
		return WarnLevel, nil
	case "error":
		return ErrorLevel, nil
	case "fatal":
		return FatalLevel, nil
	default:
		return InfoLevel, fmt.Errorf(
			"unknown log level %q, use trace, debug, info, warn, error or fatal", s,
		)
	}
}

// colorsEnabled reports whether ANSI colors should be emitted. "always" and
// "never" override detection; "auto" honors NO_COLOR and terminal detection.
func colorsEnabled(mode string, tty bool) bool {
	switch strings.ToLower(mode) {
	case "always":
		return true
	case "never":
		return false
	}
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	return tty
}

// isTerminal reports whether w is a terminal.
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	return isTerminalFile(f)
}

// formatTime returns the timestamp string for t.
func formatTime(t time.Time) string {
	return t.Format("[2006-01-02 15:04:05.000 MST]")
}

// levelColors maps a log level to its ANSI colour code.
var levelColors = map[string]string{
	"TRACE": "\033[37mTRACE\033[0m", // grey
	"DEBUG": "\033[36mDEBUG\033[0m", // cyan
	"INFO":  "\033[32mINFO\033[0m",  // green
	"WARN":  "\033[33mWARN\033[0m",  // yellow
	"ERROR": "\033[31mERROR\033[0m", // red
	"FATAL": "\033[31mFATAL\033[0m", // red
}

const (
	ansiReset   = "\033[0m"
	ansiDim     = "\033[2m"
	ansiRed     = "\033[31m"
	ansiGreen   = "\033[32m"
	ansiYellow  = "\033[33m"
	ansiCyan    = "\033[36m"
	ansiMagenta = "\033[35m"
)

// paint wraps s in an ANSI colour code when colours are enabled.
func (l *Logger) paint(code, s string) string {
	if !l.colors {
		return s
	}
	return code + s + ansiReset
}

// formatFields converts key-value pairs to string. Keys are sorted, so the
// same fields always produce the same line. Values are styled by type when
// colours are enabled.
func (l *Logger) formatFields(fields map[string]interface{}) string {
	if len(fields) == 0 {
		return ""
	}

	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		key := escapeText(k) + "="
		if l.colors {
			key = ansiDim + key + ansiReset
		}
		parts = append(parts, key+l.styleValue(fields[k]))
	}
	return strings.Join(parts, " ")
}

// styleValue colours a field value according to its type.
func (l *Logger) styleValue(v interface{}) string {
	switch x := v.(type) {
	case error:
		return l.paint(ansiRed, escapeText(x.Error()))
	case string:
		return l.paint(ansiGreen, escapeText(x))
	case time.Duration:
		return l.paint(ansiCyan, x.String())
	case time.Time:
		return l.paint(ansiDim, x.Format(time.RFC3339Nano))
	case bool:
		return l.paint(ansiMagenta, fmt.Sprint(x))
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64:
		return l.paint(ansiYellow, fmt.Sprint(x))
	default:
		return escapeText(fmt.Sprint(x))
	}
}

// escapeText prevents field values from injecting control characters or ANSI
// sequences into the text log.
func escapeText(s string) string {
	if !strings.ContainsFunc(s, isControl) {
		return s
	}
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if isControl(r) {
				fmt.Fprintf(&b, `\x%02x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

func isControl(r rune) bool {
	return r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f)
}

// colorPrefix returns ANSI color codes if colors enabled
func (l *Logger) colorPrefix(level string) string {
	if !l.colors {
		return level
	}

	if c, ok := levelColors[level]; ok {
		return c
	}
	return "[" + level + "]"
}

// write emits one log line in the configured format.
func (l *Logger) write(level string, msg string, fields map[string]interface{}) {
	record := l.renderParts(level, msg, fields)

	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return
	}
	l.writeLocked(record(time.Now()))
}

// writeLocked writes one rendered line, rotating the log file first when the
// next record would exceed the configured size. The caller must hold l.mu.
func (l *Logger) writeLocked(line string) {
	if err := l.rotateLocked(int64(len(line)) + 1); err != nil {
		// Rotation is best effort: keep logging to the current destination and
		// report once instead of failing or retrying on every record.
		l.maxBytes = 0
		fmt.Fprintf(os.Stderr, "logger rotation disabled: %v\n", err)
	}
	if _, err := fmt.Fprintln(l.out, line); err != nil && l.writeErr == nil {
		l.writeErr = err
	}
	if l.fileActive() {
		l.size += int64(len(line)) + 1
	}
}

// SetMaxBytes caps the size of the log file in bytes. When the next record
// would exceed the cap, the file is renamed to <name>.1 and a fresh one is
// opened, so at most one backup is kept. Values <= 0 disable rotation.
// Standard streams are never rotated.
func (l *Logger) SetMaxBytes(n int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.maxBytes = n
}

// fileActive reports whether log output currently goes to the log file.
func (l *Logger) fileActive() bool {
	return l.file != nil && l.out == l.file
}

// rotateLocked moves the current log file aside when the next record would push
// it past maxBytes. The caller must hold l.mu.
func (l *Logger) rotateLocked(next int64) error {
	if l.maxBytes <= 0 || !l.fileActive() || l.size+next <= l.maxBytes {
		return nil
	}
	path := l.file.Name()
	if err := l.file.Close(); err != nil {
		return fmt.Errorf("close %s: %w", path, err)
	}
	if err := os.Rename(path, path+".1"); err != nil {
		if reopenErr := l.reopenLocked(path); reopenErr != nil {
			return fmt.Errorf("rename %s: %w (reopen: %v)", path, err, reopenErr)
		}
		return fmt.Errorf("rename %s: %w", path, err)
	}
	if err := l.reopenLocked(path); err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	return nil
}

// reopenLocked opens path for appending and makes it the log destination. When
// that fails, output falls back to stderr so records are not lost.
func (l *Logger) reopenLocked(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		l.file = nil
		l.out = os.Stderr
		return err
	}
	l.file = f
	l.out = f
	l.size = 0
	return nil
}

// renderParts prepares a record without holding the lock. The returned
// function assembles the final line from a timestamp; taking that timestamp
// under the lock keeps the log order and the timestamps in agreement. User
// code (String, MarshalJSON) runs here, outside the lock, so it may log again.
func (l *Logger) renderParts(level string, msg string, fields map[string]interface{}) func(time.Time) string {
	if l.jsonOutput {
		entry := l.jsonEntry(level, msg, fields)
		return func(ts time.Time) string {
			entry["time"] = jsonValue(ts.Format(time.RFC3339Nano))
			by, _ := json.Marshal(entry)
			return string(by)
		}
	}
	levelStr := l.colorPrefix(level)
	msgStr := escapeText(msg)
	fieldsStr := l.formatFields(fields)
	return func(ts time.Time) string {
		return fmt.Sprintf(
			l.format,
			levelStr, l.paint(ansiDim, formatTime(ts)), msgStr, fieldsStr,
		)
	}
}

// jsonEntry encodes the caller's fields and metadata except the timestamp.
// Caller fields that collide with the reserved metadata keys are renamed with a
// field_ prefix.
func (l *Logger) jsonEntry(level string, msg string, fields map[string]interface{}) map[string]json.RawMessage {
	entry := make(map[string]json.RawMessage, len(fields)+3)
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		name := k
		switch name {
		case "time", "level", "msg":
			name = "field_" + name
		}
		for {
			if _, exists := entry[name]; !exists {
				break
			}
			name = "field_" + name
		}
		entry[name] = jsonValue(fields[k])
	}
	entry["level"] = jsonValue(strings.ToLower(level))
	entry["msg"] = jsonValue(msg)
	return entry
}

// jsonValue encodes one field value. Errors and durations become strings;
// values that encoding/json cannot represent fall back to fmt.Sprint. The
// result is embedded as json.RawMessage so the outer marshal does not invoke
// custom marshalers a second time.
func jsonValue(v interface{}) json.RawMessage {
	if err, ok := v.(error); ok {
		v = err.Error()
	}
	if d, ok := v.(time.Duration); ok {
		v = d.String()
	}
	by, err := json.Marshal(v)
	if err != nil {
		by, _ = json.Marshal(fmt.Sprint(v))
	}
	return json.RawMessage(by)
}

// shows reports whether a message of severity msg is enabled at the
// configured level: severities at or above the level are written.
func (l *Logger) shows(msg Level) bool {
	return msg >= l.level
}

// SetOutput redirects log output, mainly for tests. It does not close a log
// file opened by NewLogger.
func (l *Logger) SetOutput(w io.Writer) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return
	}
	l.out = w
}

// ChildOutput returns the destination for output written by child processes.
// Text logs share stdout with child output. JSON records are meant to be
// parsed, so when they are written to a standard stream the child output is
// moved to the other one, keeping every line of the log stream valid JSON.
func (l *Logger) ChildOutput() io.Writer {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.jsonOutput {
		switch l.out {
		case os.Stdout:
			return os.Stderr
		case os.Stderr:
			return os.Stdout
		}
	}
	return os.Stdout
}

// Trace logs a message at trace level
func (l *Logger) Trace(msg string, fields map[string]interface{}) {
	if l.shows(TraceLevel) {
		l.write("TRACE", msg, fields)
	}
}

// Debug logs a message at debug level
func (l *Logger) Debug(msg string, fields map[string]interface{}) {
	if l.shows(DebugLevel) {
		l.write("DEBUG", msg, fields)
	}
}

// Info logs a message at info level
func (l *Logger) Info(msg string, fields map[string]interface{}) {
	if l.shows(InfoLevel) {
		l.write("INFO", msg, fields)
	}
}

// Warn logs a message at warn level
func (l *Logger) Warn(msg string, fields map[string]interface{}) {
	if l.shows(WarnLevel) {
		l.write("WARN", msg, fields)
	}
}

// Error logs a message at error level
func (l *Logger) Error(msg string, fields map[string]interface{}) {
	if l.shows(ErrorLevel) {
		l.write("ERROR", msg, fields)
	}
}

// detachLocked marks the logger closed and returns the log file, if one was
// opened. The caller must hold l.mu.
func (l *Logger) detachLocked() *os.File {
	if l.closed {
		return nil
	}
	l.closed = true
	return l.file
}

// syncClose flushes and closes the log file opened by NewLogger. It never
// touches standard streams: fsync on a pipe, terminal or device fails with
// EINVAL and would be reported as a bogus close error. Non-regular files
// (FIFOs, devices) are closed without syncing. It is called without l.mu held.
func syncClose(file *os.File) error {
	if file == nil {
		return nil
	}
	var errs []error
	if info, err := file.Stat(); err == nil && info.Mode().IsRegular() {
		if err := file.Sync(); err != nil {
			errs = append(errs, err)
		}
	}
	if err := file.Close(); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// Close closes the file handle if a log file was opened and reports the first
// write failure, if any. This should be called before program exit to ensure
// proper cleanup and to surface lost records.
func (l *Logger) Close() error {
	l.mu.Lock()
	file := l.detachLocked()
	writeErr := l.writeErr
	l.mu.Unlock()
	return errors.Join(writeErr, syncClose(file))
}

// Fatal logs a message at fatal level, flushes, and exits.
func (l *Logger) Fatal(msg string, fields map[string]interface{}) {
	if l.shows(FatalLevel) {
		record := l.renderParts("FATAL", msg, fields)

		l.mu.Lock()
		if !l.closed {
			l.writeLocked(record(time.Now()))
		}
		file := l.detachLocked()
		writeErr := l.writeErr
		l.mu.Unlock()

		if writeErr != nil {
			fmt.Fprintf(os.Stderr, "logger write failed: %v\n", writeErr)
		}
		if err := syncClose(file); err != nil {
			fmt.Fprintf(os.Stderr, "logger close failed: %v\n", err)
		}
		os.Exit(1)
	}
}
