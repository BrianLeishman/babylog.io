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
	Register(logFeeding)
	Register(getFeeding)
}

func logFeeding(s *Spec) {
	s.Define("log_feeding",
		mcp.WithDescription("Log a breastfeeding session. Use this when the user tells you about a feeding."),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithOpenWorldHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithString("side", mcp.Description("Which breast: left or right"), mcp.Required()),
		mcp.WithString("start_time", mcp.Description("ISO 8601 timestamp when feeding started. IMPORTANT: call get_current_time first to get the correct time and offset. Example: 2026-02-08T17:30:00-05:00."), mcp.Required()),
		mcp.WithString("end_time", mcp.Description("ISO 8601 timestamp when feeding ended. If not provided, feeding is still in progress.")),
		mcp.WithString("notes", mcp.Description("Optional notes")),
	)

	s.Handler(func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		uid, err := mcpauth.UserID(ctx)
		if err != nil {
			return nil, err
		}

		side := req.GetString("side", "")
		if side != "left" && side != "right" {
			return nil, fmt.Errorf("side must be \"left\" or \"right\", got %q", side)
		}

		startTime, err := parseTimestamp(req.GetString("start_time", ""))
		if err != nil {
			return nil, fmt.Errorf("invalid start_time: %w", err)
		}

		entry := dynamo.Entry{
			UID:       uid,
			SK:        dynamo.MakeSK("feeding"),
			Type:      "feeding",
			Side:      side,
			StartTime: startTime.Format(time.RFC3339),
			Notes:     req.GetString("notes", ""),
			CreatedAt: startTime.Format(time.RFC3339),
		}

		if v := req.GetString("end_time", ""); v != "" {
			endTime, err := parseTimestamp(v)
			if err != nil {
				return nil, fmt.Errorf("invalid end_time: %w", err)
			}
			entry.EndTime = endTime.Format(time.RFC3339)
		}

		if err := dynamo.PutEntry(ctx, entry); err != nil {
			return nil, fmt.Errorf("save feeding entry: %w", err)
		}

		loc := userTimezone(ctx, uid)
		localTime := startTime.In(loc).Format("Mon Jan 2 3:04 PM")

		duration := ""
		if entry.EndTime != "" {
			end, _ := time.Parse(time.RFC3339, entry.EndTime)
			dur := end.Sub(startTime)
			duration = fmt.Sprintf(" (%d min)", int(dur.Minutes()))
		}

		return mcp.NewToolResultText(fmt.Sprintf(
			"Logged feeding: %s side at %s (%s)%s",
			side, localTime, loc.String(), duration,
		)), nil
	})
}

func getFeeding(s *Spec) {
	s.Define("get_feeding",
		mcp.WithDescription("Get feeding entries for a date range. Defaults to today."),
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

		entries, err := dynamo.GetEntries(ctx, uid, "feeding", from, to)
		if err != nil {
			return nil, err
		}

		if len(entries) == 0 {
			return mcp.NewToolResultText("No feeding entries found for that date range."), nil
		}

		b, _ := json.MarshalIndent(entries, "", "  ")
		return mcp.NewToolResultText(string(b)), nil
	})
}
