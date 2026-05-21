package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestStoreTaskQueueAudit(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	health := st.Health(ctx)
	if !health.OK {
		t.Fatalf("expected healthy store: %#v", health)
	}

	task, err := st.CreateTask(ctx, "pay card", "", "", "test")
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != "waiting_confirm" {
		t.Fatalf("unexpected status: %s", task.Status)
	}

	updated, err := st.UpdateTaskStatus(ctx, task.ID, "overdue", "test", "deadline passed")
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != "overdue" {
		t.Fatalf("unexpected updated status: %s", updated.Status)
	}
	taskCounts, err := st.CountTasksByStatus(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if taskCounts.Total != 1 || taskCounts.ByStatus["overdue"] != 1 {
		t.Fatalf("unexpected task counts: %#v", taskCounts)
	}
	deleted, err := st.DeleteTask(ctx, task.ID, "test", "operator removed duplicate task")
	if err != nil {
		t.Fatal(err)
	}
	if deleted.ID != task.ID {
		t.Fatalf("unexpected deleted task: %#v", deleted)
	}
	taskCounts, err = st.CountTasksByStatus(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if taskCounts.Total != 0 {
		t.Fatalf("deleted task should not be counted: %#v", taskCounts)
	}

	job, err := st.EnqueueJob(ctx, nil, "script", "python", `{"name":"check"}`)
	if err != nil {
		t.Fatal(err)
	}
	if job.Status != "pending" || job.Executor != "python" {
		t.Fatalf("unexpected job: %#v", job)
	}
	jobCounts, err := st.CountJobsByStatus(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if jobCounts.Total != 1 || jobCounts.ByStatus["pending"] != 1 {
		t.Fatalf("unexpected job counts: %#v", jobCounts)
	}

	logs, err := st.ListAudit(ctx, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) < 3 {
		t.Fatalf("expected audit logs, got %d", len(logs))
	}
}

func TestStoreAgentProfiles(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	profile, err := st.CreateAgentProfile(ctx, "Server Ops Agent", "ops", "ssh maintenance")
	if err != nil {
		t.Fatal(err)
	}
	if profile.Name != "Server Ops Agent" || profile.Kind != "ops" || profile.Capability != "ssh maintenance" {
		t.Fatalf("unexpected profile: %#v", profile)
	}
	if profile.Status != "Profiled" || profile.Tone != "info" || !profile.Enabled {
		t.Fatalf("unexpected profile defaults: %#v", profile)
	}

	profiles, err := st.ListAgentProfiles(ctx, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 1 || profiles[0].ID != profile.ID {
		t.Fatalf("unexpected profiles: %#v", profiles)
	}

	updated, err := st.UpdateAgentProfile(ctx, profile.ID, "Renamed Ops", "ops", "ssh maintenance")
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Renamed Ops" || updated.Kind != "ops" || updated.Capability != "ssh maintenance" {
		t.Fatalf("unexpected updated profile: %#v", updated)
	}

	archived, err := st.ArchiveAgentProfile(ctx, profile.ID, "test archive")
	if err != nil {
		t.Fatal(err)
	}
	if archived.Enabled || archived.Status != "Archived" {
		t.Fatalf("unexpected archived profile: %#v", archived)
	}
	profiles, err = st.ListAgentProfiles(ctx, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 0 {
		t.Fatalf("archived profiles should be hidden from active list: %#v", profiles)
	}
	archivedProfiles, err := st.ListArchivedAgentProfiles(ctx, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(archivedProfiles) != 1 || archivedProfiles[0].ID != profile.ID {
		t.Fatalf("unexpected archived profiles: %#v", archivedProfiles)
	}
	restored, err := st.RestoreAgentProfile(ctx, profile.ID, "test restore")
	if err != nil {
		t.Fatal(err)
	}
	if !restored.Enabled || restored.Status != "Profiled" {
		t.Fatalf("unexpected restored profile: %#v", restored)
	}
	profiles, err = st.ListAgentProfiles(ctx, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 1 || profiles[0].ID != profile.ID {
		t.Fatalf("restored profile should be active: %#v", profiles)
	}
}

func TestStoreUpsertAgentProfile(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	profile, created, err := st.UpsertAgentProfile(ctx, "file-lab-server-ops", "Lab Server Ops", "ops", "ssh maintenance")
	if err != nil {
		t.Fatal(err)
	}
	if !created || profile.ID != "file-lab-server-ops" || profile.Name != "Lab Server Ops" {
		t.Fatalf("unexpected created profile: %#v created=%v", profile, created)
	}

	profile, created, err = st.UpsertAgentProfile(ctx, "file-lab-server-ops", "Renamed Ops", "ops", "ssh maintenance updated")
	if err != nil {
		t.Fatal(err)
	}
	if created || profile.Name != "Renamed Ops" || profile.Capability != "ssh maintenance updated" {
		t.Fatalf("unexpected updated profile: %#v created=%v", profile, created)
	}

	if _, err := st.ArchiveAgentProfile(ctx, "file-lab-server-ops", "test archive"); err != nil {
		t.Fatal(err)
	}
	profile, created, err = st.UpsertAgentProfile(ctx, "file-lab-server-ops", "Renamed Ops", "ops", "ssh maintenance updated")
	if err != nil {
		t.Fatal(err)
	}
	if created || !profile.Enabled || profile.Status != "Profiled" {
		t.Fatalf("rescan should restore archived profile: %#v created=%v", profile, created)
	}
}
