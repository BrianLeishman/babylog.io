package tools

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/BrianLeishman/babylog.io/go/dynamo"
)

func buildContext(ctx context.Context, uid string) string {
	var b strings.Builder
	b.WriteString("=== BABY CONTEXT ===\n")

	// Profile
	profile, err := dynamo.GetProfile(ctx, uid)
	if profile == nil {
		profile = dynamo.Profile{}
	}
	if err == nil && len(profile) > 0 {
		b.WriteString("\n## Profile\n")
		for _, f := range dynamo.ProfileFields {
			if v := profile[f.Key]; v != "" {
				b.WriteString(fmt.Sprintf("- %s: %s\n", f.Label, v))
			}
		}
		if age := profile.AgeString(time.Now()); age != "unknown" {
			b.WriteString(fmt.Sprintf("- Age: %s\n", age))
		}
	}

	loc := profile.Timezone()
	now := time.Now().In(loc)
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).UTC()
	todayEnd := todayStart.Add(24 * time.Hour)

	// Today's feedings
	feedings, _ := dynamo.GetEntries(ctx, uid, "feeding", todayStart, todayEnd)
	b.WriteString("\n## Today's Feedings\n")
	if len(feedings) == 0 {
		b.WriteString("No feedings logged yet today.\n")
	} else {
		leftCount, rightCount := 0, 0
		var totalMinutes float64
		for _, e := range feedings {
			if e.Side == "left" {
				leftCount++
			} else {
				rightCount++
			}
			if e.StartTime != "" && e.EndTime != "" {
				start, err1 := time.Parse(time.RFC3339, e.StartTime)
				end, err2 := time.Parse(time.RFC3339, e.EndTime)
				if err1 == nil && err2 == nil {
					totalMinutes += end.Sub(start).Minutes()
				}
			}

			startLocal := e.StartTime
			if t, err := time.Parse(time.RFC3339, e.StartTime); err == nil {
				startLocal = t.In(loc).Format("3:04 PM")
			}
			duration := ""
			if e.StartTime != "" && e.EndTime != "" {
				start, _ := time.Parse(time.RFC3339, e.StartTime)
				end, _ := time.Parse(time.RFC3339, e.EndTime)
				duration = fmt.Sprintf(" (%d min)", int(end.Sub(start).Minutes()))
			}
			b.WriteString(fmt.Sprintf("- %s side at %s%s\n", e.Side, startLocal, duration))
		}
		b.WriteString(fmt.Sprintf("Total: %d feedings (L:%d R:%d), %.0f min total\n", len(feedings), leftCount, rightCount, totalMinutes))
	}

	// Today's diapers
	diapers, _ := dynamo.GetEntries(ctx, uid, "diaper", todayStart, todayEnd)
	b.WriteString("\n## Today's Diapers\n")
	if len(diapers) == 0 {
		b.WriteString("No diaper changes logged yet today.\n")
	} else {
		poopCount, peeCount, bothCount := 0, 0, 0
		for _, e := range diapers {
			switch e.DiaperType {
			case "poop":
				poopCount++
			case "pee":
				peeCount++
			case "both":
				bothCount++
			}
		}
		b.WriteString(fmt.Sprintf("Total: %d changes (poop:%d pee:%d both:%d)\n", len(diapers), poopCount, peeCount, bothCount))
	}

	b.WriteString("\n=== END CONTEXT ===\n\n")
	return b.String()
}
