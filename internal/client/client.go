package client

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

import "github.com/dharbuzov/tmsg/internal/client/ui"

// Config configures the CLI client.
type Config struct {
	Nickname string
	Debug    bool
	Color    bool
	NoColor  bool
}

// Client handles user input and network I/O.
type Client struct {
	cfg     Config
	printer *ui.Printer
}

// New creates a new client.
func New(cfg Config) *Client {
	if cfg.Nickname == "" {
		cfg.Nickname = generateNickname()
	}
	printer := ui.NewPrinter(ui.PrinterConfig{
		Debug:   cfg.Debug,
		Color:   cfg.Color,
		NoColor: cfg.NoColor,
	})
	return &Client{cfg: cfg, printer: printer}
}

// Run connects to the server and starts I/O loops.
func (c *Client) Run() error {
	var conn net.Conn
	var done chan struct{}

	printBanner(c.printer)

	input := bufio.NewScanner(os.Stdin)
	for input.Scan() {
		if done != nil {
			select {
			case <-done:
				conn = nil
				done = nil
			default:
			}
		}

		select {
		case <-done:
			conn = nil
			done = nil
		default:
		}

		line := strings.TrimRight(input.Text(), "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}

		if isConnectCommand(line) {
			addr, err := parseConnectArg(line)
			if err != nil {
				c.printer.PrintError(err.Error())
				continue
			}
			if conn != nil {
				c.printer.PrintError("already connected")
				continue
			}
			c.printer.PrintDebugf("intent=connect addr=%s", addr)
			conn, err = net.Dial("tcp", addr)
			if err != nil {
				c.printer.PrintError("connect failed: " + err.Error())
				conn = nil
				continue
			}
			done = make(chan struct{})
			go readFromServer(conn, done, c.printer)
			c.printer.PrintDebugf("action=connected addr=%s", addr)
			_ = sendLine(conn, "/nick "+c.cfg.Nickname)
			c.printer.PrintChat("[SYS] connected to " + addr + " as " + c.cfg.Nickname)
			c.printer.PrintChat("your nickname is " + c.cfg.Nickname + " (use /nick to change)")
			continue
		}

		if conn == nil {
			c.printer.PrintError("not connected (use /connect <host>)")
			continue
		}

		toSend := line
		if !strings.HasPrefix(line, "/") {
			toSend = "/msg " + line
		}

		if err := sendLine(conn, toSend); err != nil {
			return err
		}
		c.printer.PrintDebugf("action=send line=%s", toSend)

		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "/quit") {
			c.printer.PrintDebugf("intent=quit")
			return nil
		}
	}

	return input.Err()
}

func printBanner(printer *ui.Printer) {
	lines := readBannerLines()
	for _, line := range lines {
		printer.PrintRaw(line)
	}
	printer.PrintRaw("Welcome to WIPE. Type /connect <host> to get started.")
}

func readBannerLines() []string {
	data, err := os.ReadFile("ascii-banner.txt")
	if err != nil {
		return nil
	}
	raw := strings.ReplaceAll(string(data), "\r\n", "\n")
	raw = strings.TrimRight(raw, "\n")
	if raw == "" {
		return nil
	}
	return strings.Split(raw, "\n")
}

func readFromServer(conn net.Conn, done chan struct{}, printer *ui.Printer) {
	defer close(done)
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := scanner.Text()
		printer.PrintChat(line)
		if strings.Contains(line, "[PANIC]") {
			return
		}
	}
	printer.PrintDebugf("action=disconnected")
}

func sendLine(conn net.Conn, line string) error {
	_, err := fmt.Fprintln(conn, line)
	return err
}
