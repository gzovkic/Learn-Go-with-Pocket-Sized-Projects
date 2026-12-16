package pocketlog

import (
	"fmt"
	"io"
	"os"
)

type Logger struct {
	threshold Level
	output    io.Writer
}

// New return you a logger, ready to log at the required threshold.
// default output is Stdout
func New(threshold Level, opts ...Option) *Logger {
	lgr := &Logger{threshold: threshold, output: os.Stdout}

	for _, configFunc := range opts{
		configFunc(lgr)
	}

	return lgr
}

func (l *Logger) logf(format string, arg ...any) {
	_, _ = fmt.Fprintf(l.output, format+"\n", arg...)
}

func (l *Logger) Debugf(format string, arg ...any) {
	if l.output == nil {
		l.output = os.Stdout
	}

	l.logf(format, arg...)
}

func (l *Logger) Infof(format string, arg ...any) {
	if l.output == nil {
		l.output = os.Stdout
	}

	l.logf(format, arg...)
}

func (l *Logger) Errorf(format string, arg ...any) {
	if l.output == nil {
		l.output = os.Stdout
	}

	l.logf(format, arg...)
}

func (l *Logger) Warnf(format string, arg ...any) {
	if l.output == nil {
		l.output = os.Stdout
	}

	l.logf(format, arg...)
}

func (l *Logger) Fatalf(format string, arg ...any) {
	if l.output == nil {
		l.output = os.Stdout
	}

	l.logf(format, arg...)
}

func (l *Logger) Debug(format string, arg ...any) {
	if l.output == nil {
		l.output = os.Stdout
	}

	l.logf(format, arg...)
}

func (l *Logger) Info(format string, arg ...any) {
	if l.output == nil {
		l.output = os.Stdout
	}

	l.logf(format, arg...)
}

func (l *Logger) Error(format string, arg ...any) {
	if l.output == nil {
		l.output = os.Stdout
	}

	l.logf(format, arg...)
}

func (l *Logger) Warn(format string, arg ...any) {
	if l.output == nil {
		l.output = os.Stdout
	}

	l.logf(format, arg...)
}

func (l *Logger) Fatal(format string, arg ...any) {
	if l.output == nil {
		l.output = os.Stdout
	}

	l.logf(format, arg...)
}
