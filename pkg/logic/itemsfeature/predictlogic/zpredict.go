package predictlogic

import (
	"fmt"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	fSC "git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/contentdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

func fillResult(resp *serving.PredictResponse, items macro.ItemList) {
	for _, result := range resp.GetResult() {
		id := result.GetId()

		matchedItems := lo.Filter(items, func(i *macro.Item, _ int) bool {
			return i.ContentID() == id.GetId() && i.ContentType() == contentdb.RevertContentType(id.GetDocType())
		})
		if len(matchedItems) == 0 {
			continue
		}
		scores := result.GetTaskScore()
		for _, item := range matchedItems {

			itemCtx, ok := model.GetItemContext(item)
			if !ok {
				continue
			}
			itemCtx.PredictCTR = scores["pCTR"]
		}
	}
}

func fillCvrResult(resp *serving.PredictResponse, items macro.ItemList) {
	for _, result := range resp.GetResult() {
		id := result.GetId()

		matchedItems := lo.Filter(items, func(i *macro.Item, _ int) bool {
			return i.ContentID() == id.GetId() && i.ContentType() == contentdb.RevertContentType(id.GetDocType())
		})
		if len(matchedItems) == 0 {
			continue
		}
		scores := result.GetTaskScore()
		for _, item := range matchedItems {

			itemCtx, ok := model.GetItemContext(item)
			if !ok {
				continue
			}
			itemCtx.PredictCVR = scores["pCVR"]
			itemCtx.PredictFR = scores["pFR"]
		}
	}
}

func BuildFeatureSet(ctx *macro.Context, user *macro.User, items macro.ItemList) (*feature.FeatureSet, error) {
	userCtx, ok := model.GetUser(user)
	if !ok {
		return nil, fmt.Errorf("user not found")
	}
	zlCtx, ok := model.GetContext(ctx)
	if !ok {
		return nil, fmt.Errorf("context not found")
	}
	contents := make([]*feature.ContentInfo, 0, len(items))
	for _, item := range items {
		itemCtx, ok := model.GetItemContext(item)
		if !ok {
			continue
		}
		if itemCtx.Feature == nil {
			itemCtx.Feature = &feature.ContentInfo{
				Ai: &content.ContentProfile{
					DocIdentity: &content.DocIdentity{
						DocType: convertContentType(item.ContentType()),
						Id:      item.ContentID(),
					},
				},
				ZleagueContent: &fSC.ZleagueContent{},
			}
		}
		contents = append(contents, itemCtx.Feature)
	}

	return &feature.FeatureSet{
		User:             userCtx.Feature,
		Context:          zlCtx.Feature,
		CandidateContent: contents,
	}, nil
}

func convertContentType(t macro.ContentType) content.DocType_Type {
	switch t {
	case macro.ContentType_QUESTION:
		return content.DocType_Question
	case macro.ContentType_ANSWER:
		return content.DocType_Answer
	case macro.ContentType_POST:
		return content.DocType_Article
	case macro.ContentType_ZVIDEO:
		return content.DocType_ZVideo
	}
	return content.DocType_Unknown
}
