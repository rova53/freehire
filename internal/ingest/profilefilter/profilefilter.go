// Package profilefilter narrows what an ingest run stores to the postings that match one
// job-seeker profile, for a personal deployment that should not hold the whole market.
//
// It is configured entirely from the environment and is OFF unless at least one INGEST_KEEP_*
// variable is set, so a stock deployment ingests exactly as before:
//
//	INGEST_KEEP_KEYWORDS       comma-separated terms looked for in the title, case-insensitive,
//	                           as whole tokens (".net", "c#", "asp.net", "blazor")
//	INGEST_KEEP_SKILLS         comma-separated derived skill slugs ("dotnet", "csharp")
//	INGEST_KEEP_COUNTRIES      comma-separated ISO country codes the job may be based in ("fr")
//	INGEST_KEEP_REMOTE_REGIONS comma-separated region slugs a REMOTE job may be open to
//	                           ("eu", "global"); a remote job naming no country and no region is
//	                           kept too, since it states no restriction
//	INGEST_KEEP_EXCLUDE_KEYWORDS  comma-separated terms that REJECT a posting when found in its
//	                           title, matched like INGEST_KEEP_KEYWORDS ("stage", "alternance")
//	INGEST_KEEP_EXCLUDE_SENIORITY comma-separated derived seniority slugs that reject a posting
//	                           ("intern", "junior"); a posting with no derived seniority is kept
//	INGEST_KEEP_MAX_AGE        rejects a posting published longer ago than this: days ("7d") or a
//	                           Go duration ("168h"); a posting with no publication date is kept
//
// A posting is kept when it matches the role (a title keyword OR a skill — either list may be
// empty, but not both, for the role check to apply) AND the place (one of the countries, or remote
// and open to one of the remote regions or one of the countries) AND no exclusion. A dimension with
// no setting is not checked. INGEST_KEEP_MAX_AGE alone, with no role or place, keeps every recent
// posting.
//
// The filter runs on the normalized posting, after the deterministic facets (countries, regions,
// work mode, skills) are derived, so it judges the same facts search filters on.
package profilefilter

import (
	"log"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/strelov1/freehire/internal/job/job"
)

// Filter is one profile. The zero value keeps everything; build it with FromEnv.
type Filter struct {
	title            *regexp.Regexp
	skills           []string
	countries        []string
	remoteRegions    []string
	excludeTitle     *regexp.Regexp
	excludeSeniority []string
	maxAge           time.Duration
	now              func() time.Time
}

// FromEnv reads the INGEST_KEEP_* settings through getenv. It returns nil when none is set: the
// caller treats a nil *Filter as "keep everything" without a branch of its own.
func FromEnv(getenv func(string) string) *Filter {
	f := &Filter{
		title:            titlePattern(list(getenv("INGEST_KEEP_KEYWORDS"))),
		skills:           list(getenv("INGEST_KEEP_SKILLS")),
		countries:        list(getenv("INGEST_KEEP_COUNTRIES")),
		remoteRegions:    list(getenv("INGEST_KEEP_REMOTE_REGIONS")),
		excludeTitle:     titlePattern(list(getenv("INGEST_KEEP_EXCLUDE_KEYWORDS"))),
		excludeSeniority: list(getenv("INGEST_KEEP_EXCLUDE_SENIORITY")),
		maxAge:           age(getenv("INGEST_KEEP_MAX_AGE")),
		now:              time.Now,
	}
	if f.title == nil && len(f.skills) == 0 && len(f.countries) == 0 && len(f.remoteRegions) == 0 &&
		f.excludeTitle == nil && len(f.excludeSeniority) == 0 && f.maxAge == 0 {
		return nil
	}
	return f
}

// Keep reports whether the posting matches the profile. A nil Filter keeps everything.
func (f *Filter) Keep(j job.Fields) bool {
	if f == nil {
		return true
	}
	return !f.excluded(j) && f.roleMatches(j) && f.placeMatches(j)
}

// KeepListed is Keep for a posting known only from its listing — an already-stored posting a
// hydrating adapter re-listed without re-reading its detail (sources.Job.SeenRefresh). Its title
// and location are there but not its body, so the skills derived from the body are missing. It
// rejects only what it can judge without them: an exclusion, a place outside the profile, or —
// when the role is matched on the title alone — a title that does not match. A posting that could
// still match on a skill is kept, the way it was before the filter existed. A nil Filter keeps
// everything.
func (f *Filter) KeepListed(j job.Fields) bool {
	if f == nil {
		return true
	}
	if f.excluded(j) || !f.placeMatches(j) {
		return false
	}
	return len(f.skills) > 0 || f.roleMatches(j)
}

func (f *Filter) excluded(j job.Fields) bool {
	if f.excludeTitle != nil && f.excludeTitle.MatchString(j.Title) {
		return true
	}
	if f.maxAge > 0 && j.PostedAt != nil && j.PostedAt.Before(f.now().Add(-f.maxAge)) {
		return true
	}
	return j.Seniority != "" && slices.Contains(f.excludeSeniority, strings.ToLower(j.Seniority))
}

// String describes the active profile for the run log.
func (f *Filter) String() string {
	if f == nil {
		return "off"
	}
	pattern := func(re *regexp.Regexp) string {
		if re == nil {
			return ""
		}
		return re.String()
	}
	return "title=" + pattern(f.title) +
		" skills=" + strings.Join(f.skills, ",") +
		" countries=" + strings.Join(f.countries, ",") +
		" remote_regions=" + strings.Join(f.remoteRegions, ",") +
		" exclude_title=" + pattern(f.excludeTitle) +
		" exclude_seniority=" + strings.Join(f.excludeSeniority, ",") +
		" max_age=" + f.maxAge.String()
}

func (f *Filter) roleMatches(j job.Fields) bool {
	if f.title == nil && len(f.skills) == 0 {
		return true
	}
	if f.title != nil && f.title.MatchString(j.Title) {
		return true
	}
	for _, s := range j.Skills {
		if slices.Contains(f.skills, strings.ToLower(s)) {
			return true
		}
	}
	return false
}

func (f *Filter) placeMatches(j job.Fields) bool {
	if len(f.countries) == 0 && len(f.remoteRegions) == 0 {
		return true
	}
	if intersects(f.countries, j.Countries) {
		return true
	}
	if !j.Remote && j.WorkMode != "remote" {
		return false
	}
	// Remote: open to a kept region, or stating no restriction at all.
	return intersects(f.remoteRegions, j.Regions) || (len(j.Countries) == 0 && len(j.Regions) == 0)
}

// titlePattern builds one case-insensitive alternation matching any term as a whole token: not
// preceded or followed by a letter or digit, so "c#" does not match inside "abc#" and ".net" does
// not match ".network". Terms are quoted, so "c#", "c++" and ".net" mean themselves.
func titlePattern(terms []string) *regexp.Regexp {
	if len(terms) == 0 {
		return nil
	}
	quoted := make([]string, len(terms))
	for i, t := range terms {
		quoted[i] = regexp.QuoteMeta(t)
	}
	return regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}])(?:` + strings.Join(quoted, "|") + `)(?:$|[^\p{L}\p{N}])`)
}

// age parses INGEST_KEEP_MAX_AGE: whole days ("7d") or a Go duration ("168h"). Empty, zero or
// unparsable is no age limit; an unparsable value is logged so a typo does not pass unnoticed.
func age(raw string) time.Duration {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	if days, ok := strings.CutSuffix(raw, "d"); ok {
		if n, err := strconv.Atoi(days); err == nil && n > 0 {
			return time.Duration(n) * 24 * time.Hour
		}
	} else if d, err := time.ParseDuration(raw); err == nil && d > 0 {
		return d
	}
	log.Printf("profilefilter: ignoring INGEST_KEEP_MAX_AGE=%q: want days (7d) or a duration (168h)", raw)
	return 0
}

// list splits a comma-separated setting into trimmed, lower-cased, non-empty items.
func list(raw string) []string {
	var out []string
	for _, item := range strings.Split(raw, ",") {
		if item = strings.ToLower(strings.TrimSpace(item)); item != "" {
			out = append(out, item)
		}
	}
	return out
}

func intersects(want, have []string) bool {
	for _, h := range have {
		if slices.Contains(want, strings.ToLower(h)) {
			return true
		}
	}
	return false
}
