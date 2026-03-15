package utils

import (
	"fmt"
	"time"
)

// TimeAgo converts a timestamp into a relative human-readable string
func TimeAgo(t time.Time) string {
	duration := time.Since(t)

	day := 24 * time.Hour

	if duration < time.Minute {
		return fmt.Sprintf("%ds ago", int(duration.Seconds()))
	}
	if duration < time.Hour {
		return fmt.Sprintf("%dm ago", int(duration.Minutes()))
	}

	if duration < day {
		return fmt.Sprintf("%dh ago", int(duration.Hours()))
	}

	if duration < 30*day {
		return fmt.Sprintf("%dd ago", int(duration.Hours()/24))
	}

	if duration < 365*day {
		return fmt.Sprintf("%dmo ago", int(duration.Hours()/24/30))
	}

	return fmt.Sprintf("%dy ago", int(duration.Hours()/24/365))
}
