package server

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"researchops-gateway-go/internal/agentscan"
	"researchops-gateway-go/internal/store"
)

type AgentsResponse struct {
	Agents        []AgentDescriptor `json:"agents"`
	Executor      string            `json:"executor,omitempty"`
	ExecutorError string            `json:"executor_error,omitempty"`
	RegistryError string            `json:"registry_error,omitempty"`
}

type AgentDescriptor struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Capability  string `json:"capability"`
	Status      string `json:"status"`
	Tone        string `json:"tone"`
	Ready       bool   `json:"ready"`
	Configured  bool   `json:"configured"`
	Available   bool   `json:"available"`
	Planned     bool   `json:"planned"`
	Custom      bool   `json:"custom"`
	ConfigRoute string `json:"config_route,omitempty"`
	WorkRoute   string `json:"work_route,omitempty"`
	JobType     string `json:"job_type,omitempty"`
	MemoryScope string `json:"memory_scope,omitempty"`
}

type AgentScanResponse struct {
	Directory     string                `json:"directory"`
	Files         int                   `json:"files"`
	Valid         int                   `json:"valid"`
	Imported      int                   `json:"imported"`
	Updated       int                   `json:"updated"`
	Skipped       int                   `json:"skipped"`
	Errors        []agentscan.ScanError `json:"errors"`
	AgentProfiles []store.AgentProfile  `json:"agent_profiles"`
}

type AgentScanPreviewResponse struct {
	Directory string                `json:"directory"`
	Files     int                   `json:"files"`
	Valid     int                   `json:"valid"`
	Skipped   int                   `json:"skipped"`
	Errors    []agentscan.ScanError `json:"errors"`
	Profiles  []AgentScanProfile    `json:"profiles"`
}

type AgentScanProfile struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Capability  string `json:"capability"`
	File        string `json:"file"`
	MemoryScope string `json:"memory_scope"`
}

func (a *App) agentsRoot(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, a.agentRegistry(r.Context()))
	case http.MethodPost:
		if !localOriginAllowed(r.Header.Get("Origin")) {
			writeError(w, http.StatusForbidden, errors.New("agent profile writes are limited to the local console origin"))
			return
		}
		var req struct {
			Name       string `json:"name"`
			Kind       string `json:"kind"`
			Capability string `json:"capability"`
		}
		if err := readJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		profile, err := a.Store.CreateAgentProfile(r.Context(), req.Name, req.Kind, req.Capability)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"agent": customAgentDescriptor(profile)})
	default:
		methodNotAllowed(w)
	}
}

func (a *App) agentSubroutes(w http.ResponseWriter, r *http.Request) {
	if strings.Trim(r.URL.Path, "/") == "agents/scan" {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, a.PreviewAgentProfiles(a.configSnapshot().AgentProfileDir))
		case http.MethodPost:
			if !localOriginAllowed(r.Header.Get("Origin")) {
				writeError(w, http.StatusForbidden, errors.New("agent profile scan is limited to the local console origin"))
				return
			}
			result, err := a.ScanAgentProfiles(r.Context(), a.configSnapshot().AgentProfileDir)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err)
				return
			}
			writeJSON(w, http.StatusOK, result)
		default:
			methodNotAllowed(w)
		}
		return
	}
	if r.Method == http.MethodGet && strings.Trim(r.URL.Path, "/") == "agents/archived" {
		profiles, err := a.Store.ListArchivedAgentProfiles(r.Context(), parseLimit(r))
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"agent_profiles": profiles})
		return
	}
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	if !localOriginAllowed(r.Header.Get("Origin")) {
		writeError(w, http.StatusForbidden, errors.New("agent profile writes are limited to the local console origin"))
		return
	}
	id, action := profileIDFromAgentPath(r.URL.Path)
	if id == "" {
		writeError(w, http.StatusBadRequest, errors.New("agent profile id is required"))
		return
	}
	if action == "archive" {
		a.archiveAgentProfile(w, r, id)
		return
	}
	if action == "restore" {
		a.restoreAgentProfile(w, r, id)
		return
	}
	a.updateAgentProfile(w, r, id)
}

func (a *App) PreviewAgentProfiles(dir string) AgentScanPreviewResponse {
	scan := agentscan.ScanDir(dir)
	profiles := make([]AgentScanProfile, 0, len(scan.Profiles))
	for _, definition := range scan.Profiles {
		profiles = append(profiles, AgentScanProfile{
			ID:          definition.ID,
			Name:        definition.Name,
			Kind:        definition.Kind,
			Capability:  definition.Capability,
			File:        definition.Path,
			MemoryScope: memoryScopeForAgent(customAgentID(definition.ID)),
		})
	}
	return AgentScanPreviewResponse{
		Directory: scan.Directory,
		Files:     scan.Files,
		Valid:     len(scan.Profiles),
		Skipped:   len(scan.Errors),
		Errors:    scan.Errors,
		Profiles:  profiles,
	}
}

func (a *App) ScanAgentProfiles(ctx context.Context, dir string) (AgentScanResponse, error) {
	scan := agentscan.ScanDir(dir)
	response := AgentScanResponse{
		Directory:     scan.Directory,
		Files:         scan.Files,
		Valid:         len(scan.Profiles),
		Errors:        scan.Errors,
		Skipped:       len(scan.Errors),
		AgentProfiles: []store.AgentProfile{},
	}
	for _, definition := range scan.Profiles {
		profile, created, err := a.Store.UpsertAgentProfile(ctx, definition.ID, definition.Name, definition.Kind, definition.Capability)
		if err != nil {
			response.Errors = append(response.Errors, agentscan.ScanError{File: definition.Path, Error: err.Error()})
			response.Skipped++
			continue
		}
		if created {
			response.Imported++
		} else {
			response.Updated++
		}
		response.AgentProfiles = append(response.AgentProfiles, profile)
	}
	return response, nil
}

func profileIDFromAgentPath(path string) (string, string) {
	raw := strings.Trim(strings.TrimPrefix(path, "/agents/"), "/")
	action := "update"
	if strings.HasSuffix(raw, "/archive") {
		raw = strings.TrimSuffix(raw, "/archive")
		action = "archive"
	} else if strings.HasSuffix(raw, "/restore") {
		raw = strings.TrimSuffix(raw, "/restore")
		action = "restore"
	}
	raw = strings.Trim(strings.TrimPrefix(raw, "custom-"), "/")
	return raw, action
}

func (a *App) archiveAgentProfile(w http.ResponseWriter, r *http.Request, id string) {
	var req struct {
		Reason string `json:"reason"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	profile, err := a.Store.ArchiveAgentProfile(r.Context(), id, req.Reason)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"agent_profile": profile})
}

func (a *App) updateAgentProfile(w http.ResponseWriter, r *http.Request, id string) {
	var req struct {
		Name       string `json:"name"`
		Kind       string `json:"kind"`
		Capability string `json:"capability"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	profile, err := a.Store.UpdateAgentProfile(r.Context(), id, req.Name, req.Kind, req.Capability)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"agent": customAgentDescriptor(profile)})
}

func (a *App) restoreAgentProfile(w http.ResponseWriter, r *http.Request, id string) {
	var req struct {
		Reason string `json:"reason"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	profile, err := a.Store.RestoreAgentProfile(r.Context(), id, req.Reason)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"agent": customAgentDescriptor(profile)})
}
