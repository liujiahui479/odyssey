package merger

import (
	"context"
	"fmt"
	"testing"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/ad-engine/framework/tools/gf"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"github.com/chenyanchen/db"
	"github.com/duke-git/lancet/datetime"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type mockForward[K comparable, V any] struct {
	data map[K]V
}

func NewMockForward[K comparable, V any]() (db.KV[K, V], error) {
	return &mockForward[K, V]{
		data: map[K]V{},
	}, nil
}

func (c *mockForward[K, V]) Get(ctx context.Context, k K) (v V, err error) {
	var res V
	if v, ok := c.data[k]; ok {
		return v, nil
	}
	return res, fmt.Errorf("key not found %+v", k)
}

func (c *mockForward[K, V]) Set(ctx context.Context, k K, v V) error {
	c.data[k] = v
	return nil
}

func (c *mockForward[K, V]) Del(ctx context.Context, k K) error {
	return nil
}

type AllMergerTestSuite struct {
	suite.Suite
	a *allMerger
}

func TestAllMergerTestSuite(t *testing.T) {
	suite.Run(t, new(AllMergerTestSuite))
}

func (t *AllMergerTestSuite) SetupTest() {
	ckv, _ := NewMockForward[string, *model.CreativeInfo]()
	pkv, _ := NewMockForward[string, *model.PromotionInfo]()
	ctkv, _ := NewMockForward[string, []string]()
	lbkv, _ := NewMockForward[int64, *model.LBCreativeInfo]()
	t.a = NewAllMerger(ckv, pkv, ctkv, lbkv)
	t.MockData()
}

func (t *AllMergerTestSuite) MockData() {
	ctx := context.Background()
	_ = t.a.contentKV.Set(ctx, "answer:1", []string{"ct:1", "ct:2"})
	_ = t.a.contentKV.Set(ctx, "post:1", []string{"ct:3", "ct:4"})
	_ = t.a.creativeKV.Set(ctx, "ct:1", &model.CreativeInfo{
		ID:         "ct:1",
		PID:        "pt:1",
		CreativeID: 1,
	})
	_ = t.a.creativeKV.Set(ctx, "ct:2", &model.CreativeInfo{
		ID:         "ct:2",
		PID:        "pt:2",
		CreativeID: 2,
	})
	_ = t.a.creativeKV.Set(ctx, "ct:3", &model.CreativeInfo{
		ID:         "ct:3",
		PID:        "pt:3",
		CreativeID: 3,
	})
	_ = t.a.creativeKV.Set(ctx, "ct:4", &model.CreativeInfo{
		ID:         "ct:4",
		PID:        "pt:4",
		CreativeID: 4,
	})
	_ = t.a.promotionKV.Set(ctx, "pt:1", &model.PromotionInfo{
		ID: "pt:1",
	})
	_ = t.a.promotionKV.Set(ctx, "pt:3", &model.PromotionInfo{
		ID: "pt:3",
	})
	_ = t.a.promotionKV.Set(ctx, "pt:4", &model.PromotionInfo{
		ID: "pt:4",
	})
}

func (t *AllMergerTestSuite) TestKey() {
	item := macro.ItemBuilder().
		WithContentType(macro.ContentType_ANSWER).
		WithContentID(1).
		Build()
	assert.Equal(t.T(), "answer:1", t.a.key(item))

	item = macro.ItemBuilder().
		WithContentType(macro.ContentType_QUESTION).
		WithContentID(123).
		Build()
	assert.Equal(t.T(), "question:123", t.a.key(item))
}

func (t *AllMergerTestSuite) TestTyp() {
	assert.Equal(t.T(), "question", t.a.typ(macro.ContentType_QUESTION))
	assert.Equal(t.T(), "answer", t.a.typ(macro.ContentType_ANSWER))
}

func (t *AllMergerTestSuite) TestConvertContentType() {
	assert.Equal(t.T(), content.DocType_Question, convertContentType(macro.ContentType_QUESTION))
}

func (t *AllMergerTestSuite) TestGetBudgetLevel() {
	ctx := macro.ContextBuilder().Build()
	model.SetContext(ctx, &model.Context{
		Channel: &model.Channel{
			BudgetLevel: 4,
			LowBudget:   "0",
		},
	})

	pi := &model.PromotionInfo{
		TrafficSource:    model.TrafficSourceOutside,
		ServingLevel:     2,
		ZocaServingLevel: 3,
	}

	sl, psl := t.a.getBudgetLevel(ctx, pi)
	assert.Equal(t.T(), 2, int(sl))
	assert.Equal(t.T(), 0, int(psl))

	pi = &model.PromotionInfo{
		ServingLevel:     2,
		ZocaServingLevel: 11,
	}

	sl, psl = t.a.getBudgetLevel(ctx, pi)
	assert.Equal(t.T(), 3, int(sl))
	assert.Equal(t.T(), 0, int(psl))

	model.SetContext(ctx, &model.Context{
		Channel: &model.Channel{
			BudgetLevel: 9999,
			LowBudget:   "0",
		},
	})

	sl, psl = t.a.getBudgetLevel(ctx, pi)
	assert.Equal(t.T(), 2, int(sl))
	assert.Equal(t.T(), 0, int(psl))

	model.SetContext(ctx, &model.Context{
		Channel: &model.Channel{
			BudgetLevel: 4,
			LowBudget:   "1",
		},
	})
	pi = &model.PromotionInfo{
		ServingLevel:        2,
		ZocaServingLevel:    76,
		PreciseServingLevel: 1,
	}

	sl, psl = t.a.getBudgetLevel(ctx, pi)
	assert.Equal(t.T(), 4, int(sl))
	assert.Equal(t.T(), 1, int(psl))
}

func (t *AllMergerTestSuite) TestProcess() {
	env := macro.EnvBuilder().WithCtx(context.Background()).WithGF(gf.NewGF()).Build()
	ctx := macro.ContextBuilder().Build()
	model.SetContext(ctx, &model.Context{
		Channel: &model.Channel{
			LowBudget: "0",
		},
	})
	item1 := macro.ItemBuilder().
		WithContentID(1).
		WithContentType(1).
		WithContentUnit(&macro.ContentUnit{
			ContentID:   1,
			ContentType: 1,
		}).
		Build()
	item2 := macro.ItemBuilder().
		WithContentID(2).
		WithContentType(1).
		WithContentUnit(&macro.ContentUnit{
			ContentID:   2,
			ContentType: 1,
		}).
		Build()
	item3 := macro.ItemBuilder().
		WithContentID(1).
		WithContentType(2).
		WithContentUnit(&macro.ContentUnit{
			ContentID:   1,
			ContentType: 2,
		}).
		Build()
	item4 := macro.ItemBuilder().
		WithContentID(2).
		WithContentType(2).
		WithContentUnit(&macro.ContentUnit{
			ContentID:   2,
			ContentType: 2,
		}).
		Build()

	items := map[macro.RecallType]macro.ItemList{
		macro.RecallType_AllRecall: []*macro.Item{item1, item2, item3},
		macro.RecallType_TagFollow: []*macro.Item{item4, item2},
		macro.RecallType_WhiteList: []*macro.Item{item1},
	}
	res, _ := t.a.Process(env, ctx, nil, items)
	assert.Len(t.T(), res, 3)
}

func (t *AllMergerTestSuite) TestForward() {
	env := macro.EnvBuilder().WithCtx(context.Background()).WithGF(gf.NewGF()).Build()
	ctx := macro.ContextBuilder().Build()
	model.SetContext(ctx, &model.Context{
		Channel: &model.Channel{
			LowBudget: "0",
		},
	})
	item := macro.ItemBuilder().Build()
	res, _ := t.a.forward(env, ctx, item, "answer:1")
	assert.Len(t.T(), res, 1)
}

func (t *AllMergerTestSuite) TestFillBudgetLevel() {
	ctx := macro.ContextBuilder().Build()
	model.SetContext(ctx, &model.Context{
		Channel: &model.Channel{
			LowBudget: "0",
		},
	})
	pi := &model.PromotionInfo{
		ServingLevel:     2,
		ZocaServingLevel: 76,
		ServingLevels: map[string]int{
			datetime.GetNowDate():                               3,
			datetime.AddDay(time.Now(), 1).Format("2006-01-02"): 2,
		},
		ZocaServingLevels: map[string]int{
			datetime.GetNowDate():                               11,
			datetime.AddDay(time.Now(), 1).Format("2006-01-02"): 15,
		},
	}
	t.a.fillBudgetLevel(nil, ctx, nil, pi)
	assert.Equal(t.T(), 2, int(pi.ServingLevel))
	assert.Equal(t.T(), 76, int(pi.ZocaServingLevel))

	model.SetContext(ctx, &model.Context{
		Channel: &model.Channel{
			LowBudget: "0",
		},
	})
	t.a.budgetSwitch = 1

	t.a.fillBudgetLevel(nil, ctx, nil, pi)
	assert.Equal(t.T(), 3, int(pi.ServingLevel))
	assert.Equal(t.T(), 11, int(pi.ZocaServingLevel))

	model.SetContext(ctx, &model.Context{
		Channel: &model.Channel{
			LowBudget: "1",
		},
	})
	env := macro.EnvBuilder().Build()
	ci := &model.CreativeInfo{
		CreativeID: 1,
	}
	t.a.fillBudgetLevel(env, ctx, ci, pi)
	assert.Equal(t.T(), 0, int(pi.PreciseServingLevel))

	_ = t.a.lbCreativeKV.Set(
		context.Background(),
		1,
		&model.LBCreativeInfo{
			PreciseServingLevel: 2,
			Expire:              time.Now().Unix() - 10,
		})

	t.a.fillBudgetLevel(env, ctx, ci, pi)
	assert.Equal(t.T(), 0, int(pi.PreciseServingLevel))

	_ = t.a.lbCreativeKV.Set(
		context.Background(),
		1,
		&model.LBCreativeInfo{
			PreciseServingLevel: 2,
			Expire:              time.Now().Unix() + 10,
		})

	t.a.fillBudgetLevel(env, ctx, ci, pi)
	assert.Equal(t.T(), 2, int(pi.PreciseServingLevel))
}
