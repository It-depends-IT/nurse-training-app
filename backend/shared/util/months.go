package util

import "time"

func AddMonths(t time.Time, months int) time.Time {
	local := t.In(DutchLocation)
	later := local.AddDate(0, months, 0)
	if later.Day() != local.Day() {
		// spillover in next month
		later = later.AddDate(0, 0, -later.Day())
	}
	return later.In(t.Location())
}
