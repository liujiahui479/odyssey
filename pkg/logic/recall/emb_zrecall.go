package recall

import (
	"fmt"
	"strings"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/common"
	content1 "git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	zrs "git.in.zhihu.com/thrift-go/zrecall_service_thrift"
	"github.com/gogo/protobuf/proto"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/metrics"
)

type ZRecallImpl struct {
	client     *zrs.ThriftRecallServiceClient
	recallType macro.RecallType
	recallNum  int
	statsName  string
}

func NewZRecallImpl(client *zrs.ThriftRecallServiceClient, recallType int, statsName string, recallNum int) *ZRecallImpl {
	return &ZRecallImpl{
		client:     client,
		statsName:  statsName,
		recallNum:  recallNum,
		recallType: macro.RecallType(recallType),
	}
}

func (t *ZRecallImpl) Prepare() error { return nil }

func (t *ZRecallImpl) Destroy() error { return nil }

func (t *ZRecallImpl) Fallback(_ *macro.Env, _ *macro.Context, _ *macro.User) (macro.RecallType, macro.ItemList, error) {
	statsd.Increment(strings.Join([]string{
		metrics.Prefix,
		"recall.rpc", t.statsName,
	}, "."))
	return t.recallType, macro.ItemList{}, nil
}

func (t *ZRecallImpl) Process(env *macro.Env, ctx *macro.Context, user *macro.User) (macro.RecallType, macro.ItemList, error) {
	req := t.buildRequest(env, ctx, user)
	res, err := t.client.Recall(env.Ctx(), req)
	if err != nil {
		return t.recallType, nil, err
	}
	zrecallRes := &serving.RecallResponse{}
	if err := proto.Unmarshal(res, zrecallRes); err != nil {
		return t.recallType, nil, err
	}
	itemList := parseZRecallResponse(zrecallRes, t.recallNum)
	return t.recallType, itemList, nil
}

func (t *ZRecallImpl) buildRequest(_ *macro.Env, ctx *macro.Context, _ *macro.User) []byte {
	req := &serving.RecallRequest{
		LogLevel: 0,
		RequestContent: &feature.ContentInfo{
			ZplusSearchContent: &content1.ZplusSearch{
				Content: &content1.ZplusSearchItem{
					Vector_128D: &common.Vector{
						Values: ParseFloat64ToFloat32(ctx.QueryInfo().BertEmbedding_128d),
					},
				},
			},
		},
	}
	btsReq, err := proto.Marshal(req)
	if err != nil {
		return []byte{}
	}
	return btsReq
}

func parseZRecallResponse(res *serving.RecallResponse, recallNum int) macro.ItemList {
	itemList := make(macro.ItemList, 0, 512)
	contentHash := make(map[string]interface{}, 512)

	for _, res := range res.GetRecallerResult() {
		items := res.GetItem()
		for _, item := range items {
			tye := macro.ContentType_ANSWER
			if item.GetId().GetDocType() == content.DocType_Article {
				tye = macro.ContentType_POST
			}

			key := fmt.Sprintf("%v_%v", item.GetId().GetId(), tye)
			if _, ok := contentHash[key]; ok {
				continue
			}
			itemBuilder := macro.ItemBuilder()
			itemBuilder.WithContentID(item.GetId().GetId())
			itemBuilder.WithContentType(tye)
			itemBuilder.WithScore(item.GetScore())
			itemBuilder.WithContentUnit(&macro.ContentUnit{ContentID: item.GetId().GetId(), ContentType: tye})
			itemList = append(itemList, itemBuilder.Build())
			contentHash[key] = struct{}{}
		}
	}

	if recallNum != 0 && len(itemList) > recallNum {
		return itemList[0:recallNum]
	}
	return itemList
}

func ParseFloat64ToFloat32(in []float64) []float32 {
	out := make([]float32, 0, len(in))
	for _, v := range in {
		out = append(out, float32(v))
	}
	return out
}
