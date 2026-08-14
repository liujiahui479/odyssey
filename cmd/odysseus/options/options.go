package options

type Options struct {
	Redis             []Resource[Redis]         `validate:"dive"`
	PubSub            []Resource[PubSubRedis]   `validate:"dive"`
	Database          []Resource[Database]      `validate:"dive"`
	Strategy          []Resource[Strategy]      `validate:"dive"`
	DmpService        []Resource[Service]       `validate:"dive"`
	DmpProdService    []Resource[Service]       `validate:"dive"`
	TagCoreService    []Resource[Service]       `validate:"dive"`
	CCCService        []Resource[Service]       `validate:"dive"`
	ZFeatureService   []Resource[Service]       `validate:"dive"`
	Predictor         []Resource[Service]       `validate:"dive"`
	Kafka             []Resource[KafkaProducer] `validate:"dive"`
	QueryToEmbService []Resource[Service]       `validate:"dive"`
	ZrecallService    []Resource[Service]       `validate:"dive"`
	NlpLocalService   []Resource[Service]       `validate:"dive"`

	CreativeKV                 []Resource[KV] `validate:"dive"`
	LBCreativeKV               []Resource[KV] `validate:"dive"`
	PromotionKV                []Resource[KV] `validate:"dive"`
	ContentKV                  []Resource[KV] `validate:"dive"`
	CPKV                       []Resource[KV] `validate:"dive"`
	RecallKV                   []Resource[KV] `validate:"dive"`
	MaterialGroupKV            []Resource[KV] `validate:"dive"`
	MaterialStatsKV            []Resource[KV] `validate:"dive"`
	ChannelBonusKV             []Resource[KV] `validate:"dive"`
	CreativeStatsKV            []Resource[KV] `validate:"dive"`
	ContentScoreKV             []Resource[KV] `validate:"dive"`
	ContentStatsKV             []Resource[KV] `validate:"dive"`
	CpaKV                      []Resource[KV] `validate:"dive"`
	GlobalCpaKV                []Resource[KV] `validate:"dive"`
	CustKV                     []Resource[KV] `validate:"dive"`
	ContentActionKV            []Resource[KV] `validate:"dive"`
	ContentChannelActionKV     []Resource[KV] `validate:"dive"`
	UserFeatureKV              []Resource[KV] `validate:"dive"`
	ContentFeatureKV           []Resource[KV] `validate:"dive"`
	DmpKV                      []Resource[KV] `validate:"dive"`
	CrowdKV                    []Resource[KV] `validate:"dive"`
	UserTagKV                  []Resource[KV] `validate:"dive"`
	ActionStatsKV              []Resource[KV] `validate:"dive"`
	PCtCvrKV                   []Resource[KV] `validate:"dive"`
	ECPMKV                     []Resource[KV] `validate:"dive"`
	LastContentsKV             []Resource[KV] `validate:"dive"`
	DeviceActionStatsKV        []Resource[KV] `validate:"dive"`
	DeviceChannelActionStatsKV []Resource[KV] `validate:"dive"`
	UserSpamActionStatsKV      []Resource[KV] `validate:"dive"`
	FeatureSetKV               []Resource[KV] `validate:"dive"`
	ContentPredictScoreKV      []Resource[KV] `validate:"dive"`
	CreativeTodayStatsKV       []Resource[KV] `validate:"dive"`
	CreativeBudgetFactorKV     []Resource[KV] `validate:"dive"`
	SearchQueryEmbKV           []Resource[KV] `validate:"dive"`
	CreativeAvgCPCKV           []Resource[KV] `validate:"dive"`
	UnauditItemsKV             []Resource[KV] `validate:"dive"`
	SearchQuerySegKV           []Resource[KV] `validate:"dive"`
	CreativeBidBoostKV         []Resource[KV] `validate:"dive"`
	CreativeDeepKV             []Resource[KV] `validate:"dive"`
	CreativeDeepUserKV         []Resource[KV] `validate:"dive"`
	CreativeOpenPluginKV       []Resource[KV] `validate:"dive"`
	CreativePluginKV           []Resource[KV] `validate:"dive"`
	UserClickContentKV         []Resource[KV] `validate:"dive"`
	UserClickPluginKV          []Resource[KV] `validate:"dive"`
	UserConvPluginKV           []Resource[KV] `validate:"dive"`
	PluginActKV                []Resource[KV] `validate:"dive"`
	PluginMatKV                []Resource[KV] `validate:"dive"`
	RtaConfigKV                []Resource[KV] `validate:"dive"`

	GlobalFeature  []Resource[GlobalFeature]  `validate:"dive"`
	ItemsFeature   []Resource[ItemsFeature]   `validate:"dive"`
	ItemsFilter    []Resource[ItemsFilter]    `validate:"dive"`
	ItemsProcessor []Resource[ItemsProcessor] `validate:"dive"`
	Merger         []Resource[Merger]         `validate:"dive"`
	Rank           []Resource[Rank]           `validate:"dive"`
	Recall         []Resource[Recall]         `validate:"dive"`

	Stage    []Stage    `validate:"dive"`
	Pipeline []Pipeline `validate:"dive"`

	Odysseus Resource[Odysseus] `validate:"required"`
}
