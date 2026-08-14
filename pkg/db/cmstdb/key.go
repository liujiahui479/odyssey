package cmstdb

type Key struct {
	CostType    int8
	CreativeID  int64
	ZoneID      string
	ProductType string
}

type ProductType string

const (
	NORMAL        ProductType = "0"
	BOOTCOST      ProductType = "1"
	SEARCHBIDWORD ProductType = "2"
	SHARESEARCH   ProductType = "3"
)
