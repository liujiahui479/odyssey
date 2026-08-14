package bidlogic

import (
	"math"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type bonus struct {
	channelBlacklist string
	boostWhitelist   float64
}

// Deprecated: 应业务方要求下线功能，保利润率，当前不做功于插件成本.
func NewBonus() *bonus {
	boost, _ := strconv.ParseFloat(config.GetString("whitelist_bonus_boost", "1.0"), 64)
	return &bonus{
		channelBlacklist: config.GetString("bonus_black_channels", ""),
		boostWhitelist:   boost,
	}
}

func (f *bonus) Prepare() error { return nil }
func (f *bonus) Destroy() error { return nil }

func (f *bonus) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	c, _ := model.GetContext(ctx)

	for _, item := range items {
		if item.RecallType()[0] != macro.RecallType_WhiteList &&
			strings.Contains(f.channelBlacklist, strconv.FormatInt(c.Channel.ID, 10)) {

			continue
		}

		ic, _ := model.GetItemContext(item)
		bonus := c.Channel.BonusFactor * ic.PredictCTR * math.Pow(ic.PredictCVR, c.Channel.BonusCvrPower)

		if c.Channel.BonusStrategy == BonusStrategyHalf {

			if ic.PcvrStat.Count >= 500 && ic.PredictCVR <= ic.PcvrStat.Mean() {
				bonus = 0
			}
		}

		if item.RecallType()[0] == macro.RecallType_WhiteList {
			bonus *= f.boostWhitelist
		}

		if bonusUpperBounder := c.Channel.BonusUpperBounder; bonus > bonusUpperBounder {
			ic.Allowance = bonusUpperBounder
		} else {
			ic.Allowance = bonus
		}
	}

	return nil
}

func (f *bonus) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}
