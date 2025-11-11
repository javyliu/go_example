package logging

import (
	"bytes"
	"fmt"
	"log"
	"log/slog"
	"os"
)

func TLog() {
	fmt.Println("------------------------Logging------------------------")
	log.Println("standard logger")

	log.Println("standard logger with prefix")

	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.Println("standard logger with microseconds")
	log.SetFlags(log.Lshortfile | log.LstdFlags)
	log.Println("standard logger with short file name")
	log.SetFlags(log.LstdFlags | log.Lshortfile | log.Lmicroseconds)
	log.Println("standard logger with short file name and microseconds")

	mylog := log.New(os.Stdout, "my:", log.LstdFlags)

	mylog.Println("my logger")
	mylog.SetPrefix("ohmy:")
	mylog.Println("from mylog with prefix")

	fmt.Println("------------------------Buffer------------------------")
	var buf bytes.Buffer
	buflog := log.New(&buf, "buf:", log.LstdFlags)

	buflog.Println("buf logger")
	buflog.SetPrefix("ohmy:")
	buflog.Println("from buflog with prefix")

	fmt.Println("buf:", buf.String())

	fmt.Println("------------------------slog------------------------")
	jsonHandler := slog.NewJSONHandler(os.Stderr, nil)
	myslog := slog.New(jsonHandler)

	myslog.Info("hello again", "key", "value", "age", 25)
	myslog.Info("info")
	myslog.Warn("warn")
	myslog.Error("error")
}
