package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
)

func main() {
	initLog()
	defer func() {
		if err := recover(); err != nil {
			log.Printf("panic: %v\n%s", err, debug.Stack())
		}
	}()

	NewLTakipApp(defaultDataPath()).Run()
}

func initLog() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	logFile := filepath.Join(filepath.Dir(exe), "ltakip.log")
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return
	}
	log.SetOutput(file)
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}
