package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMemoryCreateSearchAndStats(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	memory, err := st.CreateMemory(ctx, "global", "preference", "Shell style", "Prefer explicit Make targets for local checks.", []string{"ops", "ops"}, "test")
	if err != nil {
		t.Fatal(err)
	}
	if memory.Kind != "preference" || len(memory.Tags) != 1 || memory.Tags[0] != "ops" {
		t.Fatalf("unexpected memory normalization: %#v", memory)
	}

	results, err := st.SearchMemories(ctx, MemoryFilter{Query: "make targets", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].ID != memory.ID {
		t.Fatalf("expected memory search hit: %#v", results)
	}

	stats, err := st.MemoryStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !stats.Ready || stats.Backend != "sqlite" || stats.Search != "keyword" || stats.Total != 1 || stats.ByKind["preference"] != 1 {
		t.Fatalf("unexpected memory stats: %#v", stats)
	}
}
