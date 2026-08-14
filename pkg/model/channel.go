package model

type Channel struct {
	ID          int64  `prop:"channel_id_ctx" dt:"number" alias:"渠道id"`
	BudgetLevel int64  `prop:"channel_budget_level" dt:"number" alias:"渠道预算配额"`
	LowBudget   string `prop:"channel_low_budget_level" dt:"number" alias:"渠道低预算配额"`
	PosID       string `prop:"pos_id_ctx" dt:"number" alias:"内容位id"`

	// Deprecated: Bonus相关 应业务方要求下线功能，保利润率，当前不做功于插件成本.

	BonusFactor       float64
	BonusCvrPower     float64
	BonusUpperBounder float64
	BonusStrategy     string
}
