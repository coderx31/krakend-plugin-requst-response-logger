package log

import (
	"log"
	"os"
)

type Level string

const (
	FATAL Level = "FATAL"
	WARN  Level = "WARN"
	ERROR Level = "ERROR"
	INFO  Level = "INFO"
	DEBUG Level = "DEBUG"
	TRACE Level = "TRACE"
)

var levelValue = map[Level]int{
	FATAL: 6,
	WARN:  5,
	ERROR: 4,
	INFO:  3,
	DEBUG: 2,
	TRACE: 1,
}

type Logger interface {
	Fatal(v ...interface{})
	Error(v ...interface{})
	Warn(v ...interface{})
	Info(v ...interface{})
	Debug(v ...interface{})
	Trace(v ...interface{})
}

type logger struct {
	level     Level
	prefix    string
	stdLogger *log.Logger
}

func (l *logger) Fatal(v ...interface{}) {
	l.log(FATAL, v)
	os.Exit(1)
}

func (l *logger) Warn(v ...interface{}) {
	l.log(WARN, v)
}

func (l *logger) Error(v ...interface{}) {
	l.log(ERROR, v)
}

func (l *logger) Info(v ...interface{}) {
	l.log(INFO, v)
}

func (l *logger) Debug(v ...interface{}) {
	l.log(DEBUG, v)
}

func (l *logger) Trace(v ...interface{}) {
	l.log(TRACE, v)
}

func (l *logger) log(level Level, v ...interface{}) {
	if levelValue[l.level] <= levelValue[level] {
		l.stdLogger.Print(v...)
	}
}

func NewLogger(cfg map[string]interface{}) Logger {
	l := &logger{
		level:  ERROR,
		prefix: "[KRAKEND]",
	}

	if v, ok := cfg["log_level"]; ok {
		l.level = Level(v.(string))
	}

	if v, ok := cfg["prefix"]; ok {
		l.prefix = v.(string)
	}

	l.stdLogger = log.New(os.Stderr, l.prefix, log.LstdFlags)

	return l
}
