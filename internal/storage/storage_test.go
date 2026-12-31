package storage

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"expensetracker/internal/domain"
)

func useTempWorkingDirectory(t *testing.T) {
	t.Helper()

	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(workingDirectory); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})
}

func TestLoadStateReturnsNewStateForEmptyFile(t *testing.T) {
	useTempWorkingDirectory(t)
	if err := os.WriteFile("file.json", nil, 0644); err != nil {
		t.Fatal(err)
	}

	state, err := LoadState()
	if err != nil {
		t.Fatalf("LoadState() error = %v", err)
	}
	if state.SchemaVersion != domain.NewState().SchemaVersion {
		t.Fatalf("SchemaVersion = %d, want %d", state.SchemaVersion, domain.NewState().SchemaVersion)
	}
	if state.Categories == nil || state.Expenses == nil || state.Allocations == nil || state.Budgets == nil {
		t.Fatal("LoadState() did not return initialized state slices")
	}
}

func TestLoadStatePreservesMalformedJSONError(t *testing.T) {
	useTempWorkingDirectory(t)
	if err := os.WriteFile("file.json", []byte("{not valid JSON}"), 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadState(); err == nil {
		t.Fatal("LoadState() error = nil, want malformed JSON error")
	}
}

func TestFileWritesStateAndRemovesTemporaryFile(t *testing.T) {
	useTempWorkingDirectory(t)
	want := domain.NewState()
	want.SchemaVersion = 2

	if err := File(want); err != nil {
		t.Fatalf("File() error = %v", err)
	}

	data, err := os.ReadFile("file.json")
	if err != nil {
		t.Fatal(err)
	}
	var got domain.State
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("written file contains invalid JSON: %v", err)
	}
	if got.SchemaVersion != want.SchemaVersion {
		t.Fatalf("written SchemaVersion = %d, want %d", got.SchemaVersion, want.SchemaVersion)
	}

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".file.json-") {
			t.Errorf("temporary file was not cleaned up: %s", entry.Name())
		}
	}
}

func TestFileCleansTemporaryFileWhenRenameFails(t *testing.T) {
	useTempWorkingDirectory(t)
	if err := os.Mkdir("file.json", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("file.json/keep", []byte("existing"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := File(domain.NewState()); err == nil {
		t.Fatal("File() error = nil, want rename error")
	}
	if _, err := os.Stat("file.json/keep"); err != nil {
		t.Fatalf("existing destination was not preserved: %v", err)
	}

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".file.json-") {
			t.Errorf("temporary file was not cleaned up after failure: %s", entry.Name())
		}
	}
}
