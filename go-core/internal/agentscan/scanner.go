package agentscan

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

type Definition struct {
	ID         string
	Name       string
	Kind       string
	Capability string
	Path       string
}

type ScanError struct {
	File  string `json:"file"`
	Error string `json:"error"`
}

type Result struct {
	Directory string       `json:"directory"`
	Files     int          `json:"files"`
	Profiles  []Definition `json:"-"`
	Errors    []ScanError  `json:"errors"`
}

func ScanDir(dir string) Result {
	dir = strings.TrimSpace(dir)
	result := Result{Directory: dir, Profiles: []Definition{}, Errors: []ScanError{}}
	if dir == "" {
		result.Errors = append(result.Errors, ScanError{Error: "agent profile directory is required"})
		return result
	}
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return result
		}
		result.Errors = append(result.Errors, ScanError{Error: err.Error()})
		return result
	}
	if !info.IsDir() {
		result.Errors = append(result.Errors, ScanError{Error: "agent profile path is not a directory"})
		return result
	}
	matches, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		result.Errors = append(result.Errors, ScanError{Error: err.Error()})
		return result
	}
	sort.Strings(matches)
	result.Files = len(matches)
	for _, path := range matches {
		definition, err := parseFile(path)
		if err != nil {
			result.Errors = append(result.Errors, ScanError{File: path, Error: err.Error()})
			continue
		}
		result.Profiles = append(result.Profiles, definition)
	}
	return result
}

func parseFile(path string) (Definition, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Definition{}, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return Definition{}, err
	}
	allowed := map[string]bool{"id": true, "name": true, "kind": true, "capability": true}
	for key := range fields {
		if !allowed[key] {
			return Definition{}, fmt.Errorf("unsupported field %q; Agent profile files may only contain id, name, kind, and capability", key)
		}
	}
	var payload struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		Kind       string `json:"kind"`
		Capability string `json:"capability"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return Definition{}, err
	}
	name := strings.TrimSpace(payload.Name)
	if name == "" {
		return Definition{}, fmt.Errorf("name is required")
	}
	id := "file-" + slugify(firstNonEmpty(payload.ID, fileStem(path)))
	if id == "file-" {
		return Definition{}, fmt.Errorf("id or filename must contain at least one letter or digit")
	}
	kind := strings.TrimSpace(payload.Kind)
	if kind == "" {
		kind = "custom"
	}
	capability := strings.TrimSpace(payload.Capability)
	if capability == "" {
		capability = "manual workflow"
	}
	return Definition{ID: id, Name: name, Kind: kind, Capability: capability, Path: path}, nil
}

func fileStem(path string) string {
	base := filepath.Base(path)
	base = strings.TrimSuffix(base, filepath.Ext(base))
	return strings.TrimSuffix(base, ".agent")
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var builder strings.Builder
	lastDash := false
	for _, r := range value {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash && builder.Len() > 0 {
			builder.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(builder.String(), "-")
}
