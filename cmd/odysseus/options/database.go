package options

type Database struct {
	Name string `validate:"required"`
	App  string
}
