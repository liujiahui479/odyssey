package globalfeature

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/go-redis/redis/v8"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type materialAlphaBeta struct {
	rdb redis.Cmdable

	disMeta *model.BetaDisMeta

	stopChan chan struct{}
}

func NewMaterialDisMeta(rdb redis.Cmdable) *materialAlphaBeta {
	f := &materialAlphaBeta{
		rdb:      rdb,
		stopChan: make(chan struct{}),
	}
	f.load()
	go f.loopLoad()
	return f
}

func (f *materialAlphaBeta) Prepare() error { return nil }
func (f *materialAlphaBeta) Destroy() error {
	f.stopChan <- struct{}{}
	return nil
}

func (f *materialAlphaBeta) Process(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	zlCtx, ok := model.GetContext(ctx)
	if !ok {
		return errors.New("invalid context")
	}
	if f.disMeta != nil {
		zlCtx.MaterialBeta = &model.BetaDisMeta{Alpha: f.disMeta.Alpha, Beta: f.disMeta.Beta}
	}
	return nil
}

func (f *materialAlphaBeta) Fallback(*macro.Env, *macro.Context, *macro.User) error {
	return nil
}

func (f *materialAlphaBeta) loopLoad() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			f.load()
		case <-f.stopChan:
			close(f.stopChan)
			return
		}
	}
}

func (f *materialAlphaBeta) load() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	meta, err := f.getAlphaBeta(ctx)
	if err != nil {
		log.Errorf(ctx, "get material alpha beta failed: %v", err)
		return
	}
	f.disMeta = meta
}

const materialAlphaBetaKey = "zlg-m-act:initAB"

func (f *materialAlphaBeta) getAlphaBeta(ctx context.Context) (*model.BetaDisMeta, error) {
	result, err := f.rdb.Get(ctx, materialAlphaBetaKey).Result()
	if err != nil {
		return nil, fmt.Errorf("get material alpha beta from redis failed: %w", err)
	}
	split := strings.Split(result, ":")
	if len(split) != 2 { //nolint:gomnd // two values of alpha and beta
		return nil, fmt.Errorf("invalid material alpha beta value: %s", result)
	}
	alpha, err := strconv.ParseFloat(split[0], 64)
	if err != nil {
		return nil, fmt.Errorf("invalid material alpha beta value: %s", result)
	}
	beta, err := strconv.ParseFloat(split[1], 64)
	if err != nil {
		return nil, fmt.Errorf("invalid material alpha beta value: %s", result)
	}
	return &model.BetaDisMeta{Alpha: alpha / 2, Beta: beta / 2}, nil //nolint:gomnd // @chenlongxiang: 减少影响
}
