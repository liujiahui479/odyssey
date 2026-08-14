package model

const (
	AnswerType string = "1"
	PostType   string = "2"
	ZVideoType string = "3"
	PinType    string = "4"
)

type CreativeInfo struct {
	ID                          string   `json:"ct"`
	PID                         string   `json:"pt"`
	CreativeID                  int64    `json:"creative_id" prop:"creative_id" dt:"number" alias:"订单id"`
	UID                         int64    `json:"uid"`
	ContentGroupID              int64    `json:"content_group_id"`
	Content                     string   `json:"content"`
	ContentID                   int64    `json:"content_id" prop:"content_id" dt:"number" alias:"内容id"`
	AuthorID                    int64    `json:"author_member_id"`
	ContentType                 string   `json:"content_type" prop:"content_type" dt:"number" alias:"内容类型"`
	Imps                        int64    `json:"imps"`
	View                        int64    `json:"view"`
	Pv                          int64    `json:"pv"`
	ViewTracks                  []string `json:"imptrackers"`
	ClickTracks                 []string `json:"clicktrackers"`
	ValidTracks                 []string `json:"validtrackers"`
	ActivityInfo                string   `json:"activity_info"`
	ContentPluginRelation       []string `json:"content_plugin_relation"`
	ZmStatus                    int64    `json:"zm_status" prop:"zm_status" dt:"number" alias:"审核状态"`
	SimHashID                   int64    `json:"sim_hash_id"`
	QuestionID                  int64    `json:"question_id"`
	ContentAttachUID            int64    `json:"content_attach_uid"`
	Title                       string   `json:"title"`
	ClusterID                   string   `json:"cluster_id"`
	ContentLandingURL           string   `json:"landing_url"`
	ParentID                    int64    `json:"parent_id"`
	BootState                   int64    `json:"boot_state"`
	TagoreSecondLevels          []int32  `json:"tagore_second_levels"`
	ContentPluginDomainRelation string   `json:"content_plugin_domain_relation"`
	IsVideoAnswer               bool     `json:"is_video_answer"`
	PluginHasCallback           int      `json:"plugin_has_callback"`
	CheckBudget                 int      `json:"check_budget"`
	IsGoods                     int      `json:"is_goods"`
	Placement                   int      `json:"placement" prop:"placement" dt:"number" alias:"搜索订单"`
	IsBuySearchKeyword          int      `json:"is_buy_search_keyword"`
	SearchWordRecall            int      `json:"search_word_recall"`
}

type LBCreativeInfo struct {
	PreciseServingLevel int64 `json:"precise_serving_level"`
	Expire              int64 `json:"expire_time"`
}

type CreativeMeta struct {
	CustID                   int64
	ProductUID               int64
	UserIndustryID           int64
	TrafficSource            int64
	Price                    int64
	BidType                  int64
	OcpxGoal                 int64
	OcpcStatus               int64
	ConversionPrice          int64
	CpcToOcpcConversionPrice int64
	ShouldOcpc               bool
	ShouldCpcToOcpc          bool
	IsSet                    bool
	Materials                *[]*Material
	MediaTypeIds             []int64
	MaterialAct              map[string]string
	RealTimeStats            map[string]string
	PluginIDs                []string
	PluginAct                map[string]string
}

func ConvertContentTypeToStr(t string) string {
	switch t {
	case "1":
		return "answer"
	case "2":
		return "post"
	case "3":
		return "zvideo"
	case "4":
		return "pin"
	default:
		return "unknown"
	}
}
