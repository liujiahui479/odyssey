package searchqueryembdb

import (
	"context"
	"time"

	"git.in.zhihu.com/thrift-go/search_rel_thrift"
)

type RelServiceKV struct {
	client  *search_rel_thrift.RelServiceClient
	timeout time.Duration
}

func NewRelServiceKV(client *search_rel_thrift.RelServiceClient, timeout time.Duration) *RelServiceKV {
	return &RelServiceKV{
		client:  client,
		timeout: timeout,
	}
}

func (r *RelServiceKV) Get(ctx context.Context, k string) ([]float64, error) {
	req := &search_rel_thrift.RelRequest{
		Model:    search_rel_thrift.Model_BERT_COMP_TITLE_SEQ16,
		QueryRaw: &k,
	}

	if r.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, r.timeout)
		defer cancel()
	}

	resp, err := r.client.Score(ctx, req)
	if err != nil || len(resp.GetRels()) == 0 {
		return []float64{}, err
	}
	return resp.GetRels(), nil
}

func (r *RelServiceKV) Set(ctx context.Context, _ string, _ []float64) error {
	return nil
}

func (r *RelServiceKV) Del(ctx context.Context, _ string) error {
	return nil
}
