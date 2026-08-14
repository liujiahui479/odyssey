package recall

import (
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	odypb "git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
	"github.com/stretchr/testify/assert"
)

func Test_reqRecaller_Process(t *testing.T) {
	recaller := NewReqRecall()
	req := &odypb.GetPromotionContentsRequest{
		Contents: []*odypb.ContentInfo{
			{ContentId: 586650696, ContentType: 1, SearchScore: 0.2},
			{ContentId: 592125598, ContentType: 1, SearchScore: 0.3},
			{ContentId: 229317441, ContentType: 2, SearchScore: 0.4},
			{ContentId: 207805951, ContentType: 2, SearchScore: 0.5},
		},
	}
	ctx := macro.ContextBuilder().WithPromotionParam(req).Build()
	rType, items, _ := recaller.Process(nil, ctx, nil)
	assert.Equal(t, macro.RecallType_Valid, rType)
	assert.Equal(t, len(items), 4)
}
