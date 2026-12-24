package main

import (
	"flag"

	"github.com/ward-sentry/GoOrbCompanion/internal/desktop"
)

func main() {
	path := flag.String("log", "", "Override the saved Client.txt path for this session")
	updated := flag.Bool("updated", false, "Signal readiness to the updater")
	flag.Parse()
	desktop.RunCampaign(*path, *updated)
}
