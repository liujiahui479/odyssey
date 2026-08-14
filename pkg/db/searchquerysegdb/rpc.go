package searchquerysegdb

import (
	"context"
	"time"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/service/nlpservice"
)

type localService struct {
	client  *nlpservice.NLPlocalservice
	timeout time.Duration
}

func NewLocalService(client *nlpservice.NLPlocalservice, timeout time.Duration) *localService {
	return &localService{
		client:  client,
		timeout: timeout,
	}
}

func (r *localService) Get(ctx context.Context, k string) ([]string, error) {
	return r.client.TagAsCut(k, true), nil
}

func (r *localService) Set(ctx context.Context, _ string, _ []string) error {
	return nil
}

func (r *localService) Del(ctx context.Context, _ string) error {
	return nil
}
