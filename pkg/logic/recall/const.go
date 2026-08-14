package recall

const (
	redisKeyAllPrefix            = "zlg-all-content:"
	redisKeyLowBudgetFreePrefix  = "zp-low-creative-free:"
	redisKeyLowBudgetCostPrefix  = "zp-low-creative-cost:"
	redisPriorWhiteListTagPrefix = "zlg-prior-recall:"
	redisKeyPriorTags            = "zlg-prior-tag"
	redisBidBoostTagPrefix       = "zlg-bid-boost-recall:"
	redisKeyBidBoostTags         = "zlg-bid-boost-tag"
)

const (
	dateFormat = "20060102"
)

const (
	defaultLowBudgetLimit   = 200
	defaultLowBudgetUnLimit = -1
)
