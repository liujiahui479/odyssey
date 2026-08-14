package model

type Material struct {
	GroupID int64
	TitleID int64
	DescID  int64
	ImageID int64
	Score   float64
}

type BetaDisMeta struct {
	Alpha float64
	Beta  float64
}
