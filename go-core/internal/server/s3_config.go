package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"researchops-gateway-go/internal/backup"
	"researchops-gateway-go/internal/config"
)

type S3ConfigRequest struct {
	Endpoint        *string `json:"endpoint"`
	Bucket          *string `json:"bucket"`
	Region          *string `json:"region"`
	Prefix          *string `json:"prefix"`
	AccessKeyID     *string `json:"access_key_id"`
	SecretAccessKey *string `json:"secret_access_key"`
}

type S3ConfigView struct {
	Endpoint string `json:"endpoint"`
	Bucket   string `json:"bucket"`
	Region   string `json:"region"`
	Prefix   string `json:"prefix"`
}

type S3ConfigResponse struct {
	Config                  S3ConfigView          `json:"config"`
	S3                      backup.S3ConfigStatus `json:"s3"`
	EnvFileConfigured       bool                  `json:"env_file_configured"`
	EnvFileUpdated          bool                  `json:"env_file_updated"`
	PythonExecutorSynced    bool                  `json:"python_executor_synced"`
	PythonExecutorSyncError string                `json:"python_executor_sync_error,omitempty"`
}

func (a *App) s3ConfigRoot(w http.ResponseWriter, r *http.Request) {
	if !localOriginAllowed(r.Header.Get("Origin")) {
		writeError(w, http.StatusForbidden, errors.New("config writes are limited to the local console origin"))
		return
	}
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, a.s3ConfigResponse(a.configSnapshot(), false, false, ""))
	case http.MethodPost:
		var req S3ConfigRequest
		if err := readJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		cfg := a.updateConfig(func(cfg *config.Config) {
			applyString(req.Endpoint, &cfg.S3Endpoint)
			applyString(req.Bucket, &cfg.S3Bucket)
			applyString(req.Region, &cfg.S3Region)
			applyString(req.Prefix, &cfg.S3Prefix)
			applyString(req.AccessKeyID, &cfg.S3AccessKeyID)
			applyString(req.SecretAccessKey, &cfg.S3SecretAccessKey)
		})

		envUpdated := false
		if strings.TrimSpace(cfg.EnvFilePath) != "" {
			if err := config.WriteEnvValues(cfg.EnvFilePath, s3EnvValues(cfg)); err != nil {
				writeError(w, http.StatusInternalServerError, err)
				return
			}
			envUpdated = true
		}

		synced := false
		syncErr := ""
		if err := syncPythonS3Config(r.Context(), cfg); err != nil {
			syncErr = err.Error()
		} else {
			synced = true
		}
		writeJSON(w, http.StatusOK, a.s3ConfigResponse(cfg, envUpdated, synced, syncErr))
	default:
		methodNotAllowed(w)
	}
}

func localOriginAllowed(origin string) bool {
	origin = strings.TrimSpace(origin)
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}
	host := parsed.Hostname()
	return host == "127.0.0.1" || host == "localhost" || host == "::1"
}

func (a *App) s3ConfigResponse(cfg config.Config, envUpdated bool, pythonSynced bool, syncErr string) S3ConfigResponse {
	return S3ConfigResponse{
		Config: S3ConfigView{
			Endpoint: cfg.S3Endpoint,
			Bucket:   cfg.S3Bucket,
			Region:   cfg.S3Region,
			Prefix:   cfg.S3Prefix,
		},
		S3: backup.CheckS3Config(
			cfg.S3Endpoint,
			cfg.S3Bucket,
			cfg.S3Region,
			cfg.S3Prefix,
			cfg.S3AccessKeyID,
			cfg.S3SecretAccessKey,
		),
		EnvFileConfigured:       strings.TrimSpace(cfg.EnvFilePath) != "",
		EnvFileUpdated:          envUpdated,
		PythonExecutorSynced:    pythonSynced,
		PythonExecutorSyncError: syncErr,
	}
}

func applyString(value *string, target *string) {
	if value == nil {
		return
	}
	*target = strings.TrimSpace(*value)
}

func s3EnvValues(cfg config.Config) map[string]string {
	return map[string]string{
		"RESEARCHOPS_S3_ACCESS_KEY_ID":     cfg.S3AccessKeyID,
		"RESEARCHOPS_S3_BUCKET":            cfg.S3Bucket,
		"RESEARCHOPS_S3_ENDPOINT":          cfg.S3Endpoint,
		"RESEARCHOPS_S3_PREFIX":            cfg.S3Prefix,
		"RESEARCHOPS_S3_REGION":            cfg.S3Region,
		"RESEARCHOPS_S3_SECRET_ACCESS_KEY": cfg.S3SecretAccessKey,
	}
}

func syncPythonS3Config(ctx context.Context, cfg config.Config) error {
	if strings.TrimSpace(cfg.PythonExecutorURL) == "" {
		return errors.New("python executor URL is not configured")
	}
	body, err := json.Marshal(map[string]string{
		"endpoint":          cfg.S3Endpoint,
		"bucket":            cfg.S3Bucket,
		"region":            cfg.S3Region,
		"prefix":            cfg.S3Prefix,
		"access_key_id":     cfg.S3AccessKeyID,
		"secret_access_key": cfg.S3SecretAccessKey,
	})
	if err != nil {
		return err
	}
	reqCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, strings.TrimRight(cfg.PythonExecutorURL, "/")+"/config/s3", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("python executor config sync failed: HTTP %d %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	return nil
}
