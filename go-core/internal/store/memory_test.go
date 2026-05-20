package store

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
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

	filtered, err := st.SearchMemories(ctx, MemoryFilter{Query: "make targets", Scope: "global", Kind: "Preference", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(filtered) != 1 || filtered[0].ID != memory.ID {
		t.Fatalf("expected normalized kind filter hit: %#v", filtered)
	}

	stats, err := st.MemoryStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !stats.Ready || stats.Backend != "sqlite" || stats.Search != "keyword" || stats.Total != 1 || stats.ByKind["preference"] != 1 {
		t.Fatalf("unexpected memory stats: %#v", stats)
	}
}

func TestMemoryDerivedTitleKeepsUTF8(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	content := strings.Repeat("中文记忆", 40)
	memory, err := st.CreateMemory(ctx, "", "", "", content, nil, "test")
	if err != nil {
		t.Fatal(err)
	}
	if !utf8.ValidString(memory.Title) {
		t.Fatalf("derived title is invalid utf8: %q", memory.Title)
	}
	if utf8.RuneCountInString(memory.Title) > 80 {
		t.Fatalf("derived title exceeded rune limit: %d", utf8.RuneCountInString(memory.Title))
	}
}
