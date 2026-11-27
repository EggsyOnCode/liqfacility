// Command liqfacility is the facility service: the HTTP API and the scheduler
// for capacity windows, reservations and the reopening auction. This is the
// composition root; wiring arrives with the application layer.
package main

import (
	"flag"
	"fmt"
	"os"
	_ "time/tzdata" // D-06: the zone database is always available

	"github.com/EggsyOnCode/liqfacility/internal/config"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr *os.File) int {
	fs := flag.NewFlagSet("liqfacility", flag.ContinueOnError)
	fs.SetOutput(stderr)
	path := fs.String("config", "", "path to the YAML configuration file (defaults if empty)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	cfg := config.Default()
	if *path != "" {
		loaded, err := config.Load(*path)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, err)
			return 1
		}
		cfg = loaded
	}
	_, _ = fmt.Fprintf(stdout, "liqfacility: configuration valid (listen %s); service wiring not implemented yet\n", cfg.HTTP.Listen)
	return 0
}
