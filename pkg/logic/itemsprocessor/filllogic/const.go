package filllogic

const currencyPriority int64 = 40

const (
	adSourceZhiPlus = "zhi_plus"
)

const (
	trackTypeView  = 1
	trackTypeViewX = 2
	trackTypeClick = 3
)

const (
	mixInfo string = "__MIX__INFO__"
)

const (
	callBackDomain        = "sugar.zhihu.com"
	callBackSI            = "__SESSIONID__"
	callBackAID           = "__ADID__"
	callBackCID           = "__CREATIVEID__"
	callBackEvent         = "__EVENTTYPE__"
	callBackValue         = "__EVENTVALUE__"
	callBackTS            = "__TIMESTAMP__"
	callBackCBED          = "__CBED__"
	callBackMixID  string = "__CMIXID__"
)

const (
	defaultOS            = "__OS__"
	defaultIDFA          = "__IDFA__"
	defaultIMEI          = "__IMEI__"
	defaultCallBack      = "__CALLBACK__"
	defaultIP            = "__IP__"
	defaultLanding       = "__LANDING__"
	defaultOriginal      = "__ORIGINAL__"
	defaultAndroid       = "__ANDROIDID__"
	defaultUA            = "__UA__"
	defaultSessionID     = "__SESSIONID__"
	defaultWIKI          = "__WIKI__"
	defaultCreative      = "__CREATIVE__"
	defaultZhihuCreative = "__ZCREATIVE__"
	defaultOAID          = "__OAID__"
	defaultRequestID     = "__REQUESTID__"
	defaultContentID     = "__CONTENT_ID__"
	defaultContentType   = "__CONTENT_TYPE__"
	defaultAdvertiserID  = "__ADVERTISER_ID__"
)

const (
	tanxIDFA       = defaultIDFA
	tanxIMEI       = defaultIMEI
	tanxCallBack   = defaultCallBack
	tanxCAMPAIGNID = "__CAMPAIGN_ID__"
	tanxAID        = "__AID__"
	tanxCID        = "__CID__"
	tanxREQUESTID  = "__REQUEST_ID__"
	tanxADVID      = "__ADV_ID__"
)

const (
	miaoZhenOS        = defaultOS
	miaoZhenIP        = defaultIP
	miaoZhenIDFA      = defaultIDFA
	miaoZhenIMEI      = defaultIMEI
	miaoZhenRequestID = defaultRequestID
	miaoZhenCallBack  = defaultCallBack
)

const (
	yunTaiCAID = "__CAID__"
)

const (
	networkTypeWIFI string = "wifi"
	networkType2G   string = "2g"
	networkType3G   string = "3g"
	networkType4G   string = "4g"
)

const (
	thirdTanx     = "tanx.com"
	thirdMiaoZhen = "miaozhen.com"
	thirdYunTai   = "alihealth.taobao.com"
)

const (
	aliUdAgentID = 532318
)

const (
	validFillMinCtr = 0.04
	validFillMaxCtr = 0.2

	validFillMinRate = 0.3
	validFillMaxRate = 0.5
)
