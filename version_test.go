package gok

import (
	"runtime/debug"
	"testing"
)

func TestReadVersion(t *testing.T) {
	mod := func(v string) debug.Module { return debug.Module{Path: modulePath, Version: v} }
	dep, replaced := mod("v1.2.3"), mod("v1.2.3")
	replaced.Replace = &debug.Module{Path: "../gok"}
	service := debug.Module{Path: "example.com/blog", Version: "v9.9.9"}
	for name, c := range map[string]struct {
		info debug.BuildInfo
		want string
	}{
		"installed CLI":         {debug.BuildInfo{Main: mod("v1.2.3")}, "v1.2.3"},
		"local CLI":             {debug.BuildInfo{Main: mod("(devel)")}, "dev"},
		"service":               {debug.BuildInfo{Main: service, Deps: []*debug.Module{&dep}}, "v1.2.3"},
		"service on a checkout": {debug.BuildInfo{Main: service, Deps: []*debug.Module{&replaced}}, "dev"},
	} {
		if got := readVersion(&c.info, true); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

func TestIsRelease(t *testing.T) {
	for v, want := range map[string]bool{
		"v1.2.3": true, "v1.2.3-rc.1": true, "dev": false, "v1.2.3+dirty": false,
		"v0.1.2-0.20261211040000-1ac89d0aaaaa": false,
	} {
		if IsRelease(v) != want {
			t.Errorf("IsRelease(%q) = %v", v, !want)
		}
	}
}
