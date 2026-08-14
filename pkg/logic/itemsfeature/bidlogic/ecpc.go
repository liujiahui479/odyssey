package bidlogic

import (
	"context"
	"errors"
	"math"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"
	"github.com/panjf2000/ants/v2"
	"golang.org/x/exp/slices"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/metrics"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
	rand2 "git.in.zhihu.com/commercial/zplus-odyssey/pkg/rand"
)

type ecpc struct {
	defaultLambda float64
	upperBounder  float64
	lowerBounder  float64
	pctrExpo      float64
	pfrExpo       float64
	shouldNormal  bool

	kv db.KV[string, float64]
}

func NewEcpc(kv db.KV[string, float64], upperBounder, lowerBounder, pctrExpo, pfrExpo float64, shouldNormal bool) *ecpc {
	return &ecpc{
		defaultLambda: 1.0,
		upperBounder:  upperBounder,
		lowerBounder:  lowerBounder,
		kv:            kv,
		pctrExpo:      pctrExpo,
		pfrExpo:       pfrExpo,
		shouldNormal:  shouldNormal,
	}
}

func (f *ecpc) Prepare() error { return nil }
func (f *ecpc) Destroy() error { return nil }

func (f *ecpc) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	zlCtx, ok := model.GetContext(ctx)
	if !ok {
		return errors.New("invalid context")
	}
	channel := zlCtx.Channel
	channelID := strconv.FormatInt(channel.ID, 10)
	channelPosID := channelID + ":" + channel.PosID

	rand := rand2.GetRand()
	defer rand2.PutRand(rand)

	for _, item := range items {
		itemContext, _ := model.GetItemContext(item)
		originLambda := f.calcEcpcLambda(itemContext.AvgFinishRatio, itemContext.PredictFR)
		statsd.TimeInMilliseconds(metrics.Prefix+".ecpc.lambda_origin", originLambda)

		originLambda = math.Pow(originLambda, itemContext.PredictCTR*f.pctrExpo+itemContext.PredictFR*f.pfrExpo)

		if f.shouldNormal {
			itemContext.Lambda = f.clipEcpcLambda(originLambda / zlCtx.ChannelAvgLambda)
		} else {
			itemContext.Lambda = f.clipEcpcLambda(originLambda)
		}
		statsd.TimeInMilliseconds(metrics.Prefix+".ecpc.lambda", itemContext.Lambda)

		r := rand.Float64()

		if slices.Contains(item.RecallType(), macro.RecallType_AllRecall) && r > 0.05 {
			continue
		} else if r > 0.1 {
			continue
		}

		contentKey := itemContext.ContentKey
		predictFR := itemContext.PredictFR

		_ = ants.Submit(func() {

			backgroundContext, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()

			if f.shouldNormal {
				f.recordLambda(backgroundContext, channelID, itemContext.Lambda)
			}

			f.recordPredictFR(backgroundContext, channelPosID, contentKey, predictFR)
		})
	}

	return nil
}

func (f *ecpc) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

func (f *ecpc) calcEcpcLambda(avgScore, score float64) float64 {
	if score <= 0.0 || avgScore <= 0.0 {
		return f.defaultLambda
	}
	return f.clipEcpcLambda(score / avgScore)
}

func (f *ecpc) clipEcpcLambda(lambda float64) float64 {
	if lambda > f.upperBounder {
		return f.upperBounder
	}
	if lambda < f.lowerBounder {
		return f.lowerBounder
	}
	return lambda
}

func (f *ecpc) recordLambda(ctx context.Context, channelID string, lambda float64) {

	if err := f.kv.Set(ctx, channelID+":origin", lambda); err != nil {
		log.Errorf(ctx, "set ecpc lambda error:%v", err)
	}
}

func (f *ecpc) recordPredictFR(ctx context.Context, channelPosID, contentKey string, predictFR float64) {

	if err := f.kv.Set(ctx, channelPosID+":"+contentKey, predictFR); err != nil {
		log.Errorf(ctx, "failed to set content predict score [%v] feature error:%v", contentKey, err)
	}
}
