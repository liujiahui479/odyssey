package options

import (
	"context"
	"time"

	basegrpc "git.in.zhihu.com/go/base/grpc"
	"git.in.zhihu.com/go/base/tzone"
	"google.golang.org/grpc"
)

type RPC struct {
	Service string
	Target  string `validate:"required"`
	Host    string
	Port    string
	Timeout time.Duration
}

func NewThriftClient(opt *RPC) *tzone.Client {
	opts := []tzone.Option{tzone.TargetName(opt.Target)}
	if opt.Timeout > 0 {
		opts = append(opts, tzone.Timeout(opt.Timeout))
	}
	return tzone.NewClient(opt.Service, opts...)
}

func NewThriftKlaraClient(opt *RPC) *tzone.Client {
	if opt.Host == "" || opt.Port == "" {
		return nil
	}
	opts := []tzone.Option{tzone.HostPort(opt.Host, opt.Port)}
	if opt.Timeout > 0 {
		opts = append(opts, tzone.Timeout(opt.Timeout))
	}
	return tzone.NewClient(opt.Service, opts...)
}

func NewGRPCClient(opt *RPC) (*grpc.ClientConn, error) {
	ctx := context.Background()
	if opt.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, opt.Timeout)
		defer cancel()
	}
	return basegrpc.DialContext(ctx, opt.Target)
}
