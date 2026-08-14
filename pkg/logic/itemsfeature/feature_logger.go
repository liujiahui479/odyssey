package itemsfeature

import (
	"context"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/ad-proto/ad"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/contentdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/featuresetdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/filter"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic/itemsfeature/predictlogic"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type featureLogger struct {
	sampler filter.Filter[*macro.Item]

	fsKV db.KV[featuresetdb.Key, *feature.FeatureSet]
}

func NewFeatureLogger(sampleSize int, fsKV db.KV[featuresetdb.Key, *feature.FeatureSet]) *featureLogger {
	return &featureLogger{

		sampler: filter.NewTruncate[*macro.Item](filter.Fixed(sampleSize)),
		fsKV:    fsKV,
	}
}

func (l *featureLogger) Prepare() error { return nil }
func (l *featureLogger) Destroy() error { return nil }

func (l *featureLogger) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	zlCtx, _ := model.GetContext(ctx)

	c := context.Background()

	sampleItems := l.sampler.Filter(c, items)
	for _, item := range sampleItems {

		set, err := predictlogic.BuildFeatureSet(ctx, user, []*macro.Item{item})
		cd, ok := model.GetItemContext(item)
		if ok {

			set.CandidateContent[0].AdCreative = &ad.CreativeInfo{
				Score: &cd.BidPrice,
			}
		}
		if err != nil {
			log.Errorf(c, "build feature set error: %v", err)
			continue
		}

		key := featuresetdb.Key{
			RequestID: zlCtx.Feature.GetZleague().GetRequestId(),
			Content: contentdb.Key{
				Type: item.ContentType(),
				ID:   item.ContentID(),
			},
		}

		if err := l.fsKV.Set(c, key, set); err != nil {
			log.Errorf(c, "set feature set error: %v", err)
			continue
		}
	}
	return nil
}

func (l *featureLogger) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}
