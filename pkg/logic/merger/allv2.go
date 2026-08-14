package merger

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	towerModel "git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe/config"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"github.com/chenyanchen/db"
	"github.com/duke-git/lancet/datetime"
	"golang.org/x/exp/maps"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type allv2Merger struct {
	budgetSwitch   int
	contentTypeMap map[macro.ContentType]string
	cpDB           db.KV[towerModel.FrameUniqueID, []*promotion.CreativePromotion]
	lbCreativeDB   db.KV[int64, *model.LBCreativeInfo]
}

func NewAllv2Merger(
	cpDB db.KV[towerModel.FrameUniqueID, []*promotion.CreativePromotion],
	lbCreativeDB db.KV[int64, *model.LBCreativeInfo],
) *allv2Merger {
	return &allv2Merger{
		budgetSwitch: config.GetInt("self_budget_switch", 0),
		contentTypeMap: map[macro.ContentType]string{
			macro.ContentType_UNKNOWN:  "unknown",
			macro.ContentType_ANSWER:   "answer",
			macro.ContentType_POST:     "post",
			macro.ContentType_QUESTION: "question",
			macro.ContentType_ZVIDEO:   "zvideo",
		},
		cpDB:         cpDB,
		lbCreativeDB: lbCreativeDB,
	}
}

func (m *allv2Merger) Prepare() error { return nil }
func (m *allv2Merger) Destroy() error { return nil }

func (m *allv2Merger) towerKey(item *macro.Item) towerModel.FrameUniqueID {
	return towerModel.FrameUniqueID{
		DocType: m.convertContentType(item.ContentType()),
		Id:      item.ContentID(),
	}
}

func (m *allv2Merger) typ(t macro.ContentType) string {
	return m.contentTypeMap[t]
}

func (m *allv2Merger) key(item *macro.Item) string {
	return m.typ(item.ContentType()) + ":" + strconv.FormatInt(item.ContentID(), 10)
}

func (m *allv2Merger) fillBudgetLevel(env *macro.Env, ctx *macro.Context, ci *model.CreativeInfo, pi *model.PromotionInfo) {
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

	c, err := m.lbCreativeDB.Get(env.Ctx(), ci.CreativeID)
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

func (m *allv2Merger) getBudgetLevel(ctx *macro.Context, pi *model.PromotionInfo) (int8, int8) {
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

func (m *allv2Merger) forward(env *macro.Env, ctx *macro.Context, item *macro.Item, key towerModel.FrameUniqueID) (macro.ItemList, error) {
	ctxZl, _ := model.GetContext(ctx)
	results, err := m.cpDB.Get(env.Ctx(), key)
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("the creative of content:%v is invalid", key)
	}

	vals := make(macro.ItemList, 0, len(results))
	for _, r := range results {
		item = item.DeepMemCopy()

		ci := m.convertCreative(r.Creative())

		pi := m.convertPromotion(r.Promotion())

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
			ContentKey:          m.key(item),
			CP:                  cp,
			CreativeMeta:        m.convertCreativeMeta(pi),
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

func (m *allv2Merger) convertCreativeMeta(pi *model.PromotionInfo) *model.CreativeMeta {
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

func (m *allv2Merger) convertContentType(t macro.ContentType) content.DocType_Type {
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

func (m *allv2Merger) Process(env *macro.Env, ctx *macro.Context,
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

		key := m.towerKey(newItem)
		its, err := m.forward(env, ctx, newItem, key)
		if err != nil {
			log.Warnf(env.Ctx(), "get forward data error:%+v", err)
			continue
		}
		result = append(result, its...)
	}

	return result, nil
}

func (m *allv2Merger) Fallback(*macro.Env, *macro.Context, *macro.User, macro.ItemPair) (macro.ItemList, error) {
	return nil, errors.New("fallback not implemented")
}

func (m *allv2Merger) convertContentTypeToStr(t string) string {
	switch t {
	case "answer":
		return model.AnswerType
	case "post":
		return model.PostType
	case "zvideo":
		return model.ZVideoType
	case "pin":
		return model.PinType
	}
	return ""
}

func (m *allv2Merger) convertCreative(creative *promotion.Creative) *model.CreativeInfo {
	ci := &model.CreativeInfo{}

	ci.ID = creative.ID
	ci.PID = creative.PID
	ci.CreativeID = creative.CreativeID
	ci.UID = creative.UID
	ci.ContentGroupID = creative.ContentGroupID
	ci.Content = creative.Content
	ci.ContentID = creative.ContentID
	ci.AuthorID = creative.AuthorID
	ci.ContentType = m.convertContentTypeToStr(creative.ContentType)
	ci.Imps = creative.Imps
	ci.View = creative.View
	ci.Pv = creative.Pv
	ci.ViewTracks = creative.ViewTracks
	ci.ClickTracks = creative.ClickTracks
	ci.ValidTracks = creative.ValidTracks
	ci.ActivityInfo = creative.ActivityInfo
	ci.ContentPluginRelation = creative.ContentPluginRelation
	ci.ZmStatus = creative.ZmStatus
	ci.SimHashID = creative.SimHashID
	ci.QuestionID = creative.QuestionID
	ci.ContentAttachUID = creative.ContentAttachUID
	ci.Title = creative.Title
	ci.ClusterID = creative.ClusterID
	ci.ContentLandingURL = creative.ContentLandingURL
	ci.ParentID = creative.ParentID
	ci.BootState = creative.BootState
	ci.TagoreSecondLevels = creative.TagoreSecondLevels
	ci.ContentPluginDomainRelation = creative.ContentPluginDomainRelation
	ci.IsVideoAnswer = creative.IsVideoAnswer
	ci.PluginHasCallback = creative.PluginHasCallback
	ci.CheckBudget = creative.CheckBudget
	ci.IsBuySearchKeyword = creative.IsBuySearchKeyword
	ci.IsGoods = creative.IsGoods
	ci.Placement = creative.Placement
	ci.SearchWordRecall = creative.SearchWordRecall
	return ci
}

func (m *allv2Merger) convertPromotion(promotion *promotion.Promotion) *model.PromotionInfo {
	pi := &model.PromotionInfo{}

	pi.CostType = promotion.CostType
	pi.ServingLevel = promotion.ServingLevel
	pi.ZocaServingLevel = promotion.ZocaServingLevel
	pi.PreciseServingLevel = 0
	pi.Status = promotion.Status
	pi.Source = promotion.Source
	pi.TrafficSource = promotion.TrafficSource
	pi.OcpxType = promotion.OcpxType
	pi.ID = promotion.ID
	pi.PositionIDs = promotion.PositionIDs
	pi.TemplateName = promotion.TemplateName
	pi.AdvertiserID = promotion.AdvertiserID
	pi.AgentID = promotion.AgentID
	pi.CampID = promotion.CampID
	pi.AdID = promotion.AdID
	pi.ProductID = promotion.ProductID
	pi.ProductName = promotion.ProductName
	pi.StartTime = promotion.StartTime
	pi.EndTime = promotion.EndTime
	pi.PlanPv = promotion.PlanPv
	pi.BidPrice = promotion.BidPrice
	pi.SearchBidPrice = promotion.SearchBidPrice
	pi.AdBidPrice = promotion.AdBidPrice
	pi.AdSearchBidPrice = promotion.AdSearchBidPrice
	pi.ServingLevels = promotion.ServingLevels
	pi.ZocaServingLevels = promotion.ZocaServingLevels
	pi.BidFactors = m.convertBidFactors(promotion.BidFactors)
	pi.ContentTarget = promotion.ContentTarget
	pi.ZoneIDMap = promotion.ZoneIDMap
	pi.IndustryID = promotion.IndustryID
	pi.UserIndustryID = promotion.UserIndustryID
	pi.Budget = promotion.Budget
	pi.OcpxPrice = promotion.OcpxPrice
	pi.OcpxGoal = promotion.OcpxGoal
	pi.MediaTypeMap = promotion.MediaTypeMap
	pi.AreaTarget = m.convertAreaTarget(promotion.AreaTarget)
	pi.Targeting = m.convertTargeting(promotion.Targeting)
	pi.BootState = promotion.BootState
	pi.BootID = promotion.BootID
	pi.EcpcStatus = promotion.EcpcStatus
	pi.SearchUniversalAdvertising = promotion.SearchUniversalAdvertising

	return pi
}

func (m *allv2Merger) convertBidFactors(bidFactors map[int64]promotion.ZoneBidFactor) map[int64]model.ZoneBidFactor {

	convertedBidFactors := make(map[int64]model.ZoneBidFactor)

	for zoneID, bidFactorB := range bidFactors {

		convertedBidFactors[zoneID] = model.ZoneBidFactor{
			ZoneID: bidFactorB.ZoneID,
			Factor: bidFactorB.Factor,
			Valid:  bidFactorB.Valid,
		}
	}

	return convertedBidFactors
}

func (m *allv2Merger) convertAreaTarget(targetingB promotion.AreaTarget) model.AreaTarget {
	targetingA := model.AreaTarget{}
	targetingA.Area = targetingB.Area
	targetingA.LiveArea = targetingB.LiveArea
	return targetingA
}

func (m *allv2Merger) convertTargeting(targetingB promotion.Targeting) model.Targeting {
	targetingA := model.Targeting{}

	targetingA.Area = targetingB.Area
	targetingA.LiveArea = targetingB.LiveArea
	targetingA.AllArea = targetingB.AllArea
	targetingA.Gender = targetingB.Gender
	targetingA.Age = targetingB.Age
	targetingA.OS = targetingB.OS
	targetingA.Interest = targetingB.Interest
	targetingA.Time = targetingB.Time
	targetingA.OrientationCrowd = targetingB.OrientationCrowd
	targetingA.ExcludeCrowd = targetingB.ExcludeCrowd

	targetingA.GenderMap = targetingB.GenderMap
	targetingA.AgeMap = targetingB.AgeMap
	targetingA.OSMap = targetingB.OSMap
	targetingA.InterestMap = targetingB.InterestMap
	targetingA.TimeMap = targetingB.TimeMap
	targetingA.OrientationCrowdMap = targetingB.OrientationCrowdMap
	targetingA.ExcludeCrowdMap = targetingB.ExcludeCrowdMap

	return targetingA
}
