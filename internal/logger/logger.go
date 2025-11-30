package logger

import (
	"fmt"
	"os"

	"github.com/fatih/color"
)

// Level represents the logging level
type Level int

const (
	LevelNormal Level = iota
	LevelVerbose
	LevelQuiet
)

var currentLevel = LevelNormal

// SetLevel sets the global logging level
func SetLevel(level Level) {
	currentLevel = level
}

// GetLevel returns the current logging level
func GetLevel() Level {
	return currentLevel
}

// Debug prints debug information (only in verbose mode)
func Debug(format string, args ...interface{}) {
	if currentLevel == LevelVerbose {
		fmt.Fprintf(os.Stderr, color.HiBlackString("[DEBUG] ")+format+"\n", args...)
	}
}

// Info prints informational messages
func Info(format string, args ...interface{}) {
	if currentLevel != LevelQuiet {
		fmt.Printf(format+"\n", args...)
	}
}

// Success prints success messages in green
func Success(format string, args ...interface{}) {
	if currentLevel != LevelQuiet {
		fmt.Printf(color.GreenString("✓ ")+format+"\n", args...)
	}
}

// Warn prints warning messages in yellow
func Warn(format string, args ...interface{}) {
	if currentLevel != LevelQuiet {
		fmt.Fprintf(os.Stderr, color.YellowString("⚠ ")+format+"\n", args...)
	}
}

// Error prints error messages in red
func Error(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, color.RedString("✗ ")+format+"\n", args...)
}

// Print prints without any formatting
func Print(format string, args ...interface{}) {
	if currentLevel != LevelQuiet {
		fmt.Printf(format, args...)
	}
}

// Println prints with newline without any formatting
func Println(args ...interface{}) {
	if currentLevel != LevelQuiet {
		fmt.Println(args...)
	}
}
