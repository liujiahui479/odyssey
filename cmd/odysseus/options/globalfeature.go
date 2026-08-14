package options

import "git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic/globalfeature"

type GlobalFeature struct {
	Redis string `validate:"required_if=Driver material-alpha-beta"`
	Kafka string `validate:"required_if=Driver request-log"`

	Experiments []globalfeature.ExpGroup

	ChannelBonusKV string `validate:"required_if=Driver channel-bonus-factor"`

	UserFeatureKV string
	DmpKV         string
	CrowdKV       string
	UserTagKV     string

	ActionStatsKV              string
	LastContentsKV             string
	DeviceActionStatsKV        string
	DeviceChannelActionStatsKV string
	UserSpamActionStatsKV      string
	ContentPredictScoreKV      string `validate:"required_if=Driver channel-avg-lambda"`
	SearchQueryEmbKV           string `validate:"required_if=Driver query-to-emb"`
	SearchQuerySegKV           string
	UserClickContentKV         string
	UserClickPluginKV          string
	UserConvPluginKV           string

	LambdaRatio float64 `validate:"required_if=Driver channel-avg-lambda"`
}
