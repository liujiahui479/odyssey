package indexdb

import (
	"context"
	"database/sql"

	towerIndexdb "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb"
	"github.com/go-redis/redis/v8"
)

func NewIndexLoader(rdb redis.Cmdable, db *sql.DB) *towerIndexdb.IndexLoader {
	indexLoder := towerIndexdb.NewIndexLoder(nil)
	ctx := context.Background()

	indexLoder.Init(ctx, db, rdb, nil, 1, false, false)
	return indexLoder
}
