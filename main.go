package main

import (
	"context"
	"os"
	"runtime/debug"

	"github.com/tyzerrr/tmux-sessionizer/cmd"
)

// Set with -ldflags "-X main.version=..." by GoReleaser and the Nix flake; empty for `go install`.
var version = ""

func getVersion() string {
	if version != "" {
		return version
	}

	i, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}

	return i.Main.Version
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	os.Exit(cmd.Core(ctx, getVersion()))
}
