package main

import (
	"context"
	"fmt"
	"strings"

	"researchops-gateway-go/internal/server"
)

func agentsCommand(ctx context.Context, app *server.App, args []string) error {
	if len(args) == 0 || args[0] == "list" {
		profiles, err := app.Store.ListAgentProfiles(ctx, 200)
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"agent_profiles": profiles})
	}
	if args[0] == "preview" {
		dir := app.Config.AgentProfileDir
		if len(args) > 1 {
			dir = args[1]
		}
		return printJSON(app.PreviewAgentProfiles(dir))
	}
	if args[0] == "scan" {
		dir := app.Config.AgentProfileDir
		if len(args) > 1 {
			dir = args[1]
		}
		return printJSONResult(app.ScanAgentProfiles(ctx, dir))
	}
	if args[0] == "archived" {
		profiles, err := app.Store.ListArchivedAgentProfiles(ctx, 200)
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"agent_profiles": profiles})
	}
	if args[0] == "archive" {
		if len(args) < 2 {
			return fmt.Errorf("agent profile id is required")
		}
		reason := "manual CLI archive"
		if len(args) > 2 {
			reason = strings.Join(args[2:], " ")
		}
		profile, err := app.Store.ArchiveAgentProfile(ctx, strings.TrimPrefix(args[1], "custom-"), reason)
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"agent_profile": profile})
	}
	if args[0] == "restore" {
		if len(args) < 2 {
			return fmt.Errorf("agent profile id is required")
		}
		reason := "manual CLI restore"
		if len(args) > 2 {
			reason = strings.Join(args[2:], " ")
		}
		profile, err := app.Store.RestoreAgentProfile(ctx, strings.TrimPrefix(args[1], "custom-"), reason)
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"agent_profile": profile})
	}
	if args[0] == "update" {
		if len(args) < 3 {
			return fmt.Errorf("agent profile id and name are required")
		}
		kind := "custom"
		if len(args) > 3 {
			kind = args[3]
		}
		capability := "manual workflow"
		if len(args) > 4 {
			capability = strings.Join(args[4:], " ")
		}
		profile, err := app.Store.UpdateAgentProfile(ctx, strings.TrimPrefix(args[1], "custom-"), args[2], kind, capability)
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"agent_profile": profile})
	}
	if args[0] != "add" {
		return fmt.Errorf("unknown agents command: %s", args[0])
	}
	if len(args) < 2 {
		return fmt.Errorf("agent name is required")
	}
	kind := "custom"
	if len(args) > 2 {
		kind = args[2]
	}
	capability := "manual workflow"
	if len(args) > 3 {
		capability = strings.Join(args[3:], " ")
	}
	profile, err := app.Store.CreateAgentProfile(ctx, args[1], kind, capability)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"agent_profile": profile})
}
