// Package mp3log wraps the standard go logger with more debug info
package mp3log

// Source: https://gist.github.com/carol-caires/ca330998d3e41767f2c6ffe2458caa9e

import (
	"log"
	"path/filepath"
	"runtime"
	"strings"
)

var (
	LogInfo    = log.New(LogWriter{}, "INFO: ", 0)
	LogWarning = log.New(LogWriter{}, "WARN: ", 0)
	LogError   = log.New(LogWriter{}, "ERR: ", 0)
)

type LogWriter struct{}

func (f LogWriter) Write(p []byte) (n int, err error) {
	pc, file, line, ok := runtime.Caller(4)
	if !ok {
		file = "?"
		line = 0
	}

	fn := runtime.FuncForPC(pc)
	var fnName string
	if fn == nil {
		fnName = "?()"
	} else {
		dotName := filepath.Ext(fn.Name())
		fnName = strings.TrimLeft(dotName, ".") + "()"
	}

	log.Printf("%s:%d %s: %s", filepath.Base(file), line, fnName, string(p))
	return len(p), nil
}
