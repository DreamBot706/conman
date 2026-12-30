package version

import "runtime"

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