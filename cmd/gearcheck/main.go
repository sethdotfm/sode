// Command gearcheck has the two checks that a person runs on real gear (docs/reference.md, "Checks on real gear").
// watch reads a running Sode for a given time and sends nothing to a router. connect sends one connect that changes
// nothing to one destination, and asks before it sends. No address has a default.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

// The exit codes. A stop before anything was measured is not the same as a bad result.
const (
	exitOK     = 0
	exitResult = 1 // connect only: the source did not stay, or an answer did not come
	exitStop   = 2 // wrong flags, no terminal, no yes, or nothing to read
)

const usage = "gearcheck watch -sode http://<address> -for 8h [-report FILE] [-key-file FILE]\n" +
	"  Reads Sode for the given time and prints a report. It sends nothing to a router.\n" +
	"  The API key comes from SODE_KEY or from the first line of the key file.\n" +
	"gearcheck connect -router <address>:<port> -dst N -level N [-matrix N]\n" +
	"  Connects the source that the destination already has, one time. It asks before it sends.\n" +
	"  The numbers are those of the protocol, from 0.\n"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "watch":
			os.Exit(runWatch(os.Args[2:], os.Stdout, os.Stderr))
		case "connect":
			os.Exit(runConnect(os.Args[2:], os.Stdin, isTerminal(os.Stdin) && isTerminal(os.Stdout), os.Stdout, os.Stderr))
		}
	}
	fmt.Fprint(os.Stderr, usage)
	os.Exit(exitStop)
}

// isTerminal is also true for /dev/null, which gives no answer, so the end is the same: nothing goes out.
func isTerminal(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func newFlags(name string, errOut io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.Usage = func() { fmt.Fprint(errOut, usage) }
	return fs
}

func stopf(errOut io.Writer, format string, args ...any) int {
	fmt.Fprintf(errOut, format+"\n", args...)
	return exitStop
}
