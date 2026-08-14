package main

import (
	"os"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/cmd"
)

func main() {
	if err := cmd.NewOdysseus().Execute(); err != nil {
		os.Exit(1)
	}
}
