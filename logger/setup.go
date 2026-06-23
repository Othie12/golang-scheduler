package logger

import (
	"io"
	"log"
	"os"

	"gopkg.in/natefinch/lumberjack.v2"
)

func Init() {
	logFile := &lumberjack.Logger{
		Filename:   "./logs/app.log",
		MaxSize:    10,   // MB before rotation
		MaxBackups: 10,   // keep last 10 files
		MaxAge:     14,   // days
		Compress:   true, // gzip old logs
	}

	multi := io.MultiWriter(os.Stdout, logFile)

	log.SetOutput(multi)
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	log.Println("Logger initialized")
}
