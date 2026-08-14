package options

type Resource[T any] struct {
	Name    string `validate:"required"`
	Driver  string `validate:"required"`
	Options T
}
