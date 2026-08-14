package featuresetdb

import "git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/contentdb"

type Key struct {
	RequestID string
	Content   contentdb.Key
}
