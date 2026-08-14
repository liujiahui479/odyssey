package dmpservice

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/thrift-dmp_user_thrift/dmp_user_thrift"
)

type dmp struct{}

func NewDmp() *dmp {
	return &dmp{}
}

func (d *dmp) GetUserProfile(context.Context, *dmp_user_thrift.GetUserProfileParam) (r *dmp_user_thrift.UserProfile, err error) {
	return &dmp_user_thrift.UserProfile{}, nil
}

func (d *dmp) GetUserProfileByOneID(ctx context.Context, param *dmp_user_thrift.ThirdUserProfileParam) (r *dmp_user_thrift.ThirdUserProfile, err error) {
	return &dmp_user_thrift.ThirdUserProfile{}, nil
}
