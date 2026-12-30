package version

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"runtime/debug"
	"strings"
	"time"
)

// Bump appVersion before tagging a release.
const appVersion = "v0.1.0"

type Info struct {
	Version        string `json:"version"`
	APIVersion     string `json:"api_version"`
	GitCommit      string `json:"git_commit"`
	GoVersion      string `json:"go_version"`
	CommitDate     string `json:"commit_date"`
	RunTime        string `json:"runtime"`
	RunTimeVersion string `json:"runtime_version"`
}

func Get() Info {
	info := Info{
		Version:    appVersion,
		APIVersion: "1.0",
		GitCommit:  "unknown",
		GoVersion:  runtime.Version(),
		CommitDate: "unknown",
	}
	build, ok := debug.ReadBuildInfo()
	if !ok {
		return info
	}
	for _, setting := range build.Settings {
		switch setting.Key {
		case "vcs.revision":
			info.GitCommit = setting.Value
		case "vcs.time":
			info.CommitDate = setting.Value
		}
	}
	return info
}

func GetServer() Info {
	info := Get()
	info.RunTime = "runc"
	info.RunTimeVersion = "unknown"

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, info.RunTime, "--version").Output()
	if err != nil {
		return info
	}
	line, _, _ := strings.Cut(string(output), "\n")
	fields := strings.Fields(line)
	if len(fields) >= 3 && fields[0] == info.RunTime && fields[1] == "version" {
		info.RunTimeVersion = fields[2]
	}
	return info
}

func ServerPrintVersion() {
	info := GetServer()
	fmt.Println("Server (Daemon): ")
	fmt.Printf("  Version:          %s\n", info.Version)
	fmt.Printf("  API Version:      %s\n", info.APIVersion)
	fmt.Printf("  Go Version:       %s\n", info.GoVersion)
	fmt.Printf("  Commit:           %s\n", info.GitCommit)
	fmt.Printf("  Commit Date:      %s\n", info.CommitDate)
	fmt.Printf("  RunTime:          %s\n", info.RunTime)
	fmt.Printf("  RunTime Version:  %s\n", info.RunTimeVersion)
}

func ClientPrintVersion(out io.Writer) {
	info := Get()
	fmt.Fprintln(out, "Client:")
	fmt.Fprintf(out, "  Version:     %s\n", info.Version)
	fmt.Fprintf(out, "  API Version: %s\n", info.APIVersion)
	fmt.Fprintf(out, "  Go Version:  %s\n", info.GoVersion)
	fmt.Fprintf(out, "  Commit:      %s\n", info.GitCommit)
	fmt.Fprintf(out, "  Commit Date: %s\n", info.CommitDate)
}
