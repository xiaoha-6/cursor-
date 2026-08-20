package buildinfo

import "strings"

const (
	ReleaseRepo    = "xiaoha-6/cursor-"
	UpdateBaseURL  = "https://github.com/xiaoha-6/cursor-/releases/latest/download/"
	ReleasePageURL = "https://github.com/xiaoha-6/cursor-/releases"
)

// Version is injected at build time from build/config.yml.
var Version = "0.0.0"

func CurrentVersion() string {
	version := strings.TrimSpace(strings.TrimPrefix(Version, "v"))
	if version == "" {
		return "0.0.0"
	}
	return version
}

func ReleaseTag() string {
	return "v" + CurrentVersion()
}
