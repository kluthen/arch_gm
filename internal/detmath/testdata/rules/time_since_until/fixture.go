package fixture

import "time"

func elapsed(t time.Time) (time.Duration, time.Duration) {
	return time.Since(t), time.Until(t)
}
