package options

import "git.in.zhihu.com/ad-engine/framework/common/macro"

type Stage struct {
	Name string `validate:"required"`

	ExecMode string `validate:"oneof=sequential concurrent"`

	Logics []*SelectLogic `validate:"dive"`
}

type SelectLogic struct {
	Name string `validate:"required"`

	LogicType macro.LogicType `validate:"gte=1,lte=11"`
	Async     bool
	Blacklist map[string][]string
	Whitelist map[string][]string
}
