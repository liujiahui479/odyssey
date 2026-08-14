package crowddb

import (
	"context"
	"errors"
	"time"

	"git.in.zhihu.com/one-rpc-go/grpc-dmp_prod/dmp_prod"
)

type corwdFeature struct {
	dpc     dmp_prod.DmpProdServiceClient
	timeout time.Duration
}

func NewRPCKV(dp dmp_prod.DmpProdServiceClient, t time.Duration) *corwdFeature {
	return &corwdFeature{
		dpc:     dp,
		timeout: t,
	}
}

func (s *corwdFeature) Get(ctx context.Context, id int64) ([]int64, error) {
	if id == 0 {
		return nil, errors.New("id is required")
	}
	if s.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, s.timeout)
		defer cancel()
	}
	crowds, err := s.dpc.CrowdList(ctx, &dmp_prod.CrowdListRequest{
		MemberID: id,
	})

	if err != nil || crowds.Data == nil {
		return nil, err
	}

	res := make([]int64, 0, len(crowds.Data.List))
	for _, v := range crowds.Data.List {
		res = append(res, v.CrowdID)
	}

	return res, nil
}

func (s *corwdFeature) Set(ctx context.Context, id int64, cids []int64) error {
	return nil
}

func (s *corwdFeature) Del(ctx context.Context, id int64) error {
	return nil
}
