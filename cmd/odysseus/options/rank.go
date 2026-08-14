package options

type Rank struct {
	Max             int `validate:"required_if=Driver prerank"`
	WhitelistMax    int `validate:"required_if=Driver prerank"`
	WhitelistExtra  bool
	CtrUpperBounder float64 `validate:"required_if=Driver simple"`
	CtrLowerBounder float64 `validate:"required_if=Driver simple"`
}
