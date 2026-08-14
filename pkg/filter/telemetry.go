package filter

import "time"

type TelemetryFunc func(name string, duration time.Duration, count int)
