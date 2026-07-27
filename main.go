package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/TlexCypher/my-tmux-sessionizer/cmd"
)

var version = "v0.0.0"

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
	var showVersion bool
	flag.BoolVar(&showVersion, "version", false, "Print the version and exit")
	flag.Parse()

	if showVersion {
		fmt.Println(getVersion())
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	os.Exit(cmd.Core(ctx))
}
