package options

import "time"

type Pipeline struct {
	Name string `validate:"required"`

	Stages []string `validate:"required"`

	Timeout time.Duration
}
