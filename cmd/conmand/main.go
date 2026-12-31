package main

import (
	"flag"

	"github.com/DreamBot706/conman/internal/version"
	"github.com/DreamBot706/conman/internal/daemon"
)

func main() {
	// handle version flag
	versionFlag := flag.Bool("version", false, "Print version to console")
	flag.Parse()
	if *versionFlag {
		version.ServerPrintVersion()
		return
	}

	// Start the grpc server
	daemon.Start()
}
