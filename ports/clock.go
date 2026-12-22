package ports

import "time"

// Clock abstracts system time so domain logic and tests stay deterministic.
type Clock interface {
	Now() time.Time
}
