package recall

import (
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	odypb "git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type reqRecaller struct{}

func NewReqRecall() *reqRecaller {
	return &reqRecaller{}
}

func (r *reqRecaller) Prepare() error { return nil }

func (r *reqRecaller) Destroy() error { return nil }

func (r *reqRecaller) Process(_ *macro.Env, ctx *macro.Context, _ *macro.User) (macro.RecallType, macro.ItemList, error) {
	var contents []*odypb.ContentInfo
	if req, ok := ctx.PromotionParam().(*odypb.GetPromotionContentsRequest); ok {
		contents = req.GetContents()
	}

	return macro.RecallType_Valid, r.contents2Items(contents), nil
}

func (r *reqRecaller) Fallback(_ *macro.Env, _ *macro.Context, _ *macro.User) (macro.RecallType, macro.ItemList, error) {
	return macro.RecallType_Valid, macro.ItemList{}, nil
}

func (r *reqRecaller) contents2Items(contents []*odypb.ContentInfo) macro.ItemList {
	if len(contents) == 0 {
		return macro.ItemList{}
	}
	res := make([]*macro.Item, 0, len(contents))
	for _, content := range contents {
		item := macro.ItemBuilder().WithCreativeID(content.DynamicId).WithContentID(content.ContentId).WithContentType(macro.ContentType(content.ContentType)).WithScore(content.SearchScore).WithContentUnit(&macro.ContentUnit{
			ContentID:   content.ContentId,
			ContentType: macro.ContentType(content.ContentType),
		}).Build()
		contentIDType := strings.Join([]string{strconv.FormatInt(int64(content.ContentType.Number()), 10), strconv.FormatInt(content.ContentId, 10)}, ":")
		ci := &model.CreativeInfo{
			ID:         contentIDType,
			CreativeID: content.DynamicId,
			Content:    contentIDType,
		}
		pi := &model.PromotionInfo{}
		cp := &model.CP{CI: ci, PI: pi}
		item.SetCps(cp)
		model.SetItemContext(item, &model.ItemContext{
			CP:           cp,
			CreativeMeta: &model.CreativeMeta{},
			BidPrice:     100,
		})
		item.SetRecallType([]macro.RecallType{macro.RecallType_Valid})
		res = append(res, item)
	}

	return res
}
