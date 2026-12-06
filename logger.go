package main

import (
	"log"
	"strings"
)

var (
	Reset   = "\033[0m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	Gray    = "\033[37m"
)

type Logging struct {
	label string
	level int
}

func (l *Logging) SetLabel(label string, level int) {
	l.label = "(" + label + ")"
	l.level = level
}

func (l *Logging) Label() string {
	return l.label
}

func (l *Logging) Log(v ...any) {
	log.Print(strings.Repeat("  ", l.level), l.label, "  ", v)
}

func (l *Logging) LogColored(color string, v ...any) {
	log.Print(color, strings.Repeat("  ", l.level), l.label, "  ", v, Reset)
}
