package logger

import (
	"fmt"

	"github.com/fatih/color"
)

// Success prints a message in green.
func Success(format string, a ...interface{}) {
	color.Green(format, a...)
}

// Error prints a message in red to stderr.
func Error(format string, a ...interface{}) {
	color.Red(format, a...)
}

// Warning prints a message in yellow.
func Warning(format string, a ...interface{}) {
	color.Yellow(format, a...)
}

// Info prints a message in the default color.
func Info(format string, a ...interface{}) {
	fmt.Printf(format, a...)
}

// Info prints a message in the default color, with a new line.
func Infoln(format string, a ...interface{}) {
	fmt.Println(fmt.Sprintf(format, a...))
}
