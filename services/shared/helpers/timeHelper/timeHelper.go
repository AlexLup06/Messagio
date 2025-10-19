package timeHelper

import (
	"fmt"
	"time"
)

func FormatMessageTime(createdAt string) string {
	parsed, err := time.Parse(time.RFC3339, createdAt)
	if err != nil {
		// For debugging only:
		fmt.Println("parse error:", err)
		return createdAt // fallback
	}

	now := time.Now()
	if parsed.Year() == now.Year() && parsed.YearDay() == now.YearDay() {
		return parsed.Format("15:04")
	}
	return parsed.Format("02 Jan 15:04")
}

// IsEarlier returns true if timeA happened earlier than timeB.
// Both strings must be parseable by time.Parse (RFC3339 or similar).
func IsEarlier(timeA, timeB string) bool {
	a, errA := time.Parse(time.RFC3339, timeA)
	b, errB := time.Parse(time.RFC3339, timeB)

	if errA != nil || errB != nil {
		return false
	}

	return a.Before(b)
}
