package options

type PubSubRedis struct {
	Name    string `validate:"required"`
	App     string
	Channel string `validate:"required"`
}
