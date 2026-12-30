package main

import (
	"os"

	"github.com/Denowen/springenv/internal/cli"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	cli.SetBuildInfo(version, commit, date)
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
