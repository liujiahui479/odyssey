package globalfeature

import (
	"sort"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	zlabModel "git.in.zhihu.com/data/zlab-go/client/model"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/common"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"git.in.zhihu.com/zrec/zfeature-client-go/client"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/userfeaturedb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type zFeature struct {
	zf       db.KV[userfeaturedb.Key, *feature.UserInfo]
	abClient client.ZfeatureClient
}

func NewZFeature(kv db.KV[userfeaturedb.Key, *feature.UserInfo]) (*zFeature, error) {
	return &zFeature{
		zf: kv,
		abClient: client.NewZfeatureClient(
			client.EnableProtoClone(),
		),
	}, nil
}

func (b *zFeature) Prepare() error { return nil }
func (b *zFeature) Destroy() error { return nil }

func (b *zFeature) Process(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	u, _ := model.GetUser(user)
	k := userfeaturedb.Key{
		SceneCode: "zleague-user",
		ID:        user.MemberID(),
	}

	if k.ID == 0 {
		k.ID = u.OneID
		k.SceneCode = "zleague-out-user"
	}

	val, err := b.zf.Get(env.Ctx(), k)
	if err != nil {
		return err
	}

	modifyFn := b.abClient.GetModifyFuncV2(
		k.SceneCode,
		&zlabModel.UserContext{
			MemberID: uint64(user.MemberID()),
			ClientID: user.ClientID(),
		})
	if modifyFn != nil {
		results := modifyFn(&serving.FeatureInfo{
			UserInfo: val,
		})
		for _, result := range results {
			val = result.GetUserInfo()
			break
		}
	}

	u.Feature.Ai = val.GetAi()
	u.Feature.Member = val.GetMember()
	u.Feature.Common = val.GetCommon()
	u.Feature.TagCoreInfo = val.GetTagCoreInfo()
	if tagCoreInfo := u.Feature.TagCoreInfo; tagCoreInfo != nil {
		u.Tags = getTopInterest(tagCoreInfo)
	}
	u.Feature.TagCoreInfoUpgrade = val.GetTagCoreInfoUpgrade()
	return nil
}

func (b *zFeature) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	return nil
}

func getTopInterest(tagCoreInfo *common.TagCoreInfo) map[string][]int64 {
	bayesFirst := make([]int64, 0)
	theme := make([]int64, 0)
	interestWord := make([]int64, 0)
	if tag := tagCoreInfo.GetOutadBayesFirstLongTerm(); tag != nil {
		pq := make([]*common.TagCoreMeta, len(tag.Metas))
		copy(pq, tag.Metas)
		sort.Slice(pq, func(i, j int) bool {
			return pq[i].GetScore() > pq[j].GetScore()
		})
		for i := 0; i < 5 && i < len(pq); i++ {
			bayesFirst = append(bayesFirst, pq[i].GetId())
		}
	}
	if tag := tagCoreInfo.GetZmTextBayesFirstShortTerm(); tag != nil {
		pq := make([]*common.TagCoreMeta, len(tag.Metas))
		copy(pq, tag.Metas)
		sort.Slice(pq, func(i, j int) bool {
			return pq[i].GetScore() > pq[j].GetScore()
		})
		for i := 0; i < 10 && i < len(pq); i++ {
			bayesFirst = append(bayesFirst, pq[i].GetId())
		}
	}

	if tag := tagCoreInfo.GetOutadThemeLongTerm(); tag != nil {
		pq := make([]*common.TagCoreMeta, len(tag.Metas))
		copy(pq, tag.Metas)
		sort.Slice(pq, func(i, j int) bool {
			return pq[i].GetScore() > pq[j].GetScore()
		})
		for i := 0; i < 5 && i < len(pq); i++ {
			theme = append(theme, pq[i].GetId())
		}
	}
	if tag := tagCoreInfo.GetZmTextThemeShortTerm(); tag != nil {
		pq := make([]*common.TagCoreMeta, len(tag.Metas))
		copy(pq, tag.Metas)
		sort.Slice(pq, func(i, j int) bool {
			return pq[i].GetScore() > pq[j].GetScore()
		})
		for i := 0; i < 10 && i < len(pq); i++ {
			theme = append(theme, pq[i].GetId())
		}
	}

	if tag := tagCoreInfo.GetZmTextInterestWordLongTerm(); tag != nil {
		pq := make([]*common.TagCoreMeta, len(tag.Metas))
		copy(pq, tag.Metas)
		sort.Slice(pq, func(i, j int) bool {
			return pq[i].GetScore() > pq[j].GetScore()
		})
		for i := 0; i < 5 && i < len(pq); i++ {
			interestWord = append(interestWord, pq[i].GetId())
		}
	}
	if tag := tagCoreInfo.GetZmTextInterestWordShortTerm(); tag != nil {
		pq := make([]*common.TagCoreMeta, len(tag.Metas))
		copy(pq, tag.Metas)
		sort.Slice(pq, func(i, j int) bool {
			return pq[i].GetScore() > pq[j].GetScore()
		})
		for i := 0; i < 10 && i < len(pq); i++ {
			interestWord = append(interestWord, pq[i].GetId())
		}
	}

	return map[string][]int64{
		model.BayesFirst:   bayesFirst,
		model.Theme:        theme,
		model.InterestWord: interestWord,
	}
}
