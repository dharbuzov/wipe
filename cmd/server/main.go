package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/dharbuzov/tmsg/internal/logging"
	"github.com/dharbuzov/tmsg/internal/server"
)

func main() {
	const DEFAULT_PORT = "7331"
	addr := flag.String("addr", ":"+DEFAULT_PORT, "TCP listen address")
	flag.Parse()

	printBanner()

	cfg := server.Config{
		Addr:           *addr,
		OutboundBuffer: 64,
		Logger:         logging.New("server"),
	}

	srv := server.New(cfg)
	if err := srv.Run(); err != nil {
		log.Fatal(err)
	}
}

func printBanner() {
	lines := readBannerLines()
	for _, line := range lines {
		fmt.Println(line)
	}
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
