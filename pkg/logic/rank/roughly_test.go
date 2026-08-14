package rank

import (
	"fmt"
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

func itemContext() *model.ItemContext {
	return &model.ItemContext{
		ChannelContentStat: model.ContentStat{
			AllStat: &model.ContentStats{
				Views:        100,
				Clicks:       100,
				Costs:        100,
				PluginClicks: 100,
			},
		},
	}
}

func Test_preRanker_Process(t *testing.T) {

	othersRecalledItem := macro.ItemBuilder().WithRecallType([]macro.RecallType{macro.RecallType_AllRecall}).Build()
	whitelistRecalledItem := macro.ItemBuilder().WithRecallType([]macro.RecallType{macro.RecallType_WhiteList}).Build()
	model.SetItemContext(othersRecalledItem, itemContext())
	model.SetItemContext(whitelistRecalledItem, itemContext())
	items := macro.ItemList{othersRecalledItem, whitelistRecalledItem}

	type args struct {
		env   *macro.Env
		ctx   *macro.Context
		usr   *macro.User
		items macro.ItemList
	}
	tests := []struct {
		name    string
		ranker  *roughlyRanker
		args    args
		want    macro.ItemList
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name:    "max=0, whitelistMax=0, extraWhitelist=false",
			ranker:  NewRoughlyRanker(0, 0, false),
			args:    args{env: &macro.Env{}, items: items},
			want:    nil,
			wantErr: assert.NoError,
		}, {
			name:    "max=0, whitelistMax=0, extraWhitelist=true",
			ranker:  NewRoughlyRanker(0, 0, true),
			args:    args{env: &macro.Env{}, items: items},
			want:    nil,
			wantErr: assert.NoError,
		}, {
			name:    "max=0, whitelistMax=1, extraWhitelist=false",
			ranker:  NewRoughlyRanker(0, 1, false),
			args:    args{env: &macro.Env{}, items: items},
			want:    nil,
			wantErr: assert.NoError,
		}, {
			name:    "max=0, whitelistMax=1, extraWhitelist=true",
			ranker:  NewRoughlyRanker(0, 1, true),
			args:    args{env: &macro.Env{}, items: items},
			want:    macro.ItemList{whitelistRecalledItem},
			wantErr: assert.NoError,
		}, {
			name:    "max=1, whitelistMax=0, extraWhitelist=false",
			ranker:  NewRoughlyRanker(1, 0, false),
			args:    args{env: &macro.Env{}, items: items},
			want:    macro.ItemList{whitelistRecalledItem},
			wantErr: assert.NoError,
		}, {
			name:    "max=1, whitelistMax=0, extraWhitelist=true",
			ranker:  NewRoughlyRanker(1, 0, false),
			args:    args{env: &macro.Env{}, items: items},
			want:    macro.ItemList{whitelistRecalledItem},
			wantErr: assert.NoError,
		}, {
			name:    "max=1, whitelistMax=1, extraWhitelist=false",
			ranker:  NewRoughlyRanker(1, 1, false),
			args:    args{env: &macro.Env{}, items: items},
			want:    macro.ItemList{whitelistRecalledItem},
			wantErr: assert.NoError,
		}, {
			name:    "max=1, whitelistMax=1, extraWhitelist=true",
			ranker:  NewRoughlyRanker(1, 1, true),
			args:    args{env: &macro.Env{}, items: items},
			want:    macro.ItemList{whitelistRecalledItem, othersRecalledItem},
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.ranker.Process(tt.args.env, tt.args.ctx, tt.args.usr, tt.args.items)
			if !tt.wantErr(t, err, fmt.Sprintf("Process(%v, %v, %v, %v)", tt.args.env, tt.args.ctx, tt.args.usr, tt.args.items)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Process(%v, %v, %v, %v)", tt.args.env, tt.args.ctx, tt.args.usr, tt.args.items)
		})
	}
}
