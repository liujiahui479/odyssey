package pctcvrdb

type Key struct {
	ChannelID int64
	CostType  int8
}

type PCtCvrThreshold struct {
	Tail5  float64 `redis:"5"`
	Tail10 float64 `redis:"10"`
	Tail20 float64 `redis:"20"`
	Tail30 float64 `redis:"30"`
	Tail40 float64 `redis:"40"`
	Tail50 float64 `redis:"50"`
}

const (
	CostTypeCPC  = 0
	CostTypeOCPC = 5
)
