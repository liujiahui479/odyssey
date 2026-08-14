package recall

import (
	"errors"

	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type fixedRecaller struct{}

func NewFixedRecaller() *fixedRecaller {
	return &fixedRecaller{}
}

func (r *fixedRecaller) Prepare() error { return nil }
func (r *fixedRecaller) Destroy() error { return nil }

func (r *fixedRecaller) Process(*macro.Env, *macro.Context, *macro.User) (macro.RecallType, macro.ItemList, error) {
	//nolint:gomnd // 1234, 5678, 91011, 131415 are just example values
	item := macro.ItemBuilder().
		WithContentID(1234).
		WithContentType(macro.ContentType_ANSWER).
		WithContentUnit(&macro.ContentUnit{
			ContentID:   1234,
			ContentType: macro.ContentType_ANSWER,
		}).
		WithBid(12.34).
		WithIndustryID(5678).
		WithCreativeID(91011).
		WithAllowance(0.1).
		WithBootFactor(0.2).
		WithAuthorID(131415).
		WithCtr(0.3).
		Build()
	item.SetCps(&model.CP{
		CI: &model.CreativeInfo{},
		PI: &model.PromotionInfo{
			AgentID: 13,
		},
	})
	return macro.RecallType_Bid, macro.ItemList{item}, nil
}

func (r *fixedRecaller) Fallback(*macro.Env, *macro.Context, *macro.User) (macro.RecallType, macro.ItemList, error) {
	return macro.RecallType_Unknown, nil, errors.New("fallback not implemented")
}
