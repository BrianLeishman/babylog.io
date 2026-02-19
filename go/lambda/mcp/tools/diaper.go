package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/BrianLeishman/babylog.io/go/dynamo"
	mcpauth "github.com/BrianLeishman/babylog.io/go/lambda/mcp/auth"
	"github.com/mark3labs/mcp-go/mcp"
)

func init() {
	Register(logDiaper)
	Register(getDiaper)
}

func logDiaper(s *Spec) {
	s.Define("log_diaper",
		mcp.WithDescription("Log a diaper change. Use this when the user tells you about a diaper change."),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithOpenWorldHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithString("diaper_type", mcp.Description("Type of diaper: poop, pee, or both"), mcp.Required()),
		mcp.WithString("notes", mcp.Description("Optional notes")),
		mcp.WithString("timestamp", mcp.Description("ISO 8601 timestamp. IMPORTANT: call get_current_time first to get the correct time and offset. Example: 2026-02-08T17:30:00-05:00."), mcp.Required()),
	)

	s.Handler(func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		uid, err := mcpauth.UserID(ctx)
		if err != nil {
			return nil, err
		}

		diaperType := req.GetString("diaper_type", "")
		if diaperType != "poop" && diaperType != "pee" && diaperType != "both" {
			return nil, fmt.Errorf("diaper_type must be \"poop\", \"pee\", or \"both\", got %q", diaperType)
		}

		ts, err := parseTimestamp(req.GetString("timestamp", ""))
		if err != nil {
			return nil, err
		}

		entry := dynamo.Entry{
			UID:        uid,
			SK:         dynamo.MakeSK("diaper"),
			Type:       "diaper",
			DiaperType: diaperType,
			Notes:      req.GetString("notes", ""),
			CreatedAt:  ts.Format(time.RFC3339),
		}

		if err := dynamo.PutEntry(ctx, entry); err != nil {
			return nil, fmt.Errorf("save diaper entry: %w", err)
		}

		loc := userTimezone(ctx, uid)
		localTime := ts.In(loc).Format("Mon Jan 2 3:04 PM")

		return mcp.NewToolResultText(fmt.Sprintf(
			"Logged diaper change: %s at %s (%s)",
			diaperType, localTime, loc.String(),
		)), nil
	})
}

func getDiaper(s *Spec) {
	s.Define("get_diaper",
		mcp.WithDescription("Get diaper change entries for a date range. Defaults to today."),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithString("from", mcp.Description("Start date, ISO 8601 (e.g. 2026-02-05)")),
		mcp.WithString("to", mcp.Description("End date, ISO 8601 (e.g. 2026-02-05)")),
	)

	s.Handler(func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		uid, err := mcpauth.UserID(ctx)
		if err != nil {
			return nil, err
		}

		loc := userTimezone(ctx, uid)
		from, to := todayRange(loc)
		if v := req.GetString("from", ""); v != "" {
			t, err := time.ParseInLocation("2006-01-02", v, loc)
			if err != nil {
				return nil, fmt.Errorf("invalid from date: %w", err)
			}
			from = t.UTC()
		}
		if v := req.GetString("to", ""); v != "" {
			t, err := time.ParseInLocation("2006-01-02", v, loc)
			if err != nil {
				return nil, fmt.Errorf("invalid to date: %w", err)
			}
			to = t.AddDate(0, 0, 1).UTC()
		}

		entries, err := dynamo.GetEntries(ctx, uid, "diaper", from, to)
		if err != nil {
			return nil, err
		}

		if len(entries) == 0 {
			return mcp.NewToolResultText("No diaper entries found for that date range."), nil
		}

		b, _ := json.MarshalIndent(entries, "", "  ")
		return mcp.NewToolResultText(string(b)), nil
	})
}
