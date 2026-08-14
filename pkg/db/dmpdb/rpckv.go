package dmpdb

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/thrift-dmp_user_thrift/dmp_user_thrift"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/typconv"
)

type dmpFeature struct {
	us dmp_user_thrift.UserService
}

func NewRPCKV(d dmp_user_thrift.UserService) *dmpFeature {
	return &dmpFeature{
		us: d,
	}
}

func (s *dmpFeature) Get(ctx context.Context, k Key) (*dmp_user_thrift.UserProfile, error) {
	dmpParam := &dmp_user_thrift.ThirdUserProfileParam{
		OneID: k.OneID,
		WithFields: []dmp_user_thrift.WithField{
			dmp_user_thrift.WithField_FieldGeneral,
		},
	}
	if k.Gender != -1 {
		dmpParam.Gender = (*dmp_user_thrift.UserGender)(&k.Gender)
	}
	if k.Age != -1 {
		dmpParam.Age = typconv.TTP(int32(k.Age))
	}
	r, err := s.us.GetUserProfileByOneID(ctx, dmpParam)
	if err == nil && r != nil {
		return &dmp_user_thrift.UserProfile{
			Age:    r.Age,
			Gender: r.Gender,
		}, nil
	}

	return &dmp_user_thrift.UserProfile{}, err
}

func (s *dmpFeature) Set(ctx context.Context, _ Key, _ *dmp_user_thrift.UserProfile) error {
	return nil
}

func (s *dmpFeature) Del(ctx context.Context, _ Key) error {
	return nil
}
