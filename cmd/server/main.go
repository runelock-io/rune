package main

import (
	"fmt"
	"os"
	"rune/internal/server"
	"strings"
)

const help = `rune-server — local-first secrets vault

USAGE
  rune-server [command]

COMMANDS
  (none)    Start the vault server (default)
  update    Update rune-server to the latest release
  version   Print the current server version
  help      Show this help message

FLAGS
  --version, -v   Print the current server version

EXAMPLES
  rune-server              # start the server
  rune-server update       # self-update to the latest release
  rune-server version      # print version
`

func main() {
	if len(os.Args) > 1 {
		switch strings.ToLower(os.Args[1]) {
		case "update":
			server.SelfUpdate()
			return
		case "version", "--version", "-v":
			server.PrintVersion()
			return
		case "help", "--help", "-h":
			fmt.Print(help)
			return
		default:
			fmt.Fprintf(os.Stderr, "unknown command: %s\n\nRun 'rune-server help' for usage.\n", os.Args[1])
			os.Exit(1)
		}
	}

	server.Start()
}
