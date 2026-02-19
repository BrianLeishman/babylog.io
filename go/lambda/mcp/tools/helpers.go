package tools

import (
	"context"
	"fmt"
	"time"

	"github.com/BrianLeishman/babylog.io/go/dynamo"
)

func parseTimestamp(v string) (time.Time, error) {
	if v == "" {
		return time.Now().UTC(), nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid timestamp: %w", err)
	}
	return t.UTC(), nil
}

func todayRange(loc *time.Location) (time.Time, time.Time) {
	now := time.Now().In(loc)
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).UTC()
	end := start.Add(24 * time.Hour)
	return start, end
}

func userTimezone(ctx context.Context, uid string) *time.Location {
	profile, err := dynamo.GetProfile(ctx, uid)
	if err != nil || profile == nil {
		return time.UTC
	}
	return profile.Timezone()
}
