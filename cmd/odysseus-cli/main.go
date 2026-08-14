package main

import (
	"os"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus-cli/cmd"
)

func main() {
	if err := cmd.NewOdysseusCli().Execute(); err != nil {
		os.Exit(1)
	}
}
