package options

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type ItemsProcessor struct {
	Kafka string `validate:"required_if=Driver fill"`

	Track *TrackOptions `validate:"required_if=Driver fill"`

	Dev bool

	VirtualZone bool
}

type TrackOptions struct {
	TrackURL          string   `validate:"required"`
	Haproxy           string   `validate:"required"`
	BidHaproxy        string   `validate:"required"`
	CallbackURL       string   `validate:"required"`
	PlutusCallbackURL string   `validate:"required"`
	Xor               *XorInfo `validate:"required"`
}

type XorInfo struct {
	PubKey string `validate:"required"`
	CrcLen int    `validate:"required"`
}

func (tp *TrackOptions) GetTrackURL() string {
	return tp.TrackURL
}

func (tp *TrackOptions) GetPlutusCallbackURL() string {
	return tp.PlutusCallbackURL
}

func (tp *TrackOptions) GetCallbackURL() string {
	return tp.CallbackURL
}

func (tp *TrackOptions) GetHaproxy() string {
	return tp.Haproxy
}

func (tp *TrackOptions) GetBidHaproxy() string {
	return tp.BidHaproxy
}

func (tp *TrackOptions) GetPubKey() string {
	if tp.Xor == nil || tp.Xor.PubKey == "" {
		log.Error(context.Background(), "track xor pub_key is empty ")
		return ""
	}
	return tp.Xor.PubKey
}

func (tp *TrackOptions) GetCrcLen() int {
	if tp.Xor == nil || tp.Xor.CrcLen == 0 {
		log.Error(context.Background(), "track xor crc_len is empty ")
		return 0
	}
	return tp.Xor.CrcLen
}
