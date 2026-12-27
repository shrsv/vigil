package main

import "github.com/shrsv/vigil/internal/mobile"

// Phone is what decides whether a phone will let Vigil prompt on time, for
// Settings to show. It is empty on a computer.
type Phone struct {
	Notifications bool              `json:"notifications"` // allowed
	ExactAlarms   bool              `json:"exactAlarms"`   // allowed
	Unrestricted  bool              `json:"unrestricted"`  // not battery optimised
	Maker         string            `json:"maker"`
	NextAlarm     int64             `json:"nextAlarm"` // unix milliseconds; 0 when none is set
	Alarms        []mobile.LogEntry `json:"alarms"`    // newest last
}
