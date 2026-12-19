// Command wtrain is the WTrain server and its management CLI; the commands live in internal/cli.
package main

import (
	"os"
	_ "time/tzdata" // IANA zones on hosts without a zone database (06-architecture.md, "Build")

	"github.com/spushjo/wtrain/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:]))
}
