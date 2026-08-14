package recall

import (
	"errors"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/rand"
)

type lowBudgetRecaller struct {
	rawSize  int
	recallKV db.KV[string, macro.ItemList]
}

func NewLowBudgetRecaller(rawSize int, rkv db.KV[string, macro.ItemList]) (*lowBudgetRecaller, error) {
	if rawSize == 0 {
		rawSize = defaultLowBudgetLimit
	}
	return &lowBudgetRecaller{
		rawSize:  rawSize,
		recallKV: rkv,
	}, nil
}

func (lb *lowBudgetRecaller) Prepare() error { return nil }
func (lb *lowBudgetRecaller) Destroy() error { return nil }
func (lb *lowBudgetRecaller) rands(contents []*macro.Item) []*macro.Item {
	startTime := time.Now()
	defer func() {
		statsd.Timing("zplus-odysset.time.recall.lowbudget", time.Since(startTime))
	}()
	size := len(contents)
	if len(contents) > lb.rawSize && lb.rawSize != defaultLowBudgetUnLimit {
		size = lb.rawSize
	}

	r := rand.GetRand()
	defer rand.PutRand(r)

	l := r.Perm(len(contents))
	newContents := make([]*macro.Item, size)
	for i := 0; i < size; i++ {
		newContents[i] = contents[l[i]]
	}
	return newContents
}

func (lb *lowBudgetRecaller) Process(env *macro.Env, ctx *macro.Context, _ *macro.User) (macro.RecallType, macro.ItemList, error) {
	startTime := time.Now()
	defer func() {
		statsd.Timing("zplus-odysset.time.recall.lowbudgetall", time.Since(startTime))
	}()
	c, _ := model.GetContext(ctx)
	lowBudget := model.GetExtraValue(c.Request, "channel_low_budget", "0")
	date := time.Now().Format(dateFormat)
	isCost := lb.isCost(lowBudget)
	switch lowBudget {
	case "1", "2":
		var err error
		var src macro.ItemList
		if isCost {
			src, err = lb.recallKV.Get(env.Ctx(), redisKeyLowBudgetCostPrefix+date)
		} else {
			src, err = lb.recallKV.Get(env.Ctx(), redisKeyLowBudgetFreePrefix+date)
		}
		if err != nil {
			return macro.RecallType_TagFollow, nil, err
		}

		return macro.RecallType_TagFollow, lb.rands(src), nil
	default:
		return macro.RecallType_TagFollow, nil, nil
	}
}

func (lb *lowBudgetRecaller) isCost(lowBudget string) bool {
	var cost bool
	if lowBudget == "1" {
		cost = true
	} else if lowBudget == "2" {
		cost = false
	}
	return cost
}

func (lb *lowBudgetRecaller) Fallback(*macro.Env, *macro.Context, *macro.User) (macro.RecallType, macro.ItemList, error) {
	return macro.RecallType_TagFollow, nil, errors.New("fallback not implemented")
}
