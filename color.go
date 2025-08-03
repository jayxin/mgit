package main

import (
	"fmt"
)

type Color string

const (
	ColorReset Color = "\033[0m"
	ColorRed Color = "\033[31m"
	ColorGreen Color = "\033[32m"
	ColorYellow Color = "\033[33m"
	ColorBlue Color = "\033[34m"
	ColorPurple Color = "\033[35m"
	ColorCyan Color = "\033[36m"
	ColorWhite Color = "\033[37m"
)

func ColorLog(level, msg string) {
	switch level {
	case "ERROR":
		fmt.Printf("%s[ERROR]%s %s\n", ColorRed, ColorReset, msg)
	case "WARN":
		fmt.Printf("%s[WARN]%s %s\n", ColorYellow, ColorReset, msg)
	case "INFO":
		fmt.Printf("%s[INFO]%s %s\n", ColorGreen, ColorReset, msg)
	default:
		fmt.Println(msg)
	}
}

func Colorize(color Color, text string) string {
	return string(color) + text + string(ColorReset)
}
