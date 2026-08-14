package options

import "time"

type ItemsFeature struct {
	MaterialGroupKV        string             `validate:"required_if=Driver material-group"`
	AuditMaterialGroupKV   string             `validate:"required_if=Driver material-group"`
	NoArticleImageChannels map[int64]struct{} `validate:"required_if=Driver material-group"`

	MaterialStatsKV string `validate:"required_if=Driver material-action"`

	ContentScoreKV string `validate:"required_if=Driver content-score"`

	ContentStatsKV string `validate:"required_if=Driver content-stats"`

	CpaKV string `validate:"required_if=Driver expected-cpa"`

	CustKV string `validate:"required_if=Driver cust"`

	ContentActionKV        string `validate:"required_if=Driver content-action"`
	ContentChannelActionKV string `validate:"required_if=Driver content-channel-action"`

	ContentPredictScoreKV string `validate:"required_if=Driver content-predict-score"`

	UpperBounder float64 `validate:"required_if=Driver ecpc"`
	LowerBounder float64 `validate:"required_if=Driver ecpc"`
	PctrExpo     float64 `validate:"required_if=Driver ecpc"`
	PfrExpo      float64 `validate:"required_if=Driver ecpc"`
	ShouldNormal bool    `validate:"required_if=Driver ecpc"`

	CreativeTodayStatsKV string  `validate:"required_if=Driver creative-today-stats"`
	MaxJfb               float64 `validate:"required_if=Driver creative-today-stats"`

	CreativeBudgetFactorKV string `validate:"required_if=Driver creative-bf"`

	CreativeBidBoostKV string             `validate:"required_if=Driver creative-bid-boost"`
	DefaultBidBoost    float64            `validate:"required_if=Driver creative-bid-boost"`
	CreativeDeepKV     string             `validate:"required_if=Driver creative-deep"`
	CreativeDeepUserKV string             `validate:"required_if=Driver creative-deep"`
	PcvrExpo           float64            `validate:"required_if=Driver bid-boost"`
	PDeepUserExpo      float64            `validate:"required_if=Driver bid-boost"`
	PDeepExpo          float64            `validate:"required_if=Driver bid-boost"`
	PosBidBoost        map[string]float64 `validate:"required_if=Driver bid-boost-plugin"`

	CreativeAvgCPCKV      string  `validate:"required_if=Driver search-bid"`
	SearchCPCMinBidPrice  float64 `validate:"required_if=Driver search-bid"`
	SearchOCPXMinBidPrice float64 `validate:"required_if=Driver search-bid"`

	Ratio float64 `validate:"required_if=Driver pctr-adjust"`

	CreativeOpenPluginKV string `validate:"required_if=Driver creative-open-plugin"`
	CreativePluginKV     string `validate:"required_if=Driver creative-plugin"`
	PluginActKV          string `validate:"required_if=Driver plugin-act"`
	PluginMatKV          string `validate:"required_if=Driver plugin-material"`

	Predictor string `validate:"required_if=Driver predictor"`
	Model     string `validate:"required_if=Driver predictor"`
	Timeout   time.Duration

	Source   string `validate:"required_if=Driver paginator"`
	PageSize int    `validate:"required_if=Driver paginator"`

	Scene         string `validate:"required_if=Driver abtest"`
	Group         string `validate:"required_if=Driver abtest"`
	DefaultRanker string `validate:"required_if=Driver abtest"`
	Strategies    []struct {
		Value  string `validate:"required"`
		Ranker string `validate:"required"`
	} `validate:"dive"`

	CreativeStatsKV string `validate:"required_if=Driver creative-stats"`

	ContentFeatureKV string `validate:"required_if=Driver content-feature"`

	FeatureSetKV string
	SampleSize   int `validate:"required_with=FeatureSetKV"`

	SplitPercent uint32 `validate:"max=100"`
	Logger1      string
	Logger2      string
	Logger3      string

	Mysql            string        `validate:"required_if=Driver bonus-bulling"`
	ReloadInterval   time.Duration `validate:"required_with=Mysql"`
	NlpLocalService  string
	SearchQuerySegKV string

	WindowSize int
}
