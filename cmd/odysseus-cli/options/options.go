package options

import (
	"time"

	odypb "git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
)

type Options struct {
	Target  string                             `validate:"required"`
	Timeout time.Duration                      `validate:"required"`
	Request *odypb.GetPromotionContentsRequest `validate:"required"`
}
