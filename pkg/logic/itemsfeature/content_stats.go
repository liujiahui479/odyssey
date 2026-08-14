package itemsfeature

import (
	"strconv"
	"strings"
	"sync"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
	"github.com/panjf2000/ants/v2"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type contentStats struct {
	kv db.KV[string, *model.ContentStats]

	statsHandlers []statsHandler
}

func NewContentStats(kv db.KV[string, *model.ContentStats], handlers []statsHandler) *contentStats {
	return &contentStats{
		kv:            kv,
		statsHandlers: handlers,
	}
}

func DefaultContentStats(kv db.KV[string, *model.ContentStats]) *contentStats {
	return NewContentStats(kv, []statsHandler{
		csfChannelDocHandler{},
		csfInternalDocHandler{},
		csfChannelCustHandler{},
		csfInternalCustHandler{},
		csfChannelIndustryHandler{},
		csfInternalIndustryHandler{},
		csfChannelAllHandler{},
		csfInternalAllHandler{},
		csfChannelIndustryParentHandler{},
		csfInternalIndustryParentHandler{},
	})
}

func NoDefaultCtrContentStats(kv db.KV[string, *model.ContentStats]) *contentStats {
	return NewContentStats(kv, []statsHandler{
		csfChannelDocHandler{},
		csfInternalDocHandler{},
		csfChannelCustHandler{},
		csfInternalCustHandler{},
		csfChannelIndustryHandler{},
		csfInternalIndustryHandler{},
		csfInternalAllHandler{},
		csfChannelIndustryParentHandler{},
		csfInternalIndustryParentHandler{},
	})
}

func (f *contentStats) Prepare() error { return nil }
func (f *contentStats) Destroy() error { return nil }

func (f *contentStats) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	wg := sync.WaitGroup{}
	wg.Add(len(items))
	for _, item := range items {
		copiedItem := item
		_ = ants.Submit(func() {
			defer wg.Done()
			f.processOne(env, ctx, copiedItem)
		})
	}
	wg.Wait()
	return nil
}

func (f *contentStats) processOne(env *macro.Env, ctx *macro.Context, item *macro.Item) {
	zlCtx, _ := model.GetContext(ctx)
	for _, handler := range f.statsHandlers {
		stats, err := f.kv.Get(env.Ctx(), handler.Key(zlCtx.Channel.ID, item))
		itemContext, _ := model.GetItemContext(item)
		if err == nil {
			handler.Merge(itemContext, stats)
		} else {
			log.Errorf(env.Ctx(), "get content %s:%d stats error: %v", item.ContentType(), item.ContentID(), err)
			handler.Merge(itemContext, &model.ContentStats{})
		}
	}
}

func (f *contentStats) Fallback(*macro.Env, *macro.Context, *macro.User, macro.ItemList) error {
	return nil
}

type statsHandler interface {
	Key(channelID int64, item *macro.Item) string
	Merge(item *model.ItemContext, stats *model.ContentStats)
}

type csfChannelDocHandler struct{}

func (c csfChannelDocHandler) Key(channelID int64, item *macro.Item) string {
	return strings.Join([]string{
		"zp-dim-stat:14:doc",
		strconv.FormatInt(channelID, 10),
		contentTypeString(item.ContentType()),
		strconv.FormatInt(item.ContentID(), 10),
	}, ":")
}

func (c csfChannelDocHandler) Merge(item *model.ItemContext, stats *model.ContentStats) {
	item.ChannelContentStat.DocStat = stats
}

type csfInternalDocHandler struct{}

func (c csfInternalDocHandler) Key(channelID int64, item *macro.Item) string {
	return strings.Join([]string{
		"zp-dim-stat:14:doc:8",
		contentTypeString(item.ContentType()),
		strconv.FormatInt(item.ContentID(), 10),
	}, ":")
}

func (c csfInternalDocHandler) Merge(item *model.ItemContext, stats *model.ContentStats) {
	item.InternalContentStat.DocStat = stats
}

type csfChannelCustHandler struct{}

func (c csfChannelCustHandler) Key(channelID int64, item *macro.Item) string {
	ctx, _ := model.GetItemContext(item)
	return strings.Join([]string{
		"zp-dim-stat:14:cust",
		strconv.FormatInt(channelID, 10),
		strconv.FormatInt(ctx.CP.PI.AdvertiserID, 10),
	}, ":")
}

func (c csfChannelCustHandler) Merge(item *model.ItemContext, stats *model.ContentStats) {
	item.ChannelContentStat.CustStat = stats
}

type csfInternalCustHandler struct{}

func (c csfInternalCustHandler) Key(channelID int64, item *macro.Item) string {
	ctx, _ := model.GetItemContext(item)
	return "zp-dim-stat:14:cust:8:" + strconv.FormatInt(ctx.CP.PI.AdvertiserID, 10)
}

func (c csfInternalCustHandler) Merge(item *model.ItemContext, stats *model.ContentStats) {
	item.InternalContentStat.CustStat = stats
}

type csfChannelIndustryHandler struct{}

func (c csfChannelIndustryHandler) Key(channelID int64, item *macro.Item) string {
	ctx, _ := model.GetItemContext(item)
	return strings.Join([]string{
		"zp-dim-stat:14:indus2",
		strconv.FormatInt(channelID, 10),
		strconv.FormatInt(ctx.CP.PI.UserIndustryID, 10),
	}, ":")
}

func (c csfChannelIndustryHandler) Merge(item *model.ItemContext, stats *model.ContentStats) {
	item.ChannelContentStat.IndustryStat = stats
}

type csfInternalIndustryHandler struct{}

func (c csfInternalIndustryHandler) Key(channelID int64, item *macro.Item) string {
	ctx, _ := model.GetItemContext(item)
	return "zp-dim-stat:14:indus2:8:" + strconv.FormatInt(ctx.CP.PI.UserIndustryID, 10)
}

func (c csfInternalIndustryHandler) Merge(item *model.ItemContext, stats *model.ContentStats) {
	item.InternalContentStat.IndustryStat = stats
}

type csfChannelAllHandler struct{}

func (c csfChannelAllHandler) Key(channelID int64, item *macro.Item) string {
	return "zp-dim-stat:14:cnl:" + strconv.FormatInt(channelID, 10)
}

func (c csfChannelAllHandler) Merge(item *model.ItemContext, stats *model.ContentStats) {
	item.ChannelContentStat.AllStat = stats
	item.PredictCTR = item.ChannelContentStat.AllStat.DefaultPCtr()
}

type csfInternalAllHandler struct{}

func (csfInternalAllHandler) Key(channelID int64, item *macro.Item) string {
	return "zp-dim-stat:14:cnl:8"
}

func (csfInternalAllHandler) Merge(item *model.ItemContext, stats *model.ContentStats) {
	item.InternalContentStat.AllStat = stats
}

type csfChannelIndustryParentHandler struct{}

func (csfChannelIndustryParentHandler) Key(channelID int64, item *macro.Item) string {
	ctx, _ := model.GetItemContext(item)
	return strings.Join([]string{
		"zp-dim-stat:14:indus1",
		strconv.FormatInt(channelID, 10),
		strconv.FormatInt(GetIndustryParentID(ctx.CP.PI.UserIndustryID), 10),
	}, ":")
}

func (csfChannelIndustryParentHandler) Merge(item *model.ItemContext, stats *model.ContentStats) {
	item.ChannelContentStat.IndustryParentStat = stats
}

type csfInternalIndustryParentHandler struct{}

func (csfInternalIndustryParentHandler) Key(channelID int64, item *macro.Item) string {
	ctx, _ := model.GetItemContext(item)
	return "zp-dim-stat:14:indus1:8:" + strconv.FormatInt(GetIndustryParentID(ctx.CP.PI.UserIndustryID), 10)
}

func (csfInternalIndustryParentHandler) Merge(item *model.ItemContext, stats *model.ContentStats) {
	item.InternalContentStat.IndustryParentStat = stats
}

func contentTypeString(typ macro.ContentType) string {
	switch typ {
	case macro.ContentType_ANSWER:
		return "answer"
	case macro.ContentType_POST:
		return "post"
	case macro.ContentType_QUESTION:
		return "question"
	case macro.ContentType_ZVIDEO:
		return "zvideo"
	}
	return ""
}

func GetIndustryParentID(industryID int64) int64 {
	idstr := strconv.FormatInt(industryID, 10)
	idLengtn := len(idstr)
	if idLengtn != 9 {
		return 0
	}
	if industryID > 100010001 {
		if id, exists := newIndustryToParentMap[industryID]; exists {
			return id
		}
	}
	return industryID / 1e3
}

//nolint:gochecknoglobals // 二级行业ID映射一级行业ID
var newIndustryToParentMap = map[int64]int64{
	100010004: 100010003,
	100010005: 100010003,
	100010008: 100010007,
	100010009: 100010007,
	100010010: 100010007,
	100010011: 100010007,
	100010012: 100010007,
	100010013: 100010007,
	100010016: 100010015,
	100010017: 100010015,
	100010018: 100010015,
	100010019: 100010015,
	100010022: 100010021,
	100010023: 100010021,
	100010024: 100010021,
	100010025: 100010021,
	100010026: 100010021,
	100010027: 100010021,
	100010030: 100010029,
	100010031: 100010029,
	100010032: 100010029,
	100010033: 100010029,
	100010034: 100010029,
	100010035: 100010029,
	100010038: 100010037,
	100010039: 100010037,
	100010040: 100010037,
	100010041: 100010037,
	100010042: 100010037,
	100010043: 100010037,
	100010044: 100010037,
	100010045: 100010037,
	100010048: 100010047,
	100010049: 100010047,
	100010050: 100010047,
	100010051: 100010047,
	100010052: 100010047,
	100010053: 100010047,
	100010054: 100010047,
	100010055: 100010047,
	100010056: 100010047,
	100010059: 100010058,
	100010060: 100010058,
	100010061: 100010058,
	100010062: 100010058,
	100010063: 100010058,
	100010064: 100010058,
	100010065: 100010058,
	100010066: 100010058,
	100010067: 100010058,
	100010070: 100010069,
	100010071: 100010069,
	100010072: 100010069,
	100010073: 100010069,
	100010074: 100010069,
	100010077: 100010076,
	100010078: 100010076,
	100010079: 100010076,
	100010080: 100010076,
	100010081: 100010076,
	100010082: 100010076,
	100010085: 100010084,
	100010086: 100010084,
	100010087: 100010084,
	100010088: 100010084,
	100010091: 100010090,
	100010092: 100010090,
	100010093: 100010090,
	100010094: 100010090,
	100010095: 100010090,
	100010096: 100010090,
	100010097: 100010090,
	100010098: 100010090,
	100010099: 100010090,
	100010102: 100010101,
	100010103: 100010101,
	100010104: 100010101,
	100010105: 100010101,
	100010106: 100010101,
	100010107: 100010101,
	100010108: 100010101,
	100010109: 100010101,
	100010110: 100010101,
	100010113: 100010112,
	100010114: 100010112,
	100010115: 100010112,
	100010116: 100010112,
	100010117: 100010112,
	100010118: 100010112,
	100010119: 100010112,
	100010120: 100010112,
	100010121: 100010112,
	100010122: 100010112,
	100010123: 100010112,
	100010124: 100010112,
	100010125: 100010112,
	100010126: 100010112,
	100010127: 100010112,
	100010128: 100010112,
	100010129: 100010112,
	100010130: 100010112,
	100010131: 100010112,
	100010132: 100010112,
	100010133: 100010112,
	100010134: 100010112,
	100010135: 100010112,
	100010136: 100010112,
	100010137: 100010112,
	100010138: 100010112,
	100010139: 100010112,
	100010140: 100010112,
	100010141: 100010112,
	100010142: 100010112,
}
