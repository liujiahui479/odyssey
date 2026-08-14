package tagdb

import (
	"context"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
)

const (
	tagCoreAppGroupCode = "commercial_user_profile_zplus"
	tagCoreSceneCode    = "commercial_engineering"
	userVisitCity       = "user_visit_city"
	aiUserAge           = "ai_user_age"
	aiUserGender        = "ai_user_gender"
)

type tagFeature struct {
	tsc    tag_core.TagServiceClient
	tagSDK *TagSDK
}

func NewRPCKV(ts tag_core.TagServiceClient) *tagFeature {
	return &tagFeature{
		tsc:    ts,
		tagSDK: NewTagSDK(),
	}
}

func (s *tagFeature) Get(ctx context.Context, id int64) (*UserTagProfile, error) {

	param := s.buildTagCoreParam(id)
	objectProfiles, err := s.tsc.BatchGetTag(ctx, param)
	if err != nil {
		log.Errorf(ctx, "tag core rpc fail, error: %v", err)
		return nil, err
	}

	utp := &UserTagProfile{
		Age:      AgeUnknown,
		Gender:   GenderUnknown,
		LiveCity: 990000,
	}

	if objectProfiles == nil || len(objectProfiles.Profile) == 0 {
		log.Errorf(ctx, "tag core rpc profile is nil: %+v", param)
		return utp, nil
	}

	for _, op := range objectProfiles.GetProfile() {
		if op == nil {
			continue
		}
		if op.ObjIdentity.Id == id {
			return s.parseUserProfile(op), nil
		}
	}

	return utp, nil
}

func (s *tagFeature) Set(ctx context.Context, id int64, tag *UserTagProfile) error {
	return nil
}

func (s *tagFeature) Del(ctx context.Context, id int64) error {
	return nil
}

func (s *tagFeature) buildTagCoreParam(id int64) *tag_core.BatchGetTagRequest {
	return &tag_core.BatchGetTagRequest{
		ObjParams: []*tag_core.ObjParams{
			{
				ObjID:   strconv.FormatInt(id, 10),
				ObjType: tag_core.ObjType_User,
			},
		},
		AppGroupCode: tagCoreAppGroupCode,
		SceneCode:    tagCoreSceneCode,
	}
}

func (s *tagFeature) parseUserProfile(op *tag_core.ObjectProfile) *UserTagProfile {
	ret := &UserTagProfile{}
	for tagName, tag := range op.Tags {
		if tag == nil || len(tag.TagItems) == 0 {
			continue
		}

		switch tagName {
		case aiUserAge:
			ret.Age = s.tagSDK.Age(tag.TagItems[0].TagValueInfos)
		case aiUserGender:
			ret.Gender = s.tagSDK.Gender(tag.TagItems[0].TagValueInfos)
		case userVisitCity:
			ret.LiveCity = s.tagSDK.LiveCity(tag.TagItems[0].TagValueInfos)
		}
	}
	return ret
}
