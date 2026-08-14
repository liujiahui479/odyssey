package model

type AdZoneInfo struct {
	ID              int64   `gorm:"column:id"`
	Status          int64   `gorm:"column:status"`
	CPCBidFloor     float64 `gorm:"column:content_bid_floor"`
	FollowBidFloor  float64 `gorm:"column:follow_bid_floor"`
	VoteUpBidFloor  float64 `gorm:"column:voteup_bid_floor"`
	CommentBidFloor float64 `gorm:"column:comment_bid_floor"`
}
