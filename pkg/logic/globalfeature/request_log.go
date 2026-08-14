package globalfeature

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
	"github.com/google/uuid"
	"github.com/panjf2000/ants/v2"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/json"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type requestLog struct {
	kp kafka.Producer
}

func NewRequestLog(kp kafka.Producer) (*requestLog, error) {
	return &requestLog{
		kp: kp,
	}, nil
}

func (rl *requestLog) Prepare() error { return nil }
func (rl *requestLog) Destroy() error { return nil }

func (rl *requestLog) Process(_ *macro.Env, ctx *macro.Context, _ *macro.User) error {
	c, _ := model.GetContext(ctx)
	if c.Request.GetHeader()[model.HeaderXTrafficApp] != "tardis-antenna" {
		return nil
	}
	rl.buildRequestLog(c.Request, c.DeviceInfo)
	return nil
}

func (rl *requestLog) buildRequestLog(req *odysseus.GetPromotionContentsRequest, deviceInfo *model.DeviceInfo) {
	log := &model.LogInfo{
		ExpName:       model.ExpName,
		ActionType:    model.ActionTypeRequest,
		RequestID:     req.GetRequestId(),
		UserIP:        req.GetUserIp(),
		UserAgent:     req.GetUserAgent(),
		ZaClientID:    req.GetClientId(),
		CityCode:      req.GetArea(),
		SearchWord:    req.GetQuery(),
		Refer:         deviceInfo.Refer,
		ClientVersion: deviceInfo.ClientVersion,
		ZaRequestID:   deviceInfo.ZaRequestID,
		IDFA:          deviceInfo.IDFA,
		IMEI:          deviceInfo.IMEI,
		OAID:          deviceInfo.OAID,
		Release:       deviceInfo.OsVersion,
		AndroidID:     deviceInfo.AndroidID,
		MAC:           deviceInfo.MAC,
		DeviceType:    deviceInfo.DeviceType,
		OS:            deviceInfo.OS,
		Brand:         deviceInfo.Brand,
		Model:         deviceInfo.Model,
		OperatorType:  deviceInfo.Operator,
		NetworkType:   deviceInfo.NetworkType,
		LoginUserID:   strconv.FormatInt(req.GetMemberId(), 10),
		Platform:      strconv.FormatInt(model.GetUserOS(req), 10),
		Timestamp:     strconv.FormatInt(time.Now().Unix(), 10),
		AdZoneID:      strconv.FormatInt(model.ZoneID, 10),
		StartIndex:    strconv.FormatInt(req.GetStartIndex(), 10),
		QuestionID:    strconv.FormatInt(req.GetQuestionId(), 10),
		AnswerID:      strconv.FormatInt(req.GetAnswerId(), 10),
		UserAge:       strconv.FormatInt(req.GetAge(), 10),
		UserGender:    strconv.FormatInt(req.GetGender(), 10),
		UUID:          uuid.New().String(),
		TopicList:     rl.arrayInt64ToString(req.GetTopicIds(), ","),
		IsCost:        model.DefaultIsCost,
		ContainerType: model.DefaultContainerTypeLong,
	}
	if model.IsSpecialFlow(req) {
		log.ActionType = model.ActionTypeFtRequest
	}
	if log.UserAgent == "" {
		log.UserAgent = req.GetHeader()[model.HeaderUserAgent]
	}
	if req.GetTransmission() != nil {
		log.IsCost = strconv.FormatInt(req.GetTransmission().GetIsCost(), 10)
		log.Channel = req.GetTransmission().GetZocaTransmission().GetChannel()
		log.ThirdUserID = req.GetTransmission().GetZocaTransmission().GetUid()
	}
	if len(req.GetContents()) > 0 {
		data, _ := json.Marshal(req.GetContents())
		log.Currency = string(data)
	}
	statsd.Increment(fmt.Sprintf("content_deliver_assigner.request.zone.%s.platform.%s.count", log.AdZoneID, log.Platform))
	statsd.Increment(fmt.Sprintf("content_deliver_assigner.channel.request.10005.%s.platform.%s.count", log.Channel, log.Platform))
	_ = ants.Submit(func() {
		logStr, _ := json.Marshal(log)
		msg := &kafka.ProducerMessage{Value: logStr}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
		defer cancel()
		_ = rl.kp.AsyncSend(ctx, msg)
	})
}

func (rl *requestLog) arrayInt64ToString(a []int64, sep string) string {
	if len(a) == 0 {
		return ""
	}
	ss := make([]string, 0, len(a))
	for _, i := range a {
		ss = append(ss, strconv.FormatInt(i, 10))
	}
	return strings.Join(ss, sep)
}

func (rl *requestLog) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	return nil
}
