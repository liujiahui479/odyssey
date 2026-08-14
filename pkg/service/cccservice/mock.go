package cccservice

import (
	"context"

	ccc "git.in.zhihu.com/thrift-go/commercial_content_center_thrift"
)

type commercialContentCenter struct{}

func NewCCC() *commercialContentCenter {
	return &commercialContentCenter{}
}

func (c *commercialContentCenter) GetCommercialContentTrackURLs(context.Context, *ccc.Request) (r []*ccc.ContentTracks, err error) {
	return []*ccc.ContentTracks{}, nil
}

func (c *commercialContentCenter) BatchGetContent(context.Context, *ccc.ContentReq) (r *ccc.ContentResp, err error) {
	return &ccc.ContentResp{}, nil
}

func (c *commercialContentCenter) GetZPlusTrack(context.Context, *ccc.ZPlusTrackRequest) (r *ccc.ZPlusTrackResponse, err error) {
	return &ccc.ZPlusTrackResponse{}, nil
}

func (c *commercialContentCenter) GetCommercialQueryType(context.Context, *ccc.BrandWordRequest) (r *ccc.BrandWordResponse, err error) {
	return &ccc.BrandWordResponse{}, nil
}
