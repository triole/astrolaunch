// Package logger provides a minimal, zero-dependency logging implementation
// using Go's standard library. Supports log levels, basic file output,
// timestamp formatting, and optional JSON lines.
//
// Filtering policy: a message is written when its severity is enabled by the
// configured level.
//
//	trace, debug: everything
//	info:         informational messages and errors, but not warnings
//	warn:         warnings and errors
//	error, fatal: errors only
//
// Warnings are deliberately not part of the info output: in this tool a
// warning means an expected problem, such as a plug that does not answer while
// sweeping a range. The default run therefore stays quiet and --log-level warn
// surfaces those messages.

package logger

import (
	"encoding/json"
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
}

// NewLogger creates a logger with the given level and output. A log file that
// cannot be opened is returned as an error, so the caller decides how to
// report it instead of the process dying inside the constructor.
func NewLogger(levelStr string, logFile string, jsonOutput bool) (*Logger, error) {
	// Parse log level
	level := InfoLevel
	switch strings.ToLower(levelStr) {
	case "trace":
		level = TraceLevel
	case "debug":
		level = DebugLevel
	case "info":
		level = InfoLevel
	case "warn":
		level = WarnLevel
	case "error":
		level = ErrorLevel
	case "fatal":
		level = FatalLevel
	}

	// Set output destination. The standard streams are used directly, so no
	// file has to exist; any other name is opened for appending.
	output := os.Stdout
	file := (*os.File)(nil)
	switch logFile {
	case "", "stdout", "/dev/stdout":
	case "stderr", "/dev/stderr":
		output = os.Stderr
	default:
		f, err := os.OpenFile(logFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return nil, fmt.Errorf("open log file: %w", err)
		}
		output = f
		file = f // store file handle for later cleanup
	}

	format := "%-14s %s %-32s %s"
	colors := colorsEnabled(isTerminal(output))
	if !colors {
		format = "%-5s %s %-32s %s"
	}

	return &Logger{
		level:      level,
		out:        output,
		file:       file,
		colors:     colors,
		jsonOutput: jsonOutput,
		format:     format,
	}, nil
}

// colorsEnabled reports whether ANSI colors should be emitted. Colors are off
// when NO_COLOR is set or when the destination is not a terminal.
func colorsEnabled(tty bool) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	return tty
}

// isTerminal reports whether w is a character device (typically a terminal).
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// formatTime returns timestamp string
func formatTime() string {
	return time.Now().Format("[2006-01-02 15:04:05.000 MST]")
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
		key := k + "="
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
		return l.paint(ansiRed, x.Error())
	case string:
		return l.paint(ansiGreen, x)
	case time.Duration:
		return l.paint(ansiCyan, x.String())
	case time.Time:
		return l.paint(ansiDim, x.Format(time.RFC3339))
	case bool:
		return l.paint(ansiMagenta, fmt.Sprint(x))
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64:
		return l.paint(ansiYellow, fmt.Sprint(x))
	default:
		return fmt.Sprint(x)
	}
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
	line := l.render(level, msg, fields)

	l.mu.Lock()
	defer l.mu.Unlock()
	fmt.Fprintln(l.out, line)
}

// render builds a complete log line without touching shared output state.
func (l *Logger) render(level string, msg string, fields map[string]interface{}) string {
	if l.jsonOutput {
		return l.jsonLine(level, msg, fields)
	}
	return fmt.Sprintf(
		l.format,
		l.colorPrefix(level), l.paint(ansiDim, formatTime()), msg, l.formatFields(fields),
	)
}

// jsonLine returns one JSON object as a string.
func (l *Logger) jsonLine(level string, msg string, fields map[string]interface{}) string {
	entry := make(map[string]interface{}, len(fields)+3)
	for k, v := range fields {
		entry[k] = jsonValue(v)
	}
	entry["time"] = time.Now().Format(time.RFC3339Nano)
	entry["level"] = strings.ToLower(level)
	entry["msg"] = msg

	by, err := json.Marshal(entry)
	if err != nil {
		// Logging must not fail because one field is not JSON-encodable.
		by, _ = json.Marshal(map[string]interface{}{
			"time":      time.Now().Format(time.RFC3339Nano),
			"level":     strings.ToLower(level),
			"msg":       msg,
			"log_error": err.Error(),
		})
	}
	return string(by)
}

// jsonValue converts errors to strings and falls back to fmt.Sprint for values
// that encoding/json cannot represent.
func jsonValue(v interface{}) interface{} {
	if err, ok := v.(error); ok {
		return err.Error()
	}
	if _, err := json.Marshal(v); err != nil {
		return fmt.Sprint(v)
	}
	return v
}

// shows reports whether a message of severity msg is enabled at the
// configured level. See the package documentation for the policy.
func (l *Logger) shows(msg Level) bool {
	switch l.level {
	case TraceLevel, DebugLevel:
		return true
	case InfoLevel:
		return msg == InfoLevel || msg >= ErrorLevel
	case WarnLevel:
		return msg >= WarnLevel
	default:
		return msg >= ErrorLevel
	}
}

// SetOutput redirects log output, mainly for tests. It does not close a log
// file opened by NewLogger.
func (l *Logger) SetOutput(w io.Writer) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.out = w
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

// Close closes the file handle if a log file was opened.
// This should be called before program exit to ensure proper cleanup.
func (l *Logger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.closed {
		return nil // already closed
	}
	l.closed = true

	if l.file != nil {
		l.file.Sync() // flush to disk
		return l.file.Close()
	}
	return nil
}

// Fatal logs a message at fatal level, flushes, and exits.
func (l *Logger) Fatal(msg string, fields map[string]interface{}) {
	if l.shows(FatalLevel) {
		line := l.render("FATAL", msg, fields)

		l.mu.Lock()
		fmt.Fprintln(l.out, line)
		// Flush output before exit
		if f, ok := l.out.(interface{ Sync() error }); ok {
			f.Sync()
		}
		// Close file handle if present
		if l.file != nil {
			l.file.Close()
		}
		l.mu.Unlock()
		os.Exit(1)
	}
}
