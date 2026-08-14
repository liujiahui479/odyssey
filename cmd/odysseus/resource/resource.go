package resource

import (
	"fmt"

	"git.in.zhihu.com/ad-engine/framework/common"
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/ad-engine/framework/pipeline"
	"git.in.zhihu.com/ad-engine/framework/pipeline/stage"
	towerModel "git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/one-rpc-go/grpc-dmp_prod/dmp_prod"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	odypb "git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
	"git.in.zhihu.com/one-rpc-go/thrift-dmp_user_thrift/dmp_user_thrift"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	fSC "git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	fSU "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	strategysdk "git.in.zhihu.com/strategy-platform/strategy-sdk-golang"
	ccc "git.in.zhihu.com/thrift-go/commercial_content_center_thrift"
	"git.in.zhihu.com/thrift-go/search_rel_thrift"
	"git.in.zhihu.com/thrift-go/zrecall_service_thrift"
	"github.com/chenyanchen/db"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/actionstatsdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/cmstdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/contentdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/creativebidboostdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/dmpdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/featuresetdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/lastcontentsdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/materialgroupdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/materialstatsdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/pctcvrdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/rtadb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/tagdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/userfeaturedb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/service/nlpservice"
)

type Resource struct {
	options *options.Options

	Redis             map[string]redis.Cmdable
	PubSub            map[string]*redis.PubSub
	Database          map[string]*gorm.DB
	Strategy          map[string]*strategysdk.StrategyVersionData
	DmpService        map[string]dmp_user_thrift.UserService
	DmpProdService    map[string]dmp_prod.DmpProdServiceClient
	TagCoreService    map[string]tag_core.TagServiceClient
	CCCService        map[string]ccc.CommercialContentCenterService
	ZFeatureService   map[string]serving.FeatureServiceClient
	Predictor         map[string]serving.PredictServiceClient
	Kafka             map[string]kafka.Producer
	QueryToEmbService map[string]*search_rel_thrift.RelServiceClient
	ZrecallService    map[string]*zrecall_service_thrift.ThriftRecallServiceClient
	NLPLocalService   map[string]*nlpservice.NLPlocalservice

	ActionStatsKV          map[string]db.KV[actionstatsdb.Key, *fSC.ActionStats]
	PCtCvrKV               map[string]db.KV[pctcvrdb.Key, pctcvrdb.PCtCvrThreshold]
	ECPMKV                 map[string]db.KV[int64, model.ECPMThreshold]
	ContentActionKV        map[string]db.KV[string, *fSC.ActionStats]
	ContentChannelActionKV map[string]db.KV[string, []*fSC.ChannelActionStats]
	ContentKV              map[string]db.KV[string, []string]
	ContentScoreKV         map[string]db.KV[contentdb.Key, *model.ScoreStats]
	ContentStatsKV         map[string]db.KV[string, *model.ContentStats]
	CpaKV                  map[string]db.KV[int64, int64]
	CreativeKV             map[string]db.KV[string, *model.CreativeInfo]
	CPKV                   map[string]db.KV[towerModel.FrameUniqueID, []*promotion.CreativePromotion]

	RecallKV                   map[string]db.KV[string, macro.ItemList]
	CreativeStatsKV            map[string]db.KV[int64, map[string]string]
	CustKV                     map[string]db.KV[int64, float64]
	DeviceActionStatsKV        map[string]db.KV[string, *fSC.ActionStats]
	DeviceChannelActionStatsKV map[string]db.KV[string, []*fSC.ChannelActionStats]
	DmpKV                      map[string]db.KV[dmpdb.Key, *dmp_user_thrift.UserProfile]
	CrowdKV                    map[string]db.KV[int64, []int64]
	UserTagKV                  map[string]db.KV[int64, *tagdb.UserTagProfile]
	LastContentsKV             map[string]db.KV[lastcontentsdb.Key, *fSU.UserLastContents]
	LBCreativeKV               map[string]db.KV[int64, *model.LBCreativeInfo]
	MaterialGroupKV            map[string]db.KV[materialgroupdb.Key, []*model.Material]
	MaterialStatsKV            map[string]db.KV[materialstatsdb.Key, map[string]string]
	PromotionKV                map[string]db.KV[string, *model.PromotionInfo]
	UserSpamActionStatsKV      map[string]db.KV[int64, *fSU.SpamActionStats]
	userFeatureKV              map[string]db.KV[userfeaturedb.Key, *feature.UserInfo]
	ContentFeatureKV           map[string]db.KV[contentdb.Key, feature.ContentInfo]
	FeatureSetKV               map[string]db.KV[featuresetdb.Key, *feature.FeatureSet]
	ContentPredictScoreKV      map[string]db.KV[string, float64]
	CreativeTodayStatsKV       map[string]db.KV[cmstdb.Key, map[string]string]
	CreativeBudgetFactorKV     map[string]db.KV[cmstdb.Key, float64]
	SearchQueryEmbKV           map[string]db.KV[string, []float64]
	CreativeAvgCPCKV           map[string]db.KV[int64, float64]
	UnauditItemsKV             map[string]db.KV[int64, map[string]bool]
	SearchQuerySegKV           map[string]db.KV[string, []string]
	CreativeBidBoostKV         map[string]db.KV[int64, float64]
	CreativeDeepKV             map[string]db.KV[int64, float64]
	CreativeDeepUserKV         map[string]db.KV[creativebidboostdb.Key, float64]
	CreativeOpenPluginKV       map[string]db.KV[int64, bool]
	CreativePluginKV           map[string]db.KV[int64, []string]
	UserClickContentKV         map[string]db.KV[int64, map[string]struct{}]
	UserClickPluginKV          map[string]db.KV[int64, map[string]struct{}]
	UserConvPluginKV           map[string]db.KV[int64, map[string]struct{}]
	PluginActKV                map[string]db.KV[string, string]
	PluginMatKV                map[string]db.KV[string, []*model.Material]

	RtaConfigCache map[string]*rtadb.RtaConfigCache

	GlobalFeature  map[string]common.GlobalFeature
	ItemsFeature   map[string]common.ItemsFeature
	ItemsFilter    map[string]common.ItemsFilter
	ItemsProcessor map[string]common.ItemsProcessor
	Merger         map[string]common.Merger
	Rank           map[string]common.Rank
	Recall         map[string]common.Recall

	Stage    map[string]*stage.Stage
	Pipeline map[string]*pipeline.PipeLine

	Odysseus odypb.OdysseusServiceServer
}

//nolint:gocognit,funlen,gocyclo,cyclop // refactor this function done.
func New(opts *options.Options) (*Resource, error) {
	res := &Resource{
		options:                    opts,
		Redis:                      make(map[string]redis.Cmdable),
		PubSub:                     make(map[string]*redis.PubSub),
		Database:                   make(map[string]*gorm.DB),
		Strategy:                   make(map[string]*strategysdk.StrategyVersionData),
		DmpService:                 make(map[string]dmp_user_thrift.UserService),
		DmpProdService:             make(map[string]dmp_prod.DmpProdServiceClient),
		TagCoreService:             make(map[string]tag_core.TagServiceClient),
		CCCService:                 make(map[string]ccc.CommercialContentCenterService),
		ZFeatureService:            make(map[string]serving.FeatureServiceClient),
		Predictor:                  make(map[string]serving.PredictServiceClient),
		Kafka:                      make(map[string]kafka.Producer),
		QueryToEmbService:          make(map[string]*search_rel_thrift.RelServiceClient),
		ZrecallService:             make(map[string]*zrecall_service_thrift.ThriftRecallServiceClient),
		NLPLocalService:            make(map[string]*nlpservice.NLPlocalservice),
		ActionStatsKV:              make(map[string]db.KV[actionstatsdb.Key, *fSC.ActionStats]),
		PCtCvrKV:                   make(map[string]db.KV[pctcvrdb.Key, pctcvrdb.PCtCvrThreshold]),
		ECPMKV:                     make(map[string]db.KV[int64, model.ECPMThreshold]),
		ContentActionKV:            make(map[string]db.KV[string, *fSC.ActionStats]),
		ContentChannelActionKV:     make(map[string]db.KV[string, []*fSC.ChannelActionStats]),
		ContentKV:                  make(map[string]db.KV[string, []string]),
		ContentScoreKV:             make(map[string]db.KV[contentdb.Key, *model.ScoreStats]),
		ContentStatsKV:             make(map[string]db.KV[string, *model.ContentStats]),
		CpaKV:                      make(map[string]db.KV[int64, int64]),
		CreativeKV:                 make(map[string]db.KV[string, *model.CreativeInfo]),
		CPKV:                       make(map[string]db.KV[towerModel.FrameUniqueID, []*promotion.CreativePromotion]),
		RecallKV:                   make(map[string]db.KV[string, macro.ItemList]),
		CreativeStatsKV:            make(map[string]db.KV[int64, map[string]string]),
		CustKV:                     make(map[string]db.KV[int64, float64]),
		DeviceActionStatsKV:        make(map[string]db.KV[string, *fSC.ActionStats]),
		DeviceChannelActionStatsKV: make(map[string]db.KV[string, []*fSC.ChannelActionStats]),
		DmpKV:                      make(map[string]db.KV[dmpdb.Key, *dmp_user_thrift.UserProfile]),
		CrowdKV:                    make(map[string]db.KV[int64, []int64]),
		UserTagKV:                  make(map[string]db.KV[int64, *tagdb.UserTagProfile]),
		LastContentsKV:             make(map[string]db.KV[lastcontentsdb.Key, *fSU.UserLastContents]),
		LBCreativeKV:               make(map[string]db.KV[int64, *model.LBCreativeInfo]),
		MaterialGroupKV:            make(map[string]db.KV[materialgroupdb.Key, []*model.Material]),
		MaterialStatsKV:            make(map[string]db.KV[materialstatsdb.Key, map[string]string]),
		PromotionKV:                make(map[string]db.KV[string, *model.PromotionInfo]),
		UserSpamActionStatsKV:      make(map[string]db.KV[int64, *fSU.SpamActionStats]),
		userFeatureKV:              make(map[string]db.KV[userfeaturedb.Key, *feature.UserInfo]),
		ContentFeatureKV:           make(map[string]db.KV[contentdb.Key, feature.ContentInfo]),
		FeatureSetKV:               make(map[string]db.KV[featuresetdb.Key, *feature.FeatureSet]),
		ContentPredictScoreKV:      make(map[string]db.KV[string, float64]),
		CreativeTodayStatsKV:       make(map[string]db.KV[cmstdb.Key, map[string]string]),
		CreativeBudgetFactorKV:     make(map[string]db.KV[cmstdb.Key, float64]),
		SearchQueryEmbKV:           make(map[string]db.KV[string, []float64]),
		CreativeAvgCPCKV:           make(map[string]db.KV[int64, float64]),
		UnauditItemsKV:             make(map[string]db.KV[int64, map[string]bool]),
		SearchQuerySegKV:           make(map[string]db.KV[string, []string]),
		CreativeBidBoostKV:         make(map[string]db.KV[int64, float64]),
		CreativeDeepKV:             make(map[string]db.KV[int64, float64]),
		CreativeDeepUserKV:         make(map[string]db.KV[creativebidboostdb.Key, float64]),
		CreativeOpenPluginKV:       make(map[string]db.KV[int64, bool]),
		CreativePluginKV:           make(map[string]db.KV[int64, []string]),
		UserClickContentKV:         make(map[string]db.KV[int64, map[string]struct{}]),
		UserClickPluginKV:          make(map[string]db.KV[int64, map[string]struct{}]),
		UserConvPluginKV:           make(map[string]db.KV[int64, map[string]struct{}]),
		PluginActKV:                make(map[string]db.KV[string, string]),
		PluginMatKV:                make(map[string]db.KV[string, []*model.Material]),
		RtaConfigCache:             make(map[string]*rtadb.RtaConfigCache),
		GlobalFeature:              make(map[string]common.GlobalFeature),
		ItemsFeature:               make(map[string]common.ItemsFeature),
		ItemsFilter:                make(map[string]common.ItemsFilter),
		ItemsProcessor:             make(map[string]common.ItemsProcessor),
		Merger:                     make(map[string]common.Merger),
		Rank:                       make(map[string]common.Rank),
		Recall:                     make(map[string]common.Recall),
		Stage:                      make(map[string]*stage.Stage),
		Pipeline:                   make(map[string]*pipeline.PipeLine),
	}

	odysseusService, err := res.NewOdysseusService(opts.Odysseus)
	if err != nil {
		return nil, createResourceError("odysseus service", err)
	}

	res.Odysseus = odysseusService

	return res, nil
}

func unknownDriverError(driver string) error {
	return fmt.Errorf("unknown driver: %s", driver)
}

func resourceNotFoundError(resource string) error {
	return fmt.Errorf("resource not found: %s", resource)
}

func createResourceError(resource string, err error) error {
	return fmt.Errorf("failed to create resource %s: %w", resource, err)
}
