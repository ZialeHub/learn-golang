package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/ZialeHub/learn-golang/chat-app/client"
	"github.com/ZialeHub/learn-golang/chat-app/server"
)

type cmdType string

const (
	CmdServer  cmdType = "server"
	CmdClient  cmdType = "client"
	InvalidCmd cmdType = "invalid"
)

func main() {
	fmt.Println("Chat application")
	argv := os.Args
	argc := len(argv)
	programName := argv[0]
	argv = argv[1:]
	if argc != 3 {
		displayUsage(argv[0])
		os.Exit(1)
	}

	command, err := parseCommand(argv[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Command `cmd` must be `server` or `client`, found %s\n", argv[0])
		displayUsage(programName)
		os.Exit(1)
	}

	port, err := strconv.ParseUint(argv[1], 0, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Port `port` must be a valid port, found %s\n", argv[1])
		displayUsage(programName)
		os.Exit(1)
	}

	switch command {
	case CmdServer:
		if err := server.Run(port); err != nil {
			fmt.Fprintf(os.Stderr, "%v", err)
			os.Exit(1)
		}
	case CmdClient:
		if err := client.Run(port); err != nil {
			fmt.Fprintf(os.Stderr, "%v", err)
			os.Exit(1)
		}
	}
}

func parseCommand(arg string) (cmdType, error) {
	switch arg {
	case "server":
		return CmdServer, nil
	case "client":
		return CmdClient, nil
	default:
		return InvalidCmd, errors.New("wrong command format")
	}
}

func displayUsage(programName string) {
	fmt.Fprintf(os.Stderr, "Usage: %s <cmd> <port>\n", programName)
	fmt.Fprintf(os.Stderr, "\tcmd: `server` or `client`\n")
	fmt.Fprintf(os.Stderr, "\tport: Server listen port\n")
}
