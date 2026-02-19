package tools

import (
	"context"
	"fmt"
	"time"

	"github.com/BrianLeishman/babylog.io/go/dynamo"
	mcpauth "github.com/BrianLeishman/babylog.io/go/lambda/mcp/auth"
	"github.com/mark3labs/mcp-go/mcp"
)

func init() {
	Register(updateFeeding)
	Register(updateDiaper)
	Register(deleteEntry)
}

func updateFeeding(s *Spec) {
	s.Define("update_feeding",
		mcp.WithDescription("Update an existing feeding entry. Pass the entry's sk (sort key) and any fields to change."),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithOpenWorldHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithString("sk", mcp.Description("The sort key of the entry to update"), mcp.Required()),
		mcp.WithString("side", mcp.Description("New side: left or right")),
		mcp.WithString("start_time", mcp.Description("New start time, ISO 8601")),
		mcp.WithString("end_time", mcp.Description("New end time, ISO 8601")),
		mcp.WithString("notes", mcp.Description("New notes")),
	)

	s.Handler(func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		uid, err := mcpauth.UserID(ctx)
		if err != nil {
			return nil, err
		}

		sk := req.GetString("sk", "")
		fields := map[string]interface{}{}

		if v := req.GetString("side", ""); v != "" {
			if v != "left" && v != "right" {
				return nil, fmt.Errorf("side must be \"left\" or \"right\", got %q", v)
			}
			fields["side"] = v
		}
		if v := req.GetString("start_time", ""); v != "" {
			ts, err := parseTimestamp(v)
			if err != nil {
				return nil, err
			}
			fields["startTime"] = ts.Format(time.RFC3339)
			fields["createdAt"] = ts.Format(time.RFC3339)
		}
		if v := req.GetString("end_time", ""); v != "" {
			ts, err := parseTimestamp(v)
			if err != nil {
				return nil, err
			}
			fields["endTime"] = ts.Format(time.RFC3339)
		}
		if v := req.GetString("notes", ""); v != "" {
			fields["notes"] = v
		}

		if len(fields) == 0 {
			return mcp.NewToolResultText("No fields to update."), nil
		}

		if err := dynamo.UpdateEntry(ctx, uid, sk, fields); err != nil {
			return nil, fmt.Errorf("update feeding entry: %w", err)
		}

		return mcp.NewToolResultText(fmt.Sprintf("Updated feeding entry %s", sk)), nil
	})
}

func updateDiaper(s *Spec) {
	s.Define("update_diaper",
		mcp.WithDescription("Update an existing diaper entry. Pass the entry's sk (sort key) and any fields to change."),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithOpenWorldHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithString("sk", mcp.Description("The sort key of the entry to update"), mcp.Required()),
		mcp.WithString("diaper_type", mcp.Description("New type: poop, pee, or both")),
		mcp.WithString("timestamp", mcp.Description("New ISO 8601 timestamp")),
		mcp.WithString("notes", mcp.Description("New notes")),
	)

	s.Handler(func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		uid, err := mcpauth.UserID(ctx)
		if err != nil {
			return nil, err
		}

		sk := req.GetString("sk", "")
		fields := map[string]interface{}{}

		if v := req.GetString("diaper_type", ""); v != "" {
			if v != "poop" && v != "pee" && v != "both" {
				return nil, fmt.Errorf("diaper_type must be \"poop\", \"pee\", or \"both\", got %q", v)
			}
			fields["diaperType"] = v
		}
		if v := req.GetString("notes", ""); v != "" {
			fields["notes"] = v
		}
		if v := req.GetString("timestamp", ""); v != "" {
			ts, err := parseTimestamp(v)
			if err != nil {
				return nil, err
			}
			fields["createdAt"] = ts.Format(time.RFC3339)
		}

		if len(fields) == 0 {
			return mcp.NewToolResultText("No fields to update."), nil
		}

		if err := dynamo.UpdateEntry(ctx, uid, sk, fields); err != nil {
			return nil, fmt.Errorf("update diaper entry: %w", err)
		}

		return mcp.NewToolResultText(fmt.Sprintf("Updated diaper entry %s", sk)), nil
	})
}

func deleteEntry(s *Spec) {
	s.Define("delete_entry",
		mcp.WithDescription("Delete an entry by its sort key."),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithOpenWorldHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(true),
		mcp.WithString("sk", mcp.Description("The sort key of the entry to delete"), mcp.Required()),
	)

	s.Handler(func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		uid, err := mcpauth.UserID(ctx)
		if err != nil {
			return nil, err
		}

		sk := req.GetString("sk", "")
		if err := dynamo.DeleteEntry(ctx, uid, sk); err != nil {
			return nil, fmt.Errorf("delete entry: %w", err)
		}

		return mcp.NewToolResultText(fmt.Sprintf("Deleted entry %s", sk)), nil
	})
}
