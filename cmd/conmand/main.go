package main

import (
	"fmt"
	"flag"
	"os"

	"github.com/DreamBot706/conman/internal/version"
)

func main() {
	versionFlag := flag.Bool("version", false,  "Print version to console")

	flag.Parse()

	if *versionFlag {
		info := version.Get()
		fmt.Println("Server (Daemon): ")
		fmt.Printf("  Version:          %s\n", info.Version)
		fmt.Printf("  API Version:      %s\n", info.APIVersion)
		fmt.Printf("  Go Version:       %s\n", info.GoVersion)
		fmt.Printf("  Commit:           %s\n", info.GitCommit)
		fmt.Printf("  Build Date:       %s\n", info.Date)
		fmt.Printf("  RunTime:          %s\n", info.Date)
		fmt.Printf("  RunTime Version:  %s\n", info.Date)
		os.Exit(0)
	}

	fmt.Println("Hello World ka shira!")
}