package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	logMu   sync.Mutex
	logFile *os.File
)

func initLog(dir string) {
	name := filepath.Join(dir, "smashnet-"+time.Now().Format("2006-01-02")+".log")
	f, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		fmt.Println("No se pudo abrir el log:", err)
		return
	}
	logFile = f
}

// logf writes a timestamped line to the console and the log file.
func logf(tag, format string, args ...any) {
	line := fmt.Sprintf("%s [%-6s] %s", time.Now().Format("2006-01-02 15:04:05.000"), tag, fmt.Sprintf(format, args...))
	logMu.Lock()
	defer logMu.Unlock()
	fmt.Println(line)
	if logFile != nil {
		logFile.WriteString(line + "\n")
	}
}
