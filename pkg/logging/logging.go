package logging

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Logger provides structured JSON logging.
// Fields:
// - component: logical subsystem (e.g., game, assets, server)
// - event: noun-verb describing action (e.g., image-loaded)
// - meta: map for arbitrary structured details (exclude secrets)
// Format: {"ts":"RFC3339","level":"info|error|debug","component":"...","event":"...","meta":{...}}
// Thread-safe; minimal allocations.

type Logger struct {
	w   io.Writer
	mu  sync.Mutex
	lvl Level
}

type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelError
)

var defaultLogger *Logger
var once sync.Once

// Init initializes the default logger writing to given file path (append). Creates file if missing.
func Init(path string, minLevel Level) error {
	var err error
	once.Do(func() {
		// ensure parent directory exists
		if dir := filepath.Dir(path); dir != "." && dir != "" {
			_ = os.MkdirAll(dir, 0755)
		}
		f, e := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if e != nil {
			err = fmt.Errorf("logging: open file: %w", e)
			return
		}
		defaultLogger = &Logger{w: f, lvl: minLevel}
	})
	return err
}

// internal log entry
type entry struct {
	TS        string                 `json:"ts"`
	Level     string                 `json:"level"`
	Component string                 `json:"component"`
	Event     string                 `json:"event"`
	Meta      map[string]interface{} `json:"meta,omitempty"`
}

func (l *Logger) log(level Level, component, event string, meta map[string]interface{}) {
	if l == nil {
		return
	}
	if level < l.lvl {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	e := entry{
		TS:        time.Now().UTC().Format(time.RFC3339),
		Level:     levelString(level),
		Component: component,
		Event:     event,
		Meta:      meta,
	}
	b, err := json.Marshal(e)
	if err != nil {
		// Fallback raw line
		fmt.Fprintf(l.w, "{\"ts\":\"%s\",\"level\":\"error\",\"component\":\"logging\",\"event\":\"marshal-failed\",\"meta\":{\"err\":\"%v\"}}\n", time.Now().UTC().Format(time.RFC3339), err)
		return
	}
	b = append(b, '\n')
	l.w.Write(b)
}

func levelString(l Level) string {
	switch l {
	case LevelDebug:
		return "debug"
	case LevelInfo:
		return "info"
	case LevelError:
		return "error"
	default:
		return "info"
	}
}

// Debug logs a debug message.
func Debug(component, event string, meta map[string]interface{}) {
	defaultLogger.log(LevelDebug, component, event, meta)
}

// Info logs an info message.
func Info(component, event string, meta map[string]interface{}) {
	defaultLogger.log(LevelInfo, component, event, meta)
}

// Error logs an error message.
func Error(component, event string, meta map[string]interface{}) {
	defaultLogger.log(LevelError, component, event, meta)
}

// With returns a shallow cloned meta map with additional key/value.
func With(meta map[string]interface{}, k string, v interface{}) map[string]interface{} {
	if meta == nil {
		meta = make(map[string]interface{})
	}
	meta[k] = v
	return meta
}
