package typconv

func TTP[T any](v T) *T {
	return &v
}
