package options

type Odysseus struct {
	Pipeline string `validate:"required_if=Driver odysseus"`
}
