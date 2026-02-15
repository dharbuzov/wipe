package main

import (
	"flag"
	"log"

	"github.com/dharbuzov/tmsg/internal/client"
)

func main() {
	nickname := flag.String("nick", "", "nickname (optional)")
	debug := flag.Bool("debug", false, "enable debug logs to stderr")
	color := flag.Bool("color", false, "force enable ANSI colors")
	noColor := flag.Bool("no-color", false, "disable ANSI colors")
	flag.Parse()

	cfg := client.Config{
		Nickname: *nickname,
		Debug:    *debug,
		Color:    *color,
		NoColor:  *noColor,
	}

	cli := client.New(cfg)
	if err := cli.Run(); err != nil {
		log.Fatal(err)
	}
}
