package util

import (
	"fmt"
	"time"
	_ "time/tzdata"
)

var DutchLocation = mustLoadLocation("Europe/Amsterdam")

var dutchMonths = [...]string{
	"januari", "februari", "maart", "april", "mei", "juni",
	"juli", "augustus", "september", "oktober", "november", "december",
}

func mustLoadLocation(name string) *time.Location {
	location, err := time.LoadLocation(name)
	if err != nil {
		panic(fmt.Sprintf("load time zone %s: %v", name, err))
	}
	return location
}

func DutchDate(t time.Time) string {
	t = t.In(DutchLocation)
	return fmt.Sprintf("%d %s %d", t.Day(), dutchMonths[t.Month()-1], t.Year())
}

func DutchDateTime(t time.Time) string {
	return DutchDate(t) + " " + t.In(DutchLocation).Format("15:04")
}
