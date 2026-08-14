package merger

import (
	"errors"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
)

type fixedMerger struct{}

func NewFixedMerger() *fixedMerger {
	return &fixedMerger{}
}

func (m *fixedMerger) Prepare() error { return nil }
func (m *fixedMerger) Destroy() error { return nil }

func (m *fixedMerger) Process(env *macro.Env, _ *macro.Context,
	_ *macro.User, items macro.ItemPair,
) (macro.ItemList, error) {
	result := make(macro.ItemList, 0, len(items))
	for _, list := range items {
		result = append(result, list...)
	}

	return result, nil
}

func (m *fixedMerger) Fallback(*macro.Env, *macro.Context, *macro.User, macro.ItemPair) (macro.ItemList, error) {
	return nil, errors.New("fallback not implemented")
}
