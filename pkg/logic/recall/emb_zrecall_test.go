package recall

import (
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	zrs "git.in.zhihu.com/thrift-go/zrecall_service_thrift"

	"github.com/gogo/protobuf/proto"
	"github.com/stretchr/testify/assert"
)

func Test_embZrecall_buildRequest(t *testing.T) {
	var cli *zrs.ThriftRecallServiceClient
	recaller := NewZRecallImpl(cli, 11, "TestZrecall", 100)
	var env *macro.Env
	var user *macro.User
	fakeQueryEmb := []float64{1.0, 2.0, 3.0}
	ctx := macro.ContextBuilder().WithQueryInfo(&macro.QueryInfo{
		BertEmbedding_128d: fakeQueryEmb,
	}).Build()
	reqBytes := recaller.buildRequest(env, ctx, user)
	req := &serving.RecallRequest{}
	err := proto.Unmarshal(reqBytes, req)
	if err != nil {
		t.Errorf("Test_embZrecall_buildRequest unmarshal error: %v", err)
	}
	assert.Equal(t, req.RequestContent.ZplusSearchContent.Content.Vector_128D.Values, []float32{1.0, 2.0, 3.0})
}
