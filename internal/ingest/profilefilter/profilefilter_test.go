package profilefilter

import (
	"testing"
	"time"

	"github.com/strelov1/freehire/internal/job/job"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func dotnetFrance() *Filter {
	return FromEnv(env(map[string]string{
		"INGEST_KEEP_KEYWORDS":       ".net, c#, asp.net, blazor, dotnet",
		"INGEST_KEEP_SKILLS":         "dotnet,csharp",
		"INGEST_KEEP_COUNTRIES":      "fr",
		"INGEST_KEEP_REMOTE_REGIONS": "eu,global",
	}))
}

func TestFromEnvOffWhenUnset(t *testing.T) {
	f := FromEnv(env(nil))
	if f != nil {
		t.Fatalf("FromEnv with nothing set = %v, want nil", f)
	}
	if !f.Keep(job.Fields{Title: "Nurse", Countries: []string{"us"}}) {
		t.Error("a nil Filter must keep everything")
	}
	if f.String() != "off" {
		t.Errorf("String() = %q, want off", f.String())
	}
}

func TestKeep(t *testing.T) {
	f := dotnetFrance()
	cases := []struct {
		name string
		j    job.Fields
		want bool
	}{
		{"dotnet title in France", job.Fields{Title: "Développeur .NET Senior", Countries: []string{"fr"}}, true},
		{"c# title in France", job.Fields{Title: "Tech Lead C#/.NET", Countries: []string{"fr"}}, true},
		{"asp.net title", job.Fields{Title: "ASP.NET Core Engineer", Countries: []string{"fr"}}, true},
		{"skill only", job.Fields{Title: "Développeur Back-end", Skills: []string{"csharp", "sql"}, Countries: []string{"fr"}}, true},
		{"skill case-insensitive", job.Fields{Title: "Backend", Skills: []string{"DotNet"}, Countries: []string{"FR"}}, true},
		{"wrong role", job.Fields{Title: "Développeur Java", Skills: []string{"java"}, Countries: []string{"fr"}}, false},
		{".network is not .net", job.Fields{Title: "Engineer, .networking team", Countries: []string{"fr"}}, false},
		{"dotnet in US onsite", job.Fields{Title: ".NET Developer", Countries: []string{"us"}, WorkMode: "onsite"}, false},
		{"dotnet remote US only", job.Fields{Title: ".NET Developer", Countries: []string{"us"}, Regions: []string{"north_america"}, Remote: true}, false},
		{"dotnet remote EU", job.Fields{Title: ".NET Developer", Countries: []string{"de"}, Regions: []string{"eu"}, WorkMode: "remote"}, true},
		{"dotnet remote global", job.Fields{Title: "C# Engineer", Regions: []string{"global"}, Remote: true}, true},
		{"dotnet remote unrestricted", job.Fields{Title: "Blazor Developer", Remote: true}, true},
		{"dotnet no place, not remote", job.Fields{Title: ".NET Developer"}, false},
		{"dotnet hybrid France", job.Fields{Title: ".NET Developer", Countries: []string{"fr"}, WorkMode: "hybrid"}, true},
	}
	for _, c := range cases {
		if got := f.Keep(c.j); got != c.want {
			t.Errorf("%s: Keep = %t, want %t", c.name, got, c.want)
		}
	}
}

func TestExclusions(t *testing.T) {
	f := FromEnv(env(map[string]string{
		"INGEST_KEEP_KEYWORDS":          ".net,c#",
		"INGEST_KEEP_COUNTRIES":         "fr",
		"INGEST_KEEP_EXCLUDE_KEYWORDS":  "stage, alternance, junior",
		"INGEST_KEEP_EXCLUDE_SENIORITY": "intern,junior",
	}))
	cases := []struct {
		name string
		j    job.Fields
		want bool
	}{
		{"senior kept", job.Fields{Title: "Tech Lead .NET", Seniority: "lead", Countries: []string{"fr"}}, true},
		{"no seniority kept", job.Fields{Title: "Développeur .NET", Countries: []string{"fr"}}, true},
		{"stage in title", job.Fields{Title: "Stage : Développeur C#/.NET", Countries: []string{"fr"}}, false},
		{"alternance in title", job.Fields{Title: "Alternance - Développeur .NET", Countries: []string{"fr"}}, false},
		{"junior in title", job.Fields{Title: "Développeur .NET Junior", Countries: []string{"fr"}}, false},
		{"intern seniority", job.Fields{Title: "Développeur .NET", Seniority: "intern", Countries: []string{"fr"}}, false},
		{"seniority case-insensitive", job.Fields{Title: "C# Developer", Seniority: "Junior", Countries: []string{"fr"}}, false},
		{"backstage is not stage", job.Fields{Title: ".NET Developer, Backstage platform", Countries: []string{"fr"}}, true},
	}
	for _, c := range cases {
		if got := f.Keep(c.j); got != c.want {
			t.Errorf("%s: Keep = %t, want %t", c.name, got, c.want)
		}
	}
	if only := FromEnv(env(map[string]string{"INGEST_KEEP_EXCLUDE_SENIORITY": "intern"})); only == nil {
		t.Error("an exclusion alone must turn the filter on")
	}
}

func TestKeepListed(t *testing.T) {
	titleOnly := FromEnv(env(map[string]string{
		"INGEST_KEEP_KEYWORDS":         ".net,c#",
		"INGEST_KEEP_COUNTRIES":        "fr",
		"INGEST_KEEP_EXCLUDE_KEYWORDS": "stage",
	}))
	if !titleOnly.KeepListed(job.Fields{Title: "Développeur .NET", Countries: []string{"fr"}}) {
		t.Error("title-only: a matching listed posting must be kept")
	}
	if titleOnly.KeepListed(job.Fields{Title: "Développeur Java", Countries: []string{"fr"}}) {
		t.Error("title-only: a non-matching title must be rejected without its body")
	}
	if titleOnly.KeepListed(job.Fields{Title: "Stage .NET", Countries: []string{"fr"}}) {
		t.Error("an excluded title must be rejected")
	}
	if titleOnly.KeepListed(job.Fields{Title: "Développeur .NET", Countries: []string{"us"}}) {
		t.Error("a place outside the profile must be rejected")
	}
	withSkills := FromEnv(env(map[string]string{
		"INGEST_KEEP_KEYWORDS":  ".net",
		"INGEST_KEEP_SKILLS":    "csharp",
		"INGEST_KEEP_COUNTRIES": "fr",
	}))
	if !withSkills.KeepListed(job.Fields{Title: "Développeur back-end", Countries: []string{"fr"}}) {
		t.Error("with skills configured, a listed posting that may match on a skill must be kept")
	}
	var off *Filter
	if !off.KeepListed(job.Fields{Title: "Nurse"}) {
		t.Error("a nil Filter must keep everything")
	}
}

func TestDimensionsAreIndependent(t *testing.T) {
	roleOnly := FromEnv(env(map[string]string{"INGEST_KEEP_KEYWORDS": "c#"}))
	if !roleOnly.Keep(job.Fields{Title: "C# Developer", Countries: []string{"us"}}) {
		t.Error("role-only filter must not check place")
	}
	placeOnly := FromEnv(env(map[string]string{"INGEST_KEEP_COUNTRIES": "fr"}))
	if !placeOnly.Keep(job.Fields{Title: "Nurse", Countries: []string{"fr"}}) {
		t.Error("place-only filter must not check role")
	}
	if placeOnly.Keep(job.Fields{Title: "Nurse", Countries: []string{"us"}}) {
		t.Error("place-only filter must still check place")
	}
}

func TestMaxAge(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	at := func(d time.Duration) *time.Time { p := now.Add(-d); return &p }
	f := FromEnv(env(map[string]string{"INGEST_KEEP_MAX_AGE": "7d"}))
	if f == nil {
		t.Fatal("INGEST_KEEP_MAX_AGE alone must turn the filter on")
	}
	f.now = func() time.Time { return now }
	cases := []struct {
		name string
		j    job.Fields
		want bool
	}{
		{"any role, posted today", job.Fields{Title: "Nurse", Countries: []string{"us"}, PostedAt: at(time.Hour)}, true},
		{"posted six days ago", job.Fields{Title: "Nurse", PostedAt: at(6 * 24 * time.Hour)}, true},
		{"posted eight days ago", job.Fields{Title: "Nurse", PostedAt: at(8 * 24 * time.Hour)}, false},
		{"no publication date", job.Fields{Title: "Nurse"}, true},
	}
	for _, c := range cases {
		if got := f.Keep(c.j); got != c.want {
			t.Errorf("%s: Keep = %v, want %v", c.name, got, c.want)
		}
		if got := f.KeepListed(c.j); got != c.want {
			t.Errorf("%s: KeepListed = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestMaxAgeParsing(t *testing.T) {
	for raw, want := range map[string]time.Duration{
		"7d": 7 * 24 * time.Hour, "168h": 168 * time.Hour, " 2d ": 48 * time.Hour,
		"": 0, "0d": 0, "-3d": 0, "week": 0, "7": 0,
	} {
		if got := age(raw); got != want {
			t.Errorf("age(%q) = %v, want %v", raw, got, want)
		}
	}
}
