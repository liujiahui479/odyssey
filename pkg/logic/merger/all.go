package merger

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe/config"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"github.com/chenyanchen/db"
	"github.com/duke-git/lancet/datetime"
	"golang.org/x/exp/maps"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

const (
	recallCnt        = 1 << 14
	BudgetSwitchOpen = 1
)

type allMerger struct {
	budgetSwitch   int
	creativeKV     db.KV[string, *model.CreativeInfo]
	promotionKV    db.KV[string, *model.PromotionInfo]
	contentKV      db.KV[string, []string]
	lbCreativeKV   db.KV[int64, *model.LBCreativeInfo]
	contentTypeMap map[macro.ContentType]string
}

func NewAllMerger(ckv db.KV[string, *model.CreativeInfo],
	pkv db.KV[string, *model.PromotionInfo],
	ctkv db.KV[string, []string],
	lbckv db.KV[int64, *model.LBCreativeInfo],
) *allMerger {
	return &allMerger{
		budgetSwitch: config.GetInt("self_budget_switch", 0),
		creativeKV:   ckv,
		promotionKV:  pkv,
		contentKV:    ctkv,
		lbCreativeKV: lbckv,
		contentTypeMap: map[macro.ContentType]string{
			macro.ContentType_UNKNOWN:  "unknown",
			macro.ContentType_ANSWER:   "answer",
			macro.ContentType_POST:     "post",
			macro.ContentType_QUESTION: "question",
			macro.ContentType_ZVIDEO:   "zvideo",
		},
	}
}

func (m *allMerger) Prepare() error { return nil }
func (m *allMerger) Destroy() error { return nil }

func (m *allMerger) typ(t macro.ContentType) string {
	return m.contentTypeMap[t]
}

func (m *allMerger) key(item *macro.Item) string {
	return m.typ(item.ContentType()) + ":" + strconv.FormatInt(item.ContentID(), 10)
}

func (m *allMerger) fillBudgetLevel(env *macro.Env, ctx *macro.Context, ci *model.CreativeInfo, pi *model.PromotionInfo) {
	ctxZl, _ := model.GetContext(ctx)

	if m.budgetSwitch == BudgetSwitchOpen {
		currentDate := datetime.GetNowDate()
		if currentSL, ok := pi.ServingLevels[currentDate]; ok {
			pi.ServingLevel = int8(currentSL)
		}
		if currentZocaSL, ok := pi.ZocaServingLevels[currentDate]; ok {
			pi.ZocaServingLevel = int8(currentZocaSL)
		}
	}

	if !model.IsLowBudgetChannel(ctxZl.Channel.LowBudget) {
		return
	}

	c, err := m.lbCreativeKV.Get(env.Ctx(), ci.CreativeID)
	if err != nil {
		return
	}
	t := time.Now().Unix()
	if t <= c.Expire {
		pi.PreciseServingLevel = int8(c.PreciseServingLevel)
	} else {
		pi.PreciseServingLevel = 0
	}
}

func (m *allMerger) getBudgetLevel(ctx *macro.Context, pi *model.PromotionInfo) (int8, int8) {
	ctxZl, _ := model.GetContext(ctx)
	switch {
	case pi.TrafficSource == model.TrafficSourceOutside, model.IsInsideBudget(ctxZl.Channel.BudgetLevel):
		return pi.ServingLevel, 0
	case model.IsLowBudgetChannel(ctxZl.Channel.LowBudget) &&
		pi.ServingLevel < model.XgFqQuit &&
		pi.ZocaServingLevel == model.XgZocaFqQuit:
		return model.XgFqQuit, pi.PreciseServingLevel
	default:
		level := int64(pi.ZocaServingLevel) - (ctxZl.Channel.BudgetLevel-2)*4
		switch {
		case level <= 0:
			level = 0
		case level > 4:
			level = 4
		}
		return max(pi.ServingLevel, int8(level)), 0
	}
}

func (m *allMerger) forward(env *macro.Env, ctx *macro.Context, item *macro.Item, key string) (macro.ItemList, error) {
	ctxZl, _ := model.GetContext(ctx)
	results, err := m.contentKV.Get(env.Ctx(), key)
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("the creative of content:%s is invalid", key)
	}

	vals := make(macro.ItemList, 0, len(results))
	for _, r := range results {
		item = item.DeepMemCopy()

		ci, errc := m.creativeKV.Get(env.Ctx(), r)
		if errc != nil {
			log.Warnf(env.Ctx(), "creative: %s query failed: %v", r, errc)
			continue
		}

		pi, errp := m.promotionKV.Get(env.Ctx(), ci.PID)
		if errp != nil {
			log.Warnf(env.Ctx(), "promotion: %s query failed: %v", ci.PID, errp)
			continue
		}

		pi.AdBidPrice = pi.BidPrice

		m.fillBudgetLevel(env, ctx, ci, pi)
		sl, psl := m.getBudgetLevel(ctx, pi)
		cp := &model.CP{CI: ci, PI: pi}

		zoneIDs := make([]string, 0, len(pi.ZoneIDMap))
		for id := range pi.ZoneIDMap {
			zoneIDs = append(zoneIDs, strconv.FormatInt(id, 10))
		}

		var bidFactorZoca model.ZoneBidFactor
		if v, ok := pi.BidFactors[model.ZoneID]; ok {
			bidFactorZoca = v
		}

		model.SetItemContext(item, &model.ItemContext{
			ZocaServingLevel:    sl,
			PreciseServingLevel: psl,
			BidDiscountFactor:   1.0,
			ContentKey:          key,
			CP:                  cp,
			CreativeMeta:        convertCreativeMeta(pi),
			PredictCTR:          max(model.DefaultPredictCTR, item.Score()),
			ChannelContentStat: model.ContentStat{
				DocStat:            &model.ContentStats{},
				CustStat:           &model.ContentStats{},
				IndustryStat:       &model.ContentStats{},
				IndustryParentStat: &model.ContentStats{},
				AllStat:            &model.ContentStats{},
			},
			InternalContentStat: model.ContentStat{
				DocStat:            &model.ContentStats{},
				CustStat:           &model.ContentStats{},
				IndustryStat:       &model.ContentStats{},
				IndustryParentStat: &model.ContentStats{},
				AllStat:            &model.ContentStats{},
			},
			PcvrStat:         &model.ScoreStats{},
			Lambda:           1.0,
			EcpmBoost:        1.0,
			BF:               1.0,
			JfbGtMaxJfb:      true,
			Tags:             make(map[string][]int64),
			SelectedPluginID: "",
			ZoneIDs:          zoneIDs,
			BidFactorZoca:    bidFactorZoca,
		})

		if pi.EcpcStatus == 1 {
			item.SetBootFactor(10.0)
		}

		item.SetCps(cp)
		item.SetCreativeID(ci.CreativeID)
		env.GF().Increament("zplus-odyssey.recall.channel.%d.creative.%d.count", ctxZl.Channel.ID, item.CreativeID())
		vals = append(vals, item)
	}
	return vals, nil
}

func convertCreativeMeta(pi *model.PromotionInfo) *model.CreativeMeta {
	meta := &model.CreativeMeta{
		CustID:          pi.AdvertiserID,
		UserIndustryID:  pi.UserIndustryID,
		TrafficSource:   int64(pi.TrafficSource),
		Price:           int64(pi.BidPrice),
		IsSet:           true,
		MediaTypeIds:    maps.Keys(pi.MediaTypeMap),
		BidType:         int64(pi.CostType),
		OcpxGoal:        pi.OcpxGoal,
		OcpcStatus:      int64(pi.OcpxType),
		ConversionPrice: int64(pi.OcpxPrice),
		ShouldOcpc:      false,
		ShouldCpcToOcpc: false,
	}

	if pi.CostType == 5 && pi.OcpxType == 1 && pi.OcpxGoal == 15 && pi.OcpxPrice > 0 {
		meta.ShouldOcpc = true
	}

	if pi.TrafficSource == 1 && (pi.CostType == 0 || pi.OcpxType == 0 || pi.OcpxGoal != 15) && !meta.ShouldOcpc {
		meta.ShouldCpcToOcpc = true
	}

	return meta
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

func (m *allMerger) Process(env *macro.Env, ctx *macro.Context,
	_ *macro.User, items macro.ItemPair,
) (macro.ItemList, error) {
	tmp := make(macro.ItemList, 0, recallCnt)
	u := make(map[macro.ContentUnit]*macro.Item)
	for rt, its := range items {
		for _, it := range its {
			if val, ok := u[*it.ContentUnit()]; !ok {
				u[*it.ContentUnit()] = it
				it.SetRecallType([]macro.RecallType{rt})
				tmp = append(tmp, it)
			} else {
				val.AddRecallType(rt)
			}
		}
	}

	result := make(macro.ItemList, 0, len(tmp))
	for _, item := range tmp {

		newItem := item.DeepMemCopy()

		if slices.Contains(newItem.RecallType(), macro.RecallType_WhiteList) {
			newItem.SetRecallType([]macro.RecallType{macro.RecallType_WhiteList})
		} else if slices.Contains(newItem.RecallType(), macro.RecallType_AllRecall) {
			newItem.SetRecallType([]macro.RecallType{macro.RecallType_AllRecall})
		}

		key := m.key(newItem)
		its, err := m.forward(env, ctx, newItem, key)
		if err != nil {
			log.Warnf(env.Ctx(), "get forward data error:%+v", err)
			continue
		}
		result = append(result, its...)
	}

	return result, nil
}

func (m *allMerger) Fallback(*macro.Env, *macro.Context, *macro.User, macro.ItemPair) (macro.ItemList, error) {
	return nil, errors.New("fallback not implemented")
}
