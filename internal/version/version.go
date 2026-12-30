package version

import(
	"runtime"
	"fmt"
)

var (
	// Overwritten at build time
	version    = ""
	date 	   = ""
	gitCommit  = ""
	goVersion  = runtime.Version()

	apiVersion = "1.0"

	runTime    = "runc"
	runTimeVer = ""
)

type Info struct {
	Version        string `json:"version"`
	APIVersion     string `json:"api_version"`
	GitCommit      string `json:"git_commit"`
	GoVersion      string `json:"go_version"`
	Date	       string `json:"date"`
	RunTime        string `json:"runtime"`
	RunTimeVersion string `json:"runtime_version"`
}

func Get() (Info) {
	return Info{
		Version: version,
		APIVersion: apiVersion,
		GitCommit: gitCommit,
		GoVersion: goVersion,
		Date: date,
		RunTime: runTime,
		RunTimeVersion: runTimeVer,
	}
}

func ServerPrintVersion() {
	info := Get()
	fmt.Println("Server (Daemon): ")
	fmt.Printf("  Version:          %s\n", info.Version)
	fmt.Printf("  API Version:      %s\n", info.APIVersion)
	fmt.Printf("  Go Version:       %s\n", info.GoVersion)
	fmt.Printf("  Commit:           %s\n", info.GitCommit)
	fmt.Printf("  Build Date:       %s\n", info.Date)
	fmt.Printf("  RunTime:          %s\n", info.RunTime)
	fmt.Printf("  RunTime Version:  %s\n", info.RunTimeVersion)
}

func ClientPrintVersion(){
	info := Get()
	fmt.Println("Client: ")
	fmt.Printf("  Version:     %s\n", info.Version)
	fmt.Printf("  API Version: %s\n", info.APIVersion)
	fmt.Printf("  Go Version:  %s\n", info.GoVersion)
	fmt.Printf("  Commit:      %s\n", info.GitCommit)
	fmt.Printf("  Build Date:  %s\n", info.Date)
}