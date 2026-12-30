package version

import "runtime"

var (
	// Overwritten at build time
	Version    = ""
	Date 	   = ""
	GitCommit  = ""
	GoVersion  = runtime.Version()

	APIVersion = "1.0"
)

type Info struct {
	Version    string `json:"version"`
	APIVersion string `json:"api_version"`
	GitCommit  string `json:"git_commit"`
	GoVersion  string `json:"go_version"`
	Date	   string `json:"date"`
}

func Get() (Info) {
	return Info{
		Version: Version,
		APIVersion: APIVersion,
		GitCommit: GitCommit,
		GoVersion: GoVersion,
		Date: Date,
	}
}