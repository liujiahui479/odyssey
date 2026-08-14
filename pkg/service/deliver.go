package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/ad-engine/framework/pipeline"
	"git.in.zhihu.com/ad-engine/framework/scheduler"
	"git.in.zhihu.com/ad-engine/framework/tools/gf"
	odypb "git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feed"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"github.com/google/uuid"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type odysseusService struct {
	odypb.UnimplementedOdysseusServiceServer

	pipe *pipeline.PipeLine
}

func NewDeliverService(pipe *pipeline.PipeLine) *odysseusService {
	return &odysseusService{
		pipe: pipe,
	}
}

func (s *odysseusService) GetPromotionContents(
	ctx context.Context,
	req *odypb.GetPromotionContentsRequest,
) (*odypb.GetPromotionContentsResponse, error) {

	s.buildHeader(req)
	c, errC := s.buildContext(req)
	if errC != nil {
		return nil, fmt.Errorf("build context failed: %w", errC)
	}
	u, errU := s.buildUser(req)
	if errU != nil {
		return nil, fmt.Errorf("build context failed: %w", errU)
	}
	env := s.buildEnv(ctx)
	defer func() {
		env.GF().Flush()
	}()
	items, err := scheduler.Run(s.pipe, env, c, u)
	if err != nil {
		return nil, err
	}

	return &odypb.GetPromotionContentsResponse{
		Contents: s.ItemsToPromotionContents(items),
	}, nil
}

func (s *odysseusService) buildEnv(ctx context.Context) *macro.Env {
	return macro.EnvBuilder().WithCtx(ctx).WithGF(gf.NewGFWithSize(1024*10, 256, 128, 256)).Build()
}

func (s *odysseusService) buildContext(req *odypb.GetPromotionContentsRequest) (*macro.Context, error) {
	zlCtx, err := model.NewContext(req)
	if err != nil {
		return nil, fmt.Errorf("build context failed: %w", err)
	}
	ctx := macro.ContextBuilder().
		WithRequestID(req.GetRequestId()).
		WithZoneID(int64(req.GetZone())).
		WithSource(macro.Source(req.GetSource())).
		WithQueryInfo(&macro.QueryInfo{
			Query:              req.GetQuery(),
			BertEmbedding_64d:  nil,
			BertEmbedding_128d: nil,
			QueryTree:          "",
			MainQueryTree:      "",
			QueryProfile:       nil,
		}).
		WithContentInfo(&feature.ContentInfo{
			Ai:                  nil,
			Meta:                nil,
			Common:              nil,
			CreatorInfo:         nil,
			VideoProfile:        nil,
			Media:               nil,
			Drama:               nil,
			Forecast:            nil,
			EmbeddingInfo:       nil,
			Parent:              nil,
			DramaZvideo:         nil,
			PvId:                "",
			Label:               nil,
			OlrLabel:            nil,
			OldLabel:            nil,
			AdCreative:          nil,
			KmItem:              nil,
			Cross:               nil,
			RouteQuestion:       nil,
			TextEmbeddingInfo:   nil,
			PushItem:            nil,
			Growth:              nil,
			Profile:             nil,
			Stats:               nil,
			ZleagueContent:      nil,
			ZplusSearchContent:  nil,
			SearchDocInfo:       nil,
			SimLastN:            nil,
			Version:             "",
			ListWiseInfo:        nil,
			ZplusInfo:           nil,
			TagCoreInfo:         nil,
			TagCoreInfoUpgrade:  nil,
			Query:               nil,
			ContentBrushFeature: nil,
			NegativeFeedback:    nil,
			SceneCode:           "",
		}).
		WithNextVideoInfo(&macro.NextVideo{
			CurrentZvideoInfo: macro.VideoInfo{},
			LastViewZvideos:   nil,
		}).
		WithNextArticleInfo(&macro.NextArticle{}).
		WithPromotionParam(req).
		WithUserInfo(&feed.UserInfo{
			MemberId:       0,
			ClientId:       "",
			HashId:         "",
			UserIp:         "",
			UserAgent:      "",
			IsVip:          false,
			BlockKeywordOn: false,
			CreatedAt:      0,
		}).
		WithContextInfo(&feed.ContextInfo{
			AllHeaders:    nil,
			AllParams:     nil,
			SessionToken:  "",
			RequestId:     "",
			FeedRequestId: "",
			PageNumber:    0,
		}).
		WithBlackList(&serving.BlackList{
			Doc:           nil,
			Topic:         nil,
			SuppressTopic: nil,
			FilterTopic:   nil,
			BlockMids:     nil,
			Tagore:        nil,
		}).
		WithAbParams(map[string]string{}).
		Build()
	prepareLogField(ctx, req, zlCtx.DeviceInfo)
	model.SetContext(ctx, zlCtx)
	return ctx, nil
}

func (s *odysseusService) buildUser(req *odypb.GetPromotionContentsRequest) (*macro.User, error) {
	zlUser, err := model.NewUser(req)
	if err != nil {
		return nil, fmt.Errorf("build user failed: %w", err)
	}
	user := macro.UserBuilder().
		WithMemberID(req.GetMemberId()).
		WithMemberHashID(req.GetMemberHashId()).
		WithPlatform(macro.Platform(req.GetPlatform())).
		WithUserIP(req.GetUserIp()).
		WithClientID(fmt.Sprintf("%s:%s",
			req.GetTransmission().GetZocaTransmission().GetChannel(),
			zlUser.Feature.ZleagueUser.ChannelUserId)).
		WithArea(req.GetArea()).
		WithLiveArea(req.GetLiveArea()).
		WithTopicIds(req.GetTopicIds()).
		WithUserIndustryIds(req.GetUserIndustryIds()).
		WithUserProfile(req.GetUserProfile()).
		WithOS(model.GetUserOS(req)).
		WithGender(req.GetGender()).
		WithAge(req.GetAge()).
		Build()
	model.SetUser(user, zlUser)
	return user, nil
}

func (s *odysseusService) buildHeader(req *odypb.GetPromotionContentsRequest) {

	if req.GetHeader()[model.HeaderXTrafficApp] != "tardis-antenna" {
		return
	}
	kv := make(map[string]string, len(req.GetHeader()))
	for k, v := range req.GetHeader() {
		kv[strings.ToLower(k)] = v
	}
	req.Header = kv
	req.Header[model.HeaderXZaRequestID] = req.GetRequestId()
	req.RequestId = uuid.New().String()
	req.Preview = req.Header[model.HeaderXAdPreview]

	if source, ok := req.Header[model.HeaderTrafficSource]; ok && source == "office" {
		req.IsDebug = true
	}
}

func (s *odysseusService) ItemToPromotionContent(item *macro.Item) *odypb.PromotionContent {
	itemCtx, _ := model.GetItemContext(item)
	if itemCtx == nil || itemCtx.PromotionContent == nil {
		return nil
	}
	proContent := itemCtx.PromotionContent
	return &odypb.PromotionContent{
		ContentId:        proContent.GetContentId(),
		ContentType:      proContent.GetContentType(),
		Extra:            proContent.GetExtra(),
		BidPrice:         proContent.GetBidPrice(),
		Price:            proContent.GetPrice(),
		PvId:             proContent.GetPvId(),
		Priority:         proContent.GetPriority(),
		IndustryId:       proContent.GetIndustryId(),
		Ecpm:             proContent.GetEcpm(),
		EndpointTrack:    proContent.GetEndpointTrack(),
		CreativeId:       proContent.GetCreativeId(),
		HistoryCtr:       proContent.GetHistoryCtr(),
		OcpxType:         proContent.GetOcpxType(),
		OcpxPrice:        proContent.GetOcpxPrice(),
		Allowance:        proContent.GetAllowance(),
		AdvertiserId:     proContent.GetAdvertiserId(),
		QuestionId:       proContent.GetQuestionId(),
		RespTransmission: proContent.GetRespTransmission(),
		OcpxGoal:         proContent.GetOcpxGoal(),
		AuthorId:         proContent.GetAuthorId(),
		Ctr:              proContent.GetHistoryCtr(),
		Cvr:              proContent.GetCvr(),
		DeepCvr:          proContent.GetDeepCvr(),
		CostType:         proContent.GetCostType(),
		IsPreview:        proContent.GetIsPreview(),
		Strategy:         proContent.GetStrategy(),
		RecallType:       proContent.RecallType,
		PluginId:         proContent.PluginId,
		BusinessExtra:    proContent.BusinessExtra,
	}
}

func (s *odysseusService) ItemsToPromotionContents(items []*macro.Item) []*odypb.PromotionContent {
	offset := len(items)
	if offset > model.ZocaCnt {
		offset = model.ZocaCnt
	}
	contents := make([]*odypb.PromotionContent, 0, offset)
	for index := 0; index < offset; index++ {
		result := s.ItemToPromotionContent(items[index])
		if result == nil {
			continue
		}
		contents = append(contents, result)
	}
	return contents
}

func prepareLogField(ctx *macro.Context, param *odypb.GetPromotionContentsRequest, _ *model.DeviceInfo) {
	ctx.SetInt64(platformKey, model.GetUserOS(param))
	ctx.SetInt64(timeStampKey, time.Now().Unix())
	ctx.SetInt64(adZoneIDKey, model.ZoneID)
	ctx.SetString(uuidKey, uuid.New().String())
	ctx.SetString(topicListKey, Int64Slices2String(param.GetTopicIds(), ","))
	ctx.SetString(expNameKey, model.ExpName)

	actionType := model.ActionTypeRequest
	if model.IsSpecialFlow(param) {
		actionType = model.ActionTypeFtRequest
	}
	ctx.SetString(requestActionTypeKey, actionType)

	if len(param.GetContents()) > 0 {
		data, _ := json.Marshal(param.GetContents())
		ctx.SetString(currencyKey, string(data))
	}

	isCost := model.DefaultIsCost
	if tm := param.GetTransmission(); tm != nil {
		isCost = strconv.FormatInt(tm.GetIsCost(), 10)
		ctx.SetString(channelKey, tm.GetZocaTransmission().GetChannel())
		ctx.SetString(thirdUserIDKey, tm.GetZocaTransmission().GetUid())
		if infos := tm.GetZocaTransmission().GetImpInfo(); len(infos) > 0 {
			ctx.SetString(thirdAppNameKey, url.PathEscape(infos[0].GetAppName()))
		}
		ctx.SetString(thirdZoneIDKey, tm.GetZocaTransmission().GetExtraInfo()["posid"])

	}
	ctx.SetString(isCostKey, isCost)
}

func Int64Slices2String(a []int64, delim string) string {
	return strings.Trim(strings.ReplaceAll(fmt.Sprint(a), " ", delim), "[]")
}
