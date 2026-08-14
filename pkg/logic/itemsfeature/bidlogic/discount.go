package bidlogic

import (
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/metrics"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type discount struct {
	indusPCtr5004 float64
	indusPCtr5001 float64
	channel       float64
	industry      float64
	customer      float64
	content       float64
}

func NewDiscount() *discount {
	return &discount{
		indusPCtr5004: apolloConfigDftValues("indus_pctr_5004", 0.10),
		indusPCtr5001: apolloConfigDftValues("indus_pctr_5001", 0.045),
		channel:       apolloConfigDftValues("bid_discount_channel", 0.4),
		industry:      apolloConfigDftValues("bid_discount_industry", 0.2),
		customer:      apolloConfigDftValues("bid_discount_customer", 0.1),
		content:       apolloConfigDftValues("bid_discount_content", 0.05),
	}
}

func (f *discount) Prepare() error { return nil }
func (f *discount) Destroy() error { return nil }

func (f *discount) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	c, _ := model.GetContext(ctx)
	for _, item := range items {
		i, _ := model.GetItemContext(item)
		switch c.BidDiscountFactor {
		case 0, 1:
			i.BidDiscountFactor = f.getSmoothBidDiscount(c, i)
		default:
			i.BidDiscountFactor = c.BidDiscountFactor
		}
	}
	return nil
}

func (f *discount) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

func (f *discount) statDataValid(ch, in *model.ContentStats, useExpected bool) bool {
	clickThr := 50.0
	plugClickThr := 10.0
	if useExpected {
		return ch.Clicks >= clickThr && ch.PluginClicks >= plugClickThr
	}
	return ch.Clicks >= clickThr && ch.PluginClicks >= plugClickThr &&
		in.Clicks >= clickThr && in.PluginClicks >= plugClickThr
}

func (f *discount) calcSmoothDiscount(pClick, lb, ub, superior, ratio, min, boost float64) float64 {
	if pClick >= ub {
		return max(min, ratio*boost)
	}
	discount := (ub-pClick)/(ub-lb)*superior + (pClick-lb)/(ub-lb)*ratio
	return max(min, discount*boost)
}

func (f *discount) getExpectedPluginCtr(ic *model.ItemContext) float64 {
	if ic.EPluginCTR == -1 {
		switch ic.CreativeMeta.UserIndustryID {
		case 100005004:
			return f.indusPCtr5004
		case 100005001:
			return f.indusPCtr5001
		}
	}
	return ic.EPluginCTR
}

func (f *discount) getSmoothBidDiscount(c *model.Context, ic *model.ItemContext) float64 {
	ch := ic.ChannelContentStat
	in := ic.InternalContentStat

	discountBoost := c.DiscountBoost()
	discountType := c.DiscountType()
	cnlMin := f.channel
	indusMin := f.industry
	custMin := f.customer
	contMin := f.content
	if discountType == 2 {
		cnlMin, indusMin, custMin, contMin = 0, 0, 0, 0
	}
	bidDiscount := cnlMin
	statsType := "dft"

	useExpected := false
	pctrAll, pctrIndusParent, pctrIndus, pctrCust, pctrCont := in.AllStat.PlugCTR(), in.IndustryParentStat.PlugCTR(), in.IndustryStat.PlugCTR(), in.CustStat.PlugCTR(), in.DocStat.PlugCTR()

	if ic.EPluginCTR != 0 {
		useExpected = true
		ePctr := f.getExpectedPluginCtr(ic)
		pctrAll, pctrIndusParent, pctrIndus, pctrCust, pctrCont = ePctr, ePctr, ePctr, ePctr, ePctr
	}

	if f.statDataValid(ch.AllStat, in.AllStat, useExpected) {
		bidDiscount = f.calcSmoothDiscount(ch.AllStat.PluginClicks, 10, 50, bidDiscount,
			ch.AllStat.PlugCTR()/pctrAll, cnlMin, discountBoost)
		statsType = "all"
		if f.statDataValid(ch.IndustryParentStat, in.IndustryParentStat, useExpected) {
			bidDiscount = f.calcSmoothDiscount(ch.IndustryParentStat.PluginClicks, 5, 40, bidDiscount,
				ch.IndustryParentStat.PlugCTR()/pctrIndusParent, indusMin, discountBoost)
			statsType = "indP"
			if f.statDataValid(ch.IndustryStat, in.IndustryStat, useExpected) {
				bidDiscount = f.calcSmoothDiscount(ch.IndustryStat.PluginClicks, 5, 40, bidDiscount,
					ch.IndustryStat.PlugCTR()/pctrIndus, indusMin, discountBoost)
				statsType = "ind"
				if f.statDataValid(ch.CustStat, in.CustStat, useExpected) {
					bidDiscount = f.calcSmoothDiscount(ch.CustStat.PluginClicks, 5, 30, bidDiscount,
						ch.CustStat.PlugCTR()/pctrCust, custMin, discountBoost)
					statsType = "cust"
					if f.statDataValid(ch.DocStat, in.DocStat, useExpected) {
						bidDiscount = f.calcSmoothDiscount(ch.DocStat.PluginClicks, 5, 20, bidDiscount,
							ch.DocStat.PlugCTR()/pctrCont, contMin, discountBoost)
						statsType = "cont"
					}
				}
			}
		}
	}
	telemetryDiscount(statsType, c.Channel.ID, bidDiscount)
	telemetryDiscountV2(statsType, bidDiscount)
	return min(bidDiscount, 1.0)
}

func telemetryDiscount(typ string, chl int64, factor float64) {
	name := strings.Join([]string{
		metrics.Prefix, "discount",
		"type", typ,
		"channel", strconv.FormatInt(chl, 10),
		"time",
	}, ".")
	statsd.TimeInMilliseconds(name, factor)
}

func telemetryDiscountV2(typ string, factor float64) {
	name := strings.Join([]string{
		metrics.Prefix, "discountv2",
		"type", typ,
	}, ".")
	statsd.TimeInMilliseconds(name, factor)
}

func apolloConfigDftValues(key string, def float64) float64 {
	val := config.GetString(key, "")
	r, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return def
	}
	return r
}
