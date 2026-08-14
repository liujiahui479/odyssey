package cmd

import (
	"context"
	"fmt"
	"log"

	basegrpc "git.in.zhihu.com/go/base/grpc"
	odypb "git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
	"github.com/go-playground/validator/v10"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus-cli/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/version"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/json"
)

func NewOdysseusCli() *cobra.Command {
	handler := &odysseusCli{}
	cmd := cobra.Command{
		Use:   "odysseus-cli",
		Short: "Client for Odysseus",
		Run:   handler.Run,
	}

	cmd.Flags().StringVarP(&handler.config, "config", "c", "config/odysseus-cli.yaml", "config file")

	cmd.AddCommand(version.NewVersion())
	return &cmd
}

type odysseusCli struct {
	config string
}

func (h *odysseusCli) Run(cmd *cobra.Command, args []string) {

	opt, err := loadOptions(h.config)
	if err != nil {
		log.Fatalf("load options: %v", err)
	}

	if err = validator.New().Struct(opt); err != nil {
		log.Fatalf("validate options: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), opt.Timeout)
	defer cancel()

	conn, err := basegrpc.DialContext(ctx, opt.Target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("dial target %s: %v", opt.Target, err) //nolint:gocritic // log.Fatalf is ok here
	}
	defer conn.Close()

	odysseusClient := odypb.NewOdysseusServiceClient(conn)
	resp, err := odysseusClient.GetPromotionContents(ctx, opt.Request)
	if err != nil {
		log.Fatalf("get promotion contents: %v", err)
	}

	respJSON, err := json.Marshal(resp)
	if err != nil {
		log.Fatalf("marshal response: %v", err)
	}
	log.Printf("response: %s", respJSON)
}

func loadOptions(path string) (*options.Options, error) {
	viper.SetConfigFile(path)
	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	opt := &options.Options{}
	if err := viper.Unmarshal(opt); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	return opt, nil
}
