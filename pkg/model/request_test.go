package model

import (
	"testing"

	odypb "git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
	"github.com/stretchr/testify/assert"
)

func TestIsSpecialFlow(t *testing.T) {
	req := &odypb.GetPromotionContentsRequest{}
	assert.Equal(t, false, IsSpecialFlow(req))
	req.Header = map[string]string{
		HeaderBaggageFlowTag: "1",
	}
	assert.Equal(t, true, IsSpecialFlow(req))
}
