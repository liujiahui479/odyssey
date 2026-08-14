package rank

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
)

func Test_randomTruncatePrerank_Process(t *testing.T) {
	ranker := NewRandomTruncatePrerank(5)
	items := make(macro.ItemList, 10)
	items, _ = ranker.Process(nil, nil, nil, items)
	assert.Equal(t, len(items), 5)

	items = make(macro.ItemList, 3)
	items, _ = ranker.Process(nil, nil, nil, items)
	assert.Equal(t, len(items), 3)
}
