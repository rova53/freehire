package pipeline

import (
	"context"
	"strings"
	"testing"

	"github.com/strelov1/freehire/internal/ingest/sources"
	"github.com/strelov1/freehire/internal/job/job"
)

func notJava(f job.Fields) bool { return !strings.Contains(f.Title, "Java") }

func TestRunKeepFiltersBeforeSaving(t *testing.T) {
	src := fakeSource{provider: "greenhouse", jobs: []sources.Job{
		{ExternalID: "1", Title: ".NET Developer", Company: "Acme", URL: "https://example.com/1"},
		{ExternalID: "2", Title: "Java Developer", Company: "Acme", URL: "https://example.com/2"},
	}}
	store := &fakeStore{}
	r := Runner{Registry: registry(src), Store: store, Keep: notJava}

	stats, err := r.Run(context.Background(), []sources.CompanyEntry{{Company: "Acme", Provider: "greenhouse", Board: "acme"}})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(store.saved) != 1 || store.saved[0].Fields().Title != ".NET Developer" {
		t.Fatalf("saved = %d jobs, want only the .NET one", len(store.saved))
	}
	total := stats.Total()
	if total.Ingested != 1 || total.Filtered != 1 || total.Skipped != 0 {
		t.Fatalf("stats = Ingested %d Filtered %d Skipped %d, want 1/1/0", total.Ingested, total.Filtered, total.Skipped)
	}
}

// A board whose every posting the profile rejects still read its listing in full: it must
// prove coverage, so the stale sweep retires the rows it stored before the filter existed.
func TestRunKeepAllRejectedStillQualifiesBoard(t *testing.T) {
	src := fakeSource{provider: "greenhouse", jobs: []sources.Job{
		{ExternalID: "1", Title: "Java Developer", Company: "Acme", URL: "https://example.com/1"},
		{ExternalID: "2", Title: "Java Architect", Company: "Acme", URL: "https://example.com/2"},
	}}
	store := &fakeStore{}
	r := Runner{Registry: registry(src), Store: store, Keep: notJava}

	stats, err := r.Run(context.Background(), []sources.CompanyEntry{{Company: "Acme", Provider: "greenhouse", Board: "acme"}})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	total := stats.Total()
	if len(store.saved) != 0 || total.Filtered != 2 || total.Failed != 0 {
		t.Fatalf("saved %d, stats Filtered %d Failed %d, want 0/2/0", len(store.saved), total.Filtered, total.Failed)
	}
	if len(total.QualifyingBoards) != 1 {
		t.Fatalf("QualifyingBoards = %v, want the crawled board", total.QualifyingBoards)
	}
}

// A re-listed posting the adapter did not re-read is only touched, never saved, so Keep never sees
// it. Without KeepListed a row stored under an earlier, wider profile would be refreshed — and
// reopened — on every crawl and never retired. KeepListed rejects it before the touch.
func TestRunKeepListedSkipsTouchOfRejectedSeenPosting(t *testing.T) {
	src := &fakeHydratingSource{provider: "justjoin", jobs: []sources.Job{
		{ExternalID: "dotnet", Title: ".NET Developer", Company: "C", URL: "https://example.com/1"},
		{ExternalID: "java", Title: "Java Developer", Company: "C", URL: "https://example.com/2"},
	}}
	store := &fakeStore{seenIDs: map[string]bool{":dotnet": true, ":java": true}}
	r := Runner{Registry: registry(src), Store: store, Keep: notJava, KeepListed: notJava}

	stats, err := r.Run(context.Background(), []sources.CompanyEntry{{Company: "C", Provider: "justjoin", Board: ""}})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(store.touched) != 1 || store.touched[0] != [2]string{"justjoin", ":dotnet"} {
		t.Fatalf("touched = %v, want only (justjoin, :dotnet)", store.touched)
	}
	if got := stats.Total().Filtered; got != 1 {
		t.Fatalf("Filtered = %d, want 1", got)
	}
}

func TestRunWithoutKeepSavesEverything(t *testing.T) {
	src := fakeSource{provider: "greenhouse", jobs: []sources.Job{
		{ExternalID: "1", Title: "Java Developer", Company: "Acme", URL: "https://example.com/1"},
	}}
	store := &fakeStore{}
	stats, err := Runner{Registry: registry(src), Store: store}.Run(context.Background(),
		[]sources.CompanyEntry{{Company: "Acme", Provider: "greenhouse", Board: "acme"}})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(store.saved) != 1 || stats.Total().Filtered != 0 {
		t.Fatalf("saved %d, Filtered %d, want 1/0", len(store.saved), stats.Total().Filtered)
	}
}
