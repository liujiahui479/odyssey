package cmd

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"path"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe"
	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/go/cafe/log_mate"
	"git.in.zhihu.com/go/cafe/rest"
	"git.in.zhihu.com/go/cafe/rpc"
	odypb "git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
	"github.com/go-playground/validator/v10"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/resource"
	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/version"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/handler"
)

func NewOdysseus() *cobra.Command {

	o := odysseus{}

	cmd := &cobra.Command{
		Use:   "odysseus",
		Short: "Odyssus is a gRPC server to serve zplus outside requests.",
		Args:  cobra.NoArgs,
		Run:   o.Run,
	}

	cmd.Flags().StringVar(&o.configSource, "config-source", "file", "Config source. Options: file, apollo")
	cmd.Flags().StringArrayVarP(&o.configs,
		"config", "c",
		[]string{"config/odysseus.yaml"},
		"Config file path or Apollo key. Support format: json, toml, yaml, yml, properties, props, prop, hcl, tfvars, dotenv, env, ini.",
	)

	cmd.AddCommand(version.NewVersion())
	return cmd
}

type odysseus struct {
	configSource string
	configs      []string
}

func (o *odysseus) Run(cmd *cobra.Command, args []string) {

	for _, logger := range log.GetLoggers() {
		logger.SetLevel(log.WarnLevel)
	}

	log_mate.SyncCfg()

	ctx := context.Background()

	if err := o.initConfig(); err != nil {
		log.Fatalf(ctx, "failed to load config: %v", err)
	}

	opt := &options.Options{}
	if err := viper.Unmarshal(opt); err != nil {
		log.Fatalf(ctx, "failed to unmarshal config: %v", err)
	}

	if err := validator.New().Struct(opt); err != nil {
		log.Fatalf(ctx, "validate options: %v", err)
	}

	res, err := resource.New(opt)
	if err != nil {
		log.Fatalf(ctx, "failed to create resource: %v", err)
	}

	const (
		defaultPPROFPort = 6060
		defaultGRPCPort  = 7070
		defaultHTTPPort  = 8080
	)

	grpcBundle := rpc.NewGRPCBundle(
		"zplus_odyssey_odysseus",
		rpc.GRPCListen(net.JoinHostPort("", strconv.FormatInt(defaultGRPCPort, 10))),
	)
	odypb.RegisterOdysseusServiceServer(grpcBundle.Server, res.Odysseus)

	httpBundle := rest.New(
		rest.WithRouter(handler.NewEmpty()),
		rest.Port(defaultHTTPPort),
	)

	app := cafe.NewApplication(
		cafe.SentryIncludePaths("commercial/zplus-odyssey/odysseus"),
		cafe.WithProfiler(defaultPPROFPort))
	app.AddBundle(grpcBundle, httpBundle)

	app.Run()
}

func (o *odysseus) initConfig() error {
	switch o.configSource {
	case "file":
		for _, cfg := range o.configs {
			viper.SetConfigFile(cfg)
			if err := viper.MergeInConfig(); err != nil {
				return fmt.Errorf("read config file: %w", err)
			}
		}
	case "apollo":
		for _, cfg := range o.configs {

			viper.SetConfigType(strings.TrimPrefix(path.Ext(cfg), "."))

			buf := bytes.NewBufferString(config.GetString(cfg, ""))
			if err := viper.MergeConfig(buf); err != nil {
				return fmt.Errorf("read apollo: %w", err)
			}
		}
	default:
		return fmt.Errorf("unsupported config source: %s", o.configSource)
	}
	viper.AutomaticEnv()
	return nil
}
