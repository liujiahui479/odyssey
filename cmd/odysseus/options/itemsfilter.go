package options

type ItemsFilter struct {
	DropRate float64 `validate:"required_if=Driver random,min=0,max=1"`

	DeliverRate struct {
		Inside    map[int8]int
		Outside   map[int8]int
		LbOutside map[int8]int
	}

	PCtCvrKV string
	ECPMKV   string

	PluginClickRate map[int64]int64

	PosThreshold   map[string]float64 `validate:"required_if=Driver ctr_threshold"`
	UnauditItemsKV string             `validate:"required_if=Driver content_audit"`

	CosSimThreshold float64
	RecallThreshold float64
	Union           bool

	Strategy string
	Action   string

	RtaConfigCache string `validate:"required_if=Driver rta_advertiser"`
}
