package ui

import (
	"fmt"
	"log"
	"os"
)

type PrinterConfig struct {
	Debug   bool
	Color   bool
	NoColor bool
}

// Printer writes chat output to stdout and debug logs to stderr.
type Printer struct {
	debug *log.Logger
	color bool
}

func NewPrinter(cfg PrinterConfig) *Printer {
	enabled := colorEnabled(cfg.Color, cfg.NoColor)
	var dbg *log.Logger
	if cfg.Debug {
		dbg = log.New(os.Stderr, "[debug] ", log.LstdFlags)
	}
	return &Printer{debug: dbg, color: enabled}
}

func (p *Printer) PrintChat(line string) {
	formatted := FormatLine(line, p.color)
	if formatted == "" {
		return
	}
	fmt.Fprintln(os.Stdout, formatted)
}

func (p *Printer) PrintRaw(line string) {
	if line == "" {
		return
	}
	fmt.Fprintln(os.Stdout, line)
}

func (p *Printer) PrintError(line string) {
	if line == "" {
		return
	}
	formatted := padIcon("✗") + colorize(p.color, colorRed, line)
	fmt.Fprintln(os.Stdout, formatted)
}

func (p *Printer) PrintDebugf(format string, args ...any) {
	if p.debug == nil {
		return
	}
	p.debug.Printf(format, args...)
}
