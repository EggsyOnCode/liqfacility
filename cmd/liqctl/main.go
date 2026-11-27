// Command liqctl is the command-line client of the facility. It will host the
// `backtest run` and `bench run` commands.
package main

import (
	"fmt"
	"os"
	_ "time/tzdata" // D-06: the zone database is always available
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr *os.File) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintln(stderr, "usage: liqctl <command>; commands are not implemented yet")
		return 2
	}
	_, _ = fmt.Fprintf(stdout, "liqctl: command %q not implemented yet\n", args[0])
	return 1
}
