package logging

import (
  "github.com/axllr8tr/whylog"
)

var DefaultMinLevel = whylog.InfoLevel

// various logging facilities
var (
  GlobalLogger *whylog.Logger
  DB        *whylog.Logger
  Chan      *whylog.Logger
  User      *whylog.Logger
  Profile   *whylog.Logger
  Web       *whylog.Logger
  Api       *whylog.Logger
)

func logger(name string, emoji string) *whylog.Logger {
  lg := whylog.NewSimpleLogger()
  lg.Name = name
  lg.Emoji = emoji
  lg.MinLevel = DefaultMinLevel
  return lg
}

func InitLoggers() {
  GlobalLogger = logger("", "")
  DB           = logger("db", "\U0001F4D5")
  Chan         = logger("chan", "\U0001F4F2")
  User         = logger("user", "\U0001F464")
  Profile      = logger("profile", "\U0001F3A8")
  Web          = logger("web", "\U0001F310")
  Api          = logger("api", "\U0001F4A0")

  Debug("Initialized loggers")
}

func Log(level whylog.LogLevel, message string) {
  GlobalLogger.Log(level, message)
}

func Logf(level whylog.LogLevel, format string, av ...any) {
  GlobalLogger.Logf(level, format, av...)
}


// compat
func Debug(message string) {
  GlobalLogger.Log(whylog.DebugLevel, message)
}

func Debugf(format string, av ...any) {
  GlobalLogger.Logf(whylog.DebugLevel, format, av...)
}

