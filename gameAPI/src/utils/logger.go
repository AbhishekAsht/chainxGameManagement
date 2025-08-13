package utils

import (
	"io"
	"log"
	"os"
	"path/filepath"
)

var (
	infoLogger  *log.Logger
	errorLogger *log.Logger
	fatalLogger *log.Logger
)

func init() {
	logDir := "log"
	logFile := filepath.Join(logDir, "app.log")
	os.MkdirAll(logDir, 0755)
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	mw := io.MultiWriter(os.Stdout, file)
	infoLogger = log.New(mw, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	errorLogger = log.New(mw, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
	fatalLogger = log.New(mw, "FATAL: ", log.Ldate|log.Ltime|log.Lshortfile)
}

func Info(v ...interface{}) {
	infoLogger.Println(v...)
}

func Error(v ...interface{}) {
	errorLogger.Println(v...)
}

func Fatal(v ...interface{}) {
	fatalLogger.Fatalln(v...)
}
