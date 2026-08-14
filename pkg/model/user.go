package model

import (
	"fmt"
	"strconv"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	odypb "git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	userfeature "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"
)

const (
	BayesFirst   = "bayes_first"
	Theme        = "theme"
	InterestWord = "interest_word"
)

type User struct {
	Request *odypb.GetPromotionContentsRequest

	OneID int64

	Feature *feature.UserInfo

	Tags map[string][]int64

	ClickContent map[string]struct{}
	ClickPlugin  map[string]struct{}
	ConvPlugin   map[string]struct{}
}

func NewUser(req *odypb.GetPromotionContentsRequest) (*User, error) {
	if req.GetTransmission() == nil || req.GetTransmission().GetZocaTransmission() == nil {
		return nil, fmt.Errorf("parse req transmission or zoca transmission failed")
	}

	var oneID int64
	extra := req.GetTransmission().GetZocaTransmission().GetExtraInfo()
	if v, ok := extra["one_id"]; ok {
		if val, err := strconv.ParseInt(v, 10, 64); err == nil {
			oneID = val
		}
	}

	return &User{
		Request: req,
		OneID:   oneID,
		Feature: newUserFeature(req),
		Tags:    make(map[string][]int64),
	}, nil
}

func newUserFeature(req *odypb.GetPromotionContentsRequest) *feature.UserInfo {
	zocaTransmission := req.GetTransmission().GetZocaTransmission()
	return &feature.UserInfo{
		ZleagueUser: &userfeature.ZleagueUser{
			MemberId:      GetExtraValue(req, "zm_user_id", "0"),
			ChannelUserId: zocaTransmission.GetUid(),
			MatchTopic:    req.GetTopicIds(),
			Gender:        int32(req.GetGender()),
			Age:           int32(req.GetAge()),
			Keyword:       zocaTransmission.GetKeywords(),
			Interest:      zocaTransmission.GetInterests(),
			Area:          req.GetArea(),
			LiveArea:      req.GetLiveArea(),
			UserSpamStat:  &userfeature.UserSpamStat{},
		},
	}
}

const userKey = "model_user"

func SetUser(user *macro.User, c *User) {
	user.Set(userKey, c)
}

func GetUser(user *macro.User) (*User, bool) {
	u, ok := user.Get(userKey)
	if !ok {
		return nil, false
	}
	return u.(*User), true
}
