package rank

import (
	"math/rand"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
)

type randomTruncatePrerank struct {
	limit int
}

func NewRandomTruncatePrerank(limit int) *randomTruncatePrerank {
	return &randomTruncatePrerank{
		limit: limit,
	}
}

func (r *randomTruncatePrerank) Prepare() error { return nil }
func (r *randomTruncatePrerank) Destroy() error { return nil }

func (r *randomTruncatePrerank) Process(
	env *macro.Env,
	_ *macro.Context,
	_ *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	rawSize := len(items)
	if rawSize <= r.limit {
		return items, nil
	}

	rand.Shuffle(rawSize, func(i, j int) {
		items[i], items[j] = items[j], items[i]
	})
	return items[:r.limit], nil
}

func (r *randomTruncatePrerank) Fallback(_ *macro.Env, _ *macro.Context, _ *macro.User, items macro.ItemList) (macro.ItemList, error) {
	return items, nil
}
