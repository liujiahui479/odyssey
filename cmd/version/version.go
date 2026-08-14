package version

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/version"
)

func NewVersion() *cobra.Command {
	h := &handler{}
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print version",
		Args:  cobra.NoArgs,
		Run:   h.Run,
	}

	cmd.Flags().StringVarP(&h.output, "output", "o", "", "Output format; available options are 'yaml' and 'json'")
	return cmd
}

type handler struct{ output string }

func (h *handler) Run(cmd *cobra.Command, _ []string) {
	v := version.Get()
	switch h.output {
	case "":
		cmd.Println(v.GitVersion)
	case "yaml":
		y, err := yaml.Marshal(v)
		cobra.CheckErr(err)
		cmd.Println(string(y))
	case "json":
		j, err := json.Marshal(v)
		cobra.CheckErr(err)
		cmd.Println(string(j))
	default:
		cobra.CheckErr(fmt.Errorf("invalid output format: %s", h.output))
	}
}
