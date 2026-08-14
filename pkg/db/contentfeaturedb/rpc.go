package contentfeaturedb

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	content1 "git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"github.com/chenyanchen/db"
	"github.com/panjf2000/ants/v2"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/contentdb"
)

type rpcKV struct {
	featureService serving.FeatureServiceClient
	scene          string
	timeout        time.Duration

	actionStatsKV        db.KV[string, *content1.ActionStats]
	channelActionStatsKV db.KV[string, []*content1.ChannelActionStats]
}

func NewRPC(
	featureService serving.FeatureServiceClient,
	code string,
	timeout time.Duration,
	actionStatsKV db.KV[string, *content1.ActionStats],
	channelActionStatsKV db.KV[string, []*content1.ChannelActionStats],
) *rpcKV {
	return &rpcKV{
		featureService:       featureService,
		scene:                code,
		timeout:              timeout,
		actionStatsKV:        actionStatsKV,
		channelActionStatsKV: channelActionStatsKV,
	}
}

type contextKey struct{}

func WithMemberID(ctx context.Context, memberID int64) context.Context {
	return context.WithValue(ctx, contextKey{}, memberID)
}

func fromContext(ctx context.Context) int64 {
	memberID, _ := ctx.Value(contextKey{}).(int64)
	return memberID
}

func (s *rpcKV) Get(ctx context.Context, key contentdb.Key) (feature.ContentInfo, error) {
	var (
		actionStatsKey = actionStatsKey(key)

		wg = &sync.WaitGroup{}

		contentFeature     *feature.ContentInfo
		actionStats        *content1.ActionStats
		channelActionStats []*content1.ChannelActionStats
		err                error
	)

	wg.Add(3)

	_ = ants.Submit(func() {
		defer wg.Done()

		innerContentFeature, innerErr := s.getContentFeature(ctx, key)
		if innerErr != nil {
			err = innerErr
			return
		}
		contentFeature = innerContentFeature
	})

	_ = ants.Submit(func() {
		defer wg.Done()

		innerActionStats, innerErr := s.actionStatsKV.Get(ctx, actionStatsKey)
		if innerErr != nil {
			err = innerErr
			return
		}
		actionStats = innerActionStats
	})

	_ = ants.Submit(func() {
		defer wg.Done()

		innerChannelActionStats, innerErr := s.channelActionStatsKV.Get(ctx, actionStatsKey)
		if innerErr != nil {
			err = innerErr
			return
		}
		channelActionStats = innerChannelActionStats
	})

	wg.Wait()

	if err != nil {
		return feature.ContentInfo{}, err
	}

	contentFeature.ZleagueContent.ContentActionStats = actionStats
	contentFeature.ZleagueContent.ContentChannelActionStats = channelActionStats

	return *contentFeature, nil
}

func (s *rpcKV) getContentFeature(ctx context.Context, key contentdb.Key) (*feature.ContentInfo, error) {
	req := &serving.BatchGetFeatureInfoRequest{
		Ids:       []*content.DocIdentity{{DocType: contentdb.ConvertContentType(key.Type), Id: key.ID}},
		SceneCode: s.scene,

		RequestUser: &serving.RequestUser{MemberId: fromContext(ctx)},
	}

	if s.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, s.timeout)
		defer cancel()
	}

	resp, err := s.featureService.BatchGetFeatureInfo(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("BatchGetFeatureInfo failed: %w", err)
	}

	if len(resp.GetFeatureInfos()) == 0 || resp.FeatureInfos[0].ContentInfo == nil {
		return nil, errors.New("not found")
	}

	resp.FeatureInfos[0].ContentInfo.ZplusInfo = &content1.ZplusInfo{}
	return resp.GetFeatureInfos()[0].GetContentInfo(), nil
}

func actionStatsKey(key contentdb.Key) string {
	return convertContentType(key.Type) + ":" + strconv.FormatInt(key.ID, 10)
}

func convertContentType(typ macro.ContentType) string {
	switch typ {
	case macro.ContentType_UNKNOWN:
		return "unknown"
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

func (s *rpcKV) Set(context.Context, contentdb.Key, feature.ContentInfo) error {
	return nil
}

func (s *rpcKV) Del(ctx context.Context, ks contentdb.Key) error {
	return nil
}
