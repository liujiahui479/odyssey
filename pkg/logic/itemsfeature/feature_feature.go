package itemsfeature

import (
	"sort"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	zlabModel "git.in.zhihu.com/data/zlab-go/client/model"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/common"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"git.in.zhihu.com/zrec/zfeature-client-go/client"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/contentdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/contentfeaturedb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type zFeatureContentFetcher struct {
	kv       db.KV[contentdb.Key, feature.ContentInfo]
	abClient client.ZfeatureClient
}

func NewZFeatureContentFetcher(kv db.KV[contentdb.Key, feature.ContentInfo]) *zFeatureContentFetcher {
	return &zFeatureContentFetcher{
		kv: kv,
		abClient: client.NewZfeatureClient(
			client.EnableProtoClone(),
		),
	}
}

func (f *zFeatureContentFetcher) Prepare() error { return nil }

func (f *zFeatureContentFetcher) Destroy() error { return nil }

func (f *zFeatureContentFetcher) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	innerCtx := contentfeaturedb.WithMemberID(env.Ctx(), user.MemberID())
	fillTags := false
	if val, ok := ctx.AbParams()["zg_profile"]; ok && val == "2" {
		fillTags = true
	}

	modifyFn := f.abClient.GetModifyFuncV2(
		"zleague-content",
		&zlabModel.UserContext{
			MemberID: uint64(user.MemberID()),
			ClientID: user.ClientID(),
		})
	for _, item := range items {

		feat, err := f.kv.Get(innerCtx, contentdb.Key{
			Type: item.ContentType(),
			ID:   item.ContentID(),
		})
		if err != nil {
			log.Errorf(innerCtx, "get content feature error: %v", err)
			continue
		}

		itemContext, _ := model.GetItemContext(item)
		if modifyFn != nil {
			results := modifyFn(&serving.FeatureInfo{
				ContentInfo: &feat,
			})
			for _, result := range results {
				if result.GetContentInfo() != nil {
					itemContext.Feature = result.GetContentInfo()
					break
				}
			}
		} else {
			itemContext.Feature = &feat
		}

		if tagCoreInfo := itemContext.Feature.GetTagCoreInfo(); tagCoreInfo != nil && fillTags {
			itemContext.Tags = getTopInterest(tagCoreInfo)
		}
	}

	return nil
}

func (f *zFeatureContentFetcher) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

func getTopInterest(tagCoreInfo *common.TagCoreInfo) map[string][]int64 {
	bayesFirst := make([]int64, 0)
	theme := make([]int64, 0)
	interestWord := make([]int64, 0)
	if tag := tagCoreInfo.BayesFirstcategory; tag != nil {
		pq := make([]*common.TagCoreMeta, len(tag.Metas))
		copy(pq, tag.Metas)
		sort.Slice(pq, func(i, j int) bool {
			return pq[i].GetScore() > pq[j].GetScore()
		})
		for i := 0; i < 15 && i < len(pq); i++ {
			bayesFirst = append(bayesFirst, pq[i].GetId())
		}
	}
	if tag := tagCoreInfo.Theme; tag != nil {
		pq := make([]*common.TagCoreMeta, len(tag.Metas))
		copy(pq, tag.Metas)
		sort.Slice(pq, func(i, j int) bool {
			return pq[i].GetScore() > pq[j].GetScore()
		})
		for i := 0; i < 15 && i < len(pq); i++ {
			theme = append(theme, pq[i].GetId())
		}
	}
	if tag := tagCoreInfo.InterestWord; tag != nil {
		pq := make([]*common.TagCoreMeta, len(tag.Metas))
		copy(pq, tag.Metas)
		sort.Slice(pq, func(i, j int) bool {
			return pq[i].GetScore() > pq[j].GetScore()
		})
		for i := 0; i < 15 && i < len(pq); i++ {
			interestWord = append(interestWord, pq[i].GetId())
		}
	}

	return map[string][]int64{
		model.BayesFirst:   bayesFirst,
		model.Theme:        theme,
		model.InterestWord: interestWord,
	}
}
