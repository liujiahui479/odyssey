package model

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
)

type CP struct {
	CI *CreativeInfo
	PI *PromotionInfo
}

func GetCP(item *macro.Item) *CP {
	cp, ok := item.Cps().(*CP)
	if ok {
		return cp
	}
	return nil
}
