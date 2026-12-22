package routes

import (
	"fmt"
	"strings"
)

// BuildUserAgent formats the upstream User-Agent. An unversioned build
// (empty, "dev", or "unknown") falls back to the commit, then to "dev".
func BuildUserAgent(version, commit string) string {
	v := strings.TrimSpace(version)
	if v == "" || v == "dev" || v == "unknown" {
		c := strings.TrimSpace(commit)
		if c != "" && c != "unknown" && c != "dev" {
			v = c
		} else {
			v = "dev"
		}
	}
	return fmt.Sprintf("ReinforceZwei/anime-list-next/%s (https://github.com/ReinforceZwei/anime-list-next)", v)
}
