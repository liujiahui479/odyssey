package userfeaturedb

import (
	"context"
	"time"

	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
)

type serviceKV struct {
	Cli     serving.FeatureServiceClient
	timeout time.Duration
}

func NewServiceKV(cli serving.FeatureServiceClient, t time.Duration) *serviceKV {
	return &serviceKV{
		Cli:     cli,
		timeout: t,
	}
}

func (s *serviceKV) Get(ctx context.Context, k Key) (*feature.UserInfo, error) {
	req := &serving.BatchGetFeatureInfoRequest{
		Ids: []*content.DocIdentity{
			{
				Id:      k.ID,
				DocType: content.DocType_Member,
			},
		},
		SceneCode: k.SceneCode,
	}

	if s.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, s.timeout)
		defer cancel()
	}

	resp, err := s.Cli.BatchGetFeatureInfo(ctx, req)
	if err != nil || len(resp.GetFeatureInfos()) == 0 {
		return &feature.UserInfo{}, err
	}
	return resp.GetFeatureInfos()[0].GetUserInfo(), nil
}

func (s *serviceKV) Set(ctx context.Context, _ Key, _ *feature.UserInfo) error {
	return nil
}

func (s *serviceKV) Del(ctx context.Context, _ Key) error {
	return nil
}
