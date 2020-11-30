package zapwrap

import (
	"fmt"
	"github.com/labstack/gommon/log"
	"go.uber.org/zap"
	"io"
)

// These are the level consts from logrus, which I assume echo is using based on it being uint8s
// I could just reference these from logrus's package but that seems like it might be fragile and causes a dependency we shouldn't need.
const (
	// PanicLevel level, highest level of severity. Logs and then calls panic with the
	// message passed to Debug, Info, ...
	PanicLevel uint8 = iota
	// FatalLevel level. Logs and then calls `os.Exit(1)`. It will exit even if the
	// logging level is set to Panic.
	FatalLevel
	// ErrorLevel level. Logs. Used for errors that should definitely be noted.
	// Commonly used for hooks to send errors to an error tracking service.
	ErrorLevel
	// WarnLevel level. Non-critical entries that deserve eyes.
	WarnLevel
	// InfoLevel level. General operational entries about what's going on inside the
	// application.
	InfoLevel
	// DebugLevel level. Usually only enabled when debugging. Very verbose logging.
	DebugLevel
)

type WrappedLogger struct {
	Zap zap.Logger
}

// SetOutput panics because Zap only lets you specify output at startup time
func (wl WrappedLogger) SetOutput(w io.Writer) {
	wl.Zap.Panic("Zap can only have its output set at creation time with the Output() option. SetOutput() does not work.")
}

// SetLevel converts a logrus log level into a Zap log level
func (wl WrappedLogger) Level() log.Lvl {
	wl.Zap.Panic("Not implemented")
	return 0
}

func (wl WrappedLogger) SetPrefix(p string) {
	wl.Zap.Panic("Not implemented")
}

func (wl WrappedLogger) SetHeader(h string) {
	wl.Zap.Panic("Not implemented")
}

// SetLevel converts a logrus log level into a Zap log level
func (wl WrappedLogger) SetLevel(level log.Lvl) {
	wl.Zap.Panic("Not implemented")
}

// Print is converted to an Info call because Zap does not have Print()
func (wl WrappedLogger) Print(i ...interface{}) {
	wl.Info(i)
}

// Printf is converted to an Infof call because Zap does not have Printf()
func (wl WrappedLogger) Printf(s string, i ...interface{}) {
	wl.Infof(s, i...)
}
func (wl WrappedLogger) Printj(j log.JSON) {
	wl.Zap.Panic("Not implemented")
}
func (wl WrappedLogger) Debug(i ...interface{}) {
	wl.Zap.Debug(fmt.Sprint(i...))
}
func (wl WrappedLogger) Debugf(s string, i ...interface{}) {
	wl.Zap.Debug(fmt.Sprintf(s, i...))
}
func (wl WrappedLogger) Debugj(j log.JSON) {
	wl.Zap.Panic("Not implemented")
}
func (wl WrappedLogger) Info(i ...interface{}) {
	wl.Zap.Info(fmt.Sprint(i...))
}
func (wl WrappedLogger) Infof(s string, i ...interface{}) {
	wl.Zap.Info(fmt.Sprintf(s, i...))
}
func (wl WrappedLogger) Infoj(j log.JSON) {
	wl.Zap.Panic("Not implemented")
}
func (wl WrappedLogger) Warn(i ...interface{}) {
	wl.Zap.Warn(fmt.Sprint(i...))
}
func (wl WrappedLogger) Warnf(s string, i ...interface{}) {
	wl.Zap.Warn(fmt.Sprintf(s, i...))
}
func (wl WrappedLogger) Warnj(j log.JSON) {
	wl.Zap.Panic("Not implemented")
}
func (wl WrappedLogger) Error(i ...interface{}) {
	wl.Zap.Error(fmt.Sprint(i...))
}
func (wl WrappedLogger) Errorf(s string, i ...interface{}) {
	wl.Zap.Error(fmt.Sprintf(s, i...))
}
func (wl WrappedLogger) Errorj(j log.JSON) {
	wl.Zap.Panic("Not implemented")
}
func (wl WrappedLogger) Fatal(i ...interface{}) {
	wl.Zap.Fatal(fmt.Sprint(i...))
}
func (wl WrappedLogger) Fatalf(s string, i ...interface{}) {
	wl.Zap.Fatal(fmt.Sprintf(s, i...))
}
func (wl WrappedLogger) Fatalj(j log.JSON) {
	wl.Zap.Fatal("Not implemented")
}
func (wl WrappedLogger) Panic(i ...interface{}) {
	wl.Zap.Panic(fmt.Sprint(i...))
}
func (wl WrappedLogger) Panicf(s string, i ...interface{}) {
	wl.Zap.Panic(fmt.Sprintf(s, i...))
}
func (wl WrappedLogger) Panicj(j log.JSON) {
	wl.Zap.Panic("Not implemented")
}

func (wl WrappedLogger) Output() io.Writer {
	return wl.Output()
}

func (wl WrappedLogger) Prefix() string {
	return wl.Prefix()
}

func Wrap(l zap.Logger) WrappedLogger {
	return WrappedLogger{Zap: l}
}
