package model

type ContentStat struct {
	DocStat            *ContentStats
	CustStat           *ContentStats
	IndustryStat       *ContentStats
	IndustryParentStat *ContentStats
	AllStat            *ContentStats
}

type ContentStats struct {
	Views        float64 `redis:"views"`
	Clicks       float64 `redis:"clicks"`
	Costs        float64 `redis:"costs"`
	PluginClicks float64 `redis:"plugclicks"`
}

func (cs *ContentStats) DefaultPCtr() float64 {
	if cs.Clicks > 0 && cs.Views > 0 && cs.Clicks < cs.Views {
		return cs.Clicks / cs.Views
	}
	return 0.0
}

func (cs *ContentStats) PlugCTR() float64 {
	if cs.PluginClicks > 0 && cs.Clicks > 0 && cs.PluginClicks < cs.Clicks {
		return cs.PluginClicks / cs.Clicks
	}
	return 0.0
}
