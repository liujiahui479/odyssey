package itemsfilter

import (
	"testing"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	odypb "git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

func Test_MinBidFilter(t *testing.T) {
	pi := &model.PromotionInfo{
		TrafficSource: model.TrafficSourceOutside,
	}
	assert.True(t, MinBidFilter(nil, nil, nil, pi))

	pi = &model.PromotionInfo{
		TrafficSource: model.TrafficSourceInside,
		CostType:      model.CostTypeOCPX,
		OcpxType:      int8(odypb.OcpxType_OCPC),
		BidPrice:      15,
	}
	assert.True(t, MinBidFilter(nil, nil, nil, pi))

	pi = &model.PromotionInfo{
		TrafficSource: model.TrafficSourceInside,
		CostType:      model.CostTypeCPC,
		BidPrice:      15,
	}
	assert.False(t, MinBidFilter(nil, nil, nil, pi))

	pi = &model.PromotionInfo{
		TrafficSource: model.TrafficSourceInside,
		CostType:      model.CostTypeOCPX,
		OcpxType:      int8(odypb.OcpxType_NONE),
		BidPrice:      15,
	}
	assert.False(t, MinBidFilter(nil, nil, nil, pi))

	pi = &model.PromotionInfo{
		TrafficSource: model.TrafficSourceInside,
		BidPrice:      35,
	}
	assert.True(t, MinBidFilter(nil, nil, nil, pi))
}

func Test_SearchValidFilter(t *testing.T) {

	pi := &model.PromotionInfo{}
	ci := &model.CreativeInfo{
		ContentType: model.ZVideoType,
	}
	assert.False(t, SearchValidFilter(nil, nil, ci, pi))

	pi = &model.PromotionInfo{
		ZoneIDMap: map[int64]struct{}{
			9999: {},
		},
	}
	ci = &model.CreativeInfo{
		ContentType: model.AnswerType,
	}
	assert.False(t, SearchValidFilter(nil, nil, ci, pi))

	pi = &model.PromotionInfo{
		ZoneIDMap: map[int64]struct{}{
			10001: {},
		},
		BidFactors: map[int64]model.ZoneBidFactor{
			10001: {
				ZoneID: 10001,
				Factor: 1,
				Valid:  0,
			},
		},
	}
	ci = &model.CreativeInfo{
		ContentType: model.AnswerType,
	}
	assert.False(t, SearchValidFilter(nil, nil, ci, pi))

	pi = &model.PromotionInfo{
		ZoneIDMap: map[int64]struct{}{
			10001: {},
		},
		BidFactors: map[int64]model.ZoneBidFactor{
			10001: {
				ZoneID: 10001,
				Factor: 1,
				Valid:  0,
			},
		},
	}
	ci = &model.CreativeInfo{
		ContentType: model.AnswerType,
	}
	assert.False(t, SearchValidFilter(nil, nil, ci, pi))

	pi = &model.PromotionInfo{
		TrafficSource: model.TrafficSourceInside,
		ZoneIDMap: map[int64]struct{}{
			10001: {},
		},
		BidFactors: map[int64]model.ZoneBidFactor{
			10001: {
				ZoneID: 10001,
				Factor: 1,
				Valid:  1,
			},
		},
	}
	assert.True(t, SearchValidFilter(nil, nil, ci, pi))
}

func Test_ValidFilter(t *testing.T) {
	pi := &model.PromotionInfo{
		TrafficSource: model.TrafficSourceInside,
	}
	ci := &model.CreativeInfo{
		ZmStatus: 0,
	}
	assert.False(t, ValidFilter(nil, nil, ci, pi))

	ci = &model.CreativeInfo{
		ZmStatus:    5,
		ContentType: model.ZVideoType,
	}
	assert.False(t, ValidFilter(nil, nil, ci, pi))

	ci = &model.CreativeInfo{
		ZmStatus:    5,
		ContentType: model.AnswerType,
	}
	pi = &model.PromotionInfo{
		ZoneIDMap: map[int64]struct{}{
			9999: {},
		},
	}
	assert.False(t, ValidFilter(nil, nil, ci, pi))

	pi = &model.PromotionInfo{
		TrafficSource: model.TrafficSourceInside,
		ZoneIDMap: map[int64]struct{}{
			10005: {},
		},
		BidFactors: map[int64]model.ZoneBidFactor{
			10005: {
				ZoneID: 10005,
				Factor: 1,
				Valid:  0,
			},
		},
	}
	assert.False(t, ValidFilter(nil, nil, ci, pi))

	pi = &model.PromotionInfo{
		TrafficSource: model.TrafficSourceInside,
		ZoneIDMap: map[int64]struct{}{
			10005: {},
		},
		BidFactors: map[int64]model.ZoneBidFactor{
			10005: {
				ZoneID: 10005,
				Factor: 1,
				Valid:  0,
			},
		},
	}
	assert.False(t, ValidFilter(nil, nil, ci, pi))

	pi = &model.PromotionInfo{
		TrafficSource: model.TrafficSourceInside,
		ZoneIDMap: map[int64]struct{}{
			10005: {},
		},
		BidFactors: map[int64]model.ZoneBidFactor{
			10005: {
				ZoneID: 10005,
				Factor: 1,
				Valid:  1,
			},
		},
	}
	assert.True(t, ValidFilter(nil, nil, ci, pi))

	pi = &model.PromotionInfo{
		TrafficSource: model.TrafficSourceInside,
		ZoneIDMap: map[int64]struct{}{
			10005: {},
		},
		BidFactors: map[int64]model.ZoneBidFactor{
			10005: {
				ZoneID: 10005,
				Factor: 1,
				Valid:  1,
			},
		},
		StartTime: time.Now().Unix() - 1,
		EndTime:   time.Now().Unix() + 1,
	}
	assert.True(t, ValidFilter(nil, nil, ci, pi))

	ci.Placement = 2
	assert.False(t, ValidFilter(nil, nil, ci, pi))

	ci.Placement = 1
	pi = &model.PromotionInfo{
		TrafficSource: model.TrafficSourceOutside,
	}
	assert.False(t, ValidFilter(nil, nil, ci, pi))
}

func Test_OSFilter(t *testing.T) {
	pi := &model.PromotionInfo{
		Targeting: model.Targeting{
			OSMap: map[int64]struct{}{},
		},
	}
	user := &macro.User{}
	assert.True(t, OSFilter(nil, user, nil, pi))

	pi = &model.PromotionInfo{
		Targeting: model.Targeting{
			OSMap: map[int64]struct{}{
				1: {},
			},
		},
	}
	assert.False(t, OSFilter(nil, user, nil, pi))

	user.SetOS(2)
	assert.False(t, OSFilter(nil, user, nil, pi))
	user.SetOS(1)
	assert.True(t, OSFilter(nil, user, nil, pi))
}

func Test_LocationFilter(t *testing.T) {
	pi := &model.PromotionInfo{
		AreaTarget: model.AreaTarget{
			Area:     map[string]struct{}{},
			LiveArea: map[string]struct{}{},
		},
	}
	user := &macro.User{}
	assert.True(t, LocationFilter(nil, user, nil, pi))

	pi = &model.PromotionInfo{
		AreaTarget: model.AreaTarget{
			Area: map[string]struct{}{
				"110000": {},
			},
			LiveArea: map[string]struct{}{
				"121000": {},
			},
		},
	}
	assert.False(t, LocationFilter(nil, user, nil, pi))

	user = macro.UserBuilder().
		WithArea("110000").Build()
	assert.True(t, LocationFilter(nil, user, nil, pi))

	user = macro.UserBuilder().
		WithArea("110010").Build()
	assert.True(t, LocationFilter(nil, user, nil, pi))

	user = macro.UserBuilder().
		WithArea("130000").
		WithLiveArea("110000").Build()
	assert.False(t, LocationFilter(nil, user, nil, pi))

	user = macro.UserBuilder().
		WithArea("130000").
		WithLiveArea("121000").Build()
	assert.True(t, LocationFilter(nil, user, nil, pi))
}

func Test_GenderFilter(t *testing.T) {
	pi := &model.PromotionInfo{
		Targeting: model.Targeting{
			GenderMap: map[int64]struct{}{},
		},
	}
	user := &macro.User{}
	assert.True(t, GenderFilter(nil, user, nil, pi))

	pi = &model.PromotionInfo{
		Targeting: model.Targeting{
			GenderMap: map[int64]struct{}{
				1: {},
			},
		},
	}
	assert.False(t, GenderFilter(nil, user, nil, pi))

	user.SetGender(2)
	assert.False(t, GenderFilter(nil, user, nil, pi))
	user.SetGender(1)
	assert.True(t, GenderFilter(nil, user, nil, pi))
}

func Test_AgeFilter(t *testing.T) {
	pi := &model.PromotionInfo{
		Targeting: model.Targeting{
			AgeMap: map[int64]struct{}{},
		},
	}
	user := &macro.User{}
	assert.True(t, AgeFilter(nil, user, nil, pi))

	pi = &model.PromotionInfo{
		Targeting: model.Targeting{
			AgeMap: map[int64]struct{}{
				1: {},
			},
		},
	}
	assert.False(t, AgeFilter(nil, user, nil, pi))

	user.SetAge(2)
	assert.False(t, AgeFilter(nil, user, nil, pi))
	user.SetAge(1)
	assert.True(t, AgeFilter(nil, user, nil, pi))
}

func Test_TimeFilter(t *testing.T) {
	pi := &model.PromotionInfo{
		Targeting: model.Targeting{
			TimeMap: map[int64]struct{}{},
		},
	}

	assert.True(t, TimeFilter(nil, nil, nil, pi))

	pi = &model.PromotionInfo{
		Targeting: model.Targeting{
			TimeMap: map[int64]struct{}{
				1: {},
			},
		},
	}
	assert.False(t, TimeFilter(nil, nil, nil, pi))

	pi = &model.PromotionInfo{
		Targeting: model.Targeting{
			TimeMap: map[int64]struct{}{
				GetWeekDay()*model.WeekDayCoefficient + int64(time.Now().Hour()): {},
			},
		},
	}
	assert.True(t, TimeFilter(nil, nil, nil, pi))

	pi = &model.PromotionInfo{
		Targeting: model.Targeting{
			TimeMap: map[int64]struct{}{},
		},
		StartTime: time.Now().Unix() + 1,
	}
	assert.False(t, TimeFilter(nil, nil, nil, pi))

	pi = &model.PromotionInfo{
		Targeting: model.Targeting{
			TimeMap: map[int64]struct{}{},
		},
		StartTime: time.Now().Unix() - 1,
		EndTime:   time.Now().Unix() - 1,
	}
	assert.False(t, TimeFilter(nil, nil, nil, pi))
}

func Test_OrientationCrowdFilter(t *testing.T) {
	pi := &model.PromotionInfo{
		Targeting: model.Targeting{
			OrientationCrowd: []string{},
		},
	}
	user := &macro.User{}
	user.SetCrowds(map[string]bool{})
	assert.True(t, OrientationCrowdFilter(nil, user, nil, pi))

	pi = &model.PromotionInfo{
		Targeting: model.Targeting{
			OrientationCrowd: []string{"1", "2"},
		},
	}
	assert.False(t, OrientationCrowdFilter(nil, user, nil, pi))
	user.SetCrowds(map[string]bool{"1": true})
	assert.True(t, OrientationCrowdFilter(nil, user, nil, pi))
}

func Test_ExcludeCrowdFilter(t *testing.T) {
	pi := &model.PromotionInfo{
		Targeting: model.Targeting{
			ExcludeCrowd: []string{"1", "2"},
		},
	}

	user := &macro.User{}
	user.SetCrowds(map[string]bool{})
	assert.True(t, ExcludeCrowdFilter(nil, user, nil, pi))

	user.SetCrowds(map[string]bool{"1": true})
	assert.False(t, ExcludeCrowdFilter(nil, user, nil, pi))
}

func Test_AdvertiserFilter(t *testing.T) {
	ctx := macro.ContextBuilder().Build()
	model.SetContext(ctx, &model.Context{
		AdBlacklist: map[int64]struct{}{1: {}},
	})

	pi := &model.PromotionInfo{
		AdvertiserID: 1,
	}
	assert.False(t, AdvertiserFilter(ctx, nil, nil, pi))

	pi = &model.PromotionInfo{
		AdvertiserID: 2,
	}
	assert.True(t, AdvertiserFilter(ctx, nil, nil, pi))
}

func Test_PluginRelationFilter(t *testing.T) {
	ctx := macro.ContextBuilder().Build()
	model.SetContext(ctx, &model.Context{
		PluginBlacklist: map[string]struct{}{"123": {}},
	})

	pi := &model.PromotionInfo{
		AdvertiserID: InspectionFreeAd,
	}
	ci := &model.CreativeInfo{
		ContentPluginRelation: []string{"123"},
	}
	assert.True(t, PluginRelationFilter(ctx, nil, ci, pi))

	pi = &model.PromotionInfo{
		AdvertiserID: 123,
	}
	assert.False(t, PluginRelationFilter(ctx, nil, ci, pi))
}

func Test_MediaTypeFilter(t *testing.T) {
	ctx := macro.ContextBuilder().Build()
	model.SetContext(ctx, &model.Context{
		MediaType: []int64{1, 2, 3, 4, 5},
	})

	pi := &model.PromotionInfo{
		MediaTypeMap: map[int64]struct{}{1: {}},
	}

	assert.True(t, MediaTypeFilter(ctx, nil, nil, pi))

	pi = &model.PromotionInfo{
		MediaTypeMap: map[int64]struct{}{6: {}},
	}
	assert.False(t, MediaTypeFilter(ctx, nil, nil, pi))

	pi = &model.PromotionInfo{
		TrafficSource: model.TrafficSourceInside,
		MediaTypeMap:  map[int64]struct{}{6: {}},
	}
	assert.True(t, MediaTypeFilter(ctx, nil, nil, pi))
}

func Test_PluginDomainFilter(t *testing.T) {
	ctx := macro.ContextBuilder().Build()
	model.SetContext(ctx, &model.Context{
		PluginDomain: map[string]struct{}{},
	})
	ci := &model.CreativeInfo{
		ContentPluginDomainRelation: "123",
	}

	assert.True(t, PluginDomainFilter(ctx, nil, ci, nil))

	model.SetContext(ctx, &model.Context{
		PluginDomain: map[string]struct{}{"1": {}},
	})
	assert.False(t, PluginDomainFilter(ctx, nil, ci, nil))
}
