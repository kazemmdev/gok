package gok

import (
	"fmt"
	"regexp"
	"runtime"
	"runtime/debug"
)

const modulePath = "github.com/kazemmdev/gok"

// Version is the GitHub release gok was installed from, like "v1.2.3". Go
// records it in the binary at build time. A build of a local checkout has
// a pseudo-version or "dev".
var Version = readVersion(debug.ReadBuildInfo())

func readVersion(info *debug.BuildInfo, ok bool) string {
	if !ok {
		return "dev"
	}
	mods := append([]*debug.Module{&info.Main}, info.Deps...) // main in the CLI, a dependency in a service
	for _, m := range mods {
		if m.Path != modulePath {
			continue
		}
		if m.Replace != nil || m.Version == "" || m.Version == "(devel)" {
			return "dev"
		}
		return m.Version
	}
	return "dev"
}

var (
	semver = regexp.MustCompile(`^v\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)
	pseudo = regexp.MustCompile(`\d{14}-[0-9a-f]{12}$`)
)

// IsRelease reports whether version is a release, not a build of a checkout.
func IsRelease(version string) bool {
	return semver.MatchString(version) && !pseudo.MatchString(version)
}

// VersionString is the line `gok version` prints.
func VersionString() string {
	return fmt.Sprintf("gok %s (%s %s/%s)", Version, runtime.Version(), runtime.GOOS, runtime.GOARCH)
}
