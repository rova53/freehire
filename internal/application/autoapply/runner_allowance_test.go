package autoapply

import (
	"context"
	"errors"
	"slices"
	"testing"
)

// releaseRecorder captures every RunOptions.ReleaseAllowance call as "user:job".
type releaseRecorder struct{ calls [][2]int64 }

func (r *releaseRecorder) release(_ context.Context, userID, jobID int64) {
	r.calls = append(r.calls, [2]int64{userID, jobID})
}

func optsReleasing(r *releaseRecorder) RunOptions {
	o := opts()
	o.ReleaseAllowance = r.release
	return o
}

// The candidate pays for submissions, not attempts: every ending where nothing reached the
// employer gives the day's unit back, and every ending where something did (or may have)
// keeps it.
func TestRunReleasesTheAllowanceOnlyWhenNothingWasSent(t *testing.T) {
	claimed := Claimed{QueueID: 1, UserID: 10, JobID: 100}
	released := [][2]int64{{10, 100}}

	cases := []struct {
		name    string
		store   *fakeStore
		sidecar *fakeSidecar
		want    [][2]int64
	}{
		{
			name:    "applied keeps the charge",
			store:   &fakeStore{},
			sidecar: &fakeSidecar{result: SidecarResult{Status: StatusApplied}},
			want:    nil,
		},
		{
			name:    "parked gives it back",
			store:   &fakeStore{},
			sidecar: &fakeSidecar{result: SidecarResult{Status: StatusParked, Reason: "submission_not_implemented"}},
			want:    released,
		},
		{
			// An unrecorded park leaves the row claimable; a later run may still submit it.
			name:    "a park that failed to record keeps it",
			store:   &fakeStore{parkErr: errors.New("db unavailable")},
			sidecar: &fakeSidecar{result: SidecarResult{Status: StatusParked}},
			want:    nil,
		},
		{
			name:    "unconfirmed keeps it: the employer may hold the application",
			store:   &fakeStore{},
			sidecar: &fakeSidecar{result: SidecarResult{Status: StatusUnconfirmed}},
			want:    nil,
		},
		{
			name:    "a lost post-submit record keeps it: the application was sent",
			store:   &fakeStore{submitErr: errors.New("db unavailable")},
			sidecar: &fakeSidecar{result: SidecarResult{Status: StatusApplied}},
			want:    nil,
		},
		{
			name:    "a transient failure that will be retried keeps it",
			store:   &fakeStore{},
			sidecar: &fakeSidecar{err: errors.New("sidecar unreachable")},
			want:    nil,
		},
		{
			name:    "a terminal failure gives it back",
			store:   &fakeStore{failAttempts: map[int64]int{1: 2}}, // third of three attempts
			sidecar: &fakeSidecar{err: errors.New("sidecar unreachable")},
			want:    released,
		},
		{
			name:    "a captcha refusal with budget left keeps it",
			store:   &fakeStore{},
			sidecar: &fakeSidecar{result: SidecarResult{Status: StatusCaptchaRefused, RetryBudget: 3}},
			want:    nil,
		},
		{
			name:    "the last captcha refusal gives it back",
			store:   &fakeStore{failAttempts: map[int64]int{1: 2}},
			sidecar: &fakeSidecar{result: SidecarResult{Status: StatusCaptchaRefused, RetryBudget: 3}},
			want:    released,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.store.waves = [][]Claimed{{claimed}}
			rec := &releaseRecorder{}
			if _, err := Run(context.Background(), tc.store, &fakeAnswers{}, tc.sidecar, optsReleasing(rec)); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(rec.calls, tc.want) {
				t.Errorf("ReleaseAllowance calls = %v, want %v", rec.calls, tc.want)
			}
		})
	}
}

// A run without a release hook (tests, unmetered deployments) still parks normally.
func TestRunWithoutAReleaseHookStillParks(t *testing.T) {
	store := &fakeStore{waves: [][]Claimed{{{QueueID: 1, UserID: 10, JobID: 100}}}}
	sidecar := &fakeSidecar{result: SidecarResult{Status: StatusParked}}
	stats, err := Run(context.Background(), store, &fakeAnswers{}, sidecar, opts())
	if err != nil {
		t.Fatal(err)
	}
	if stats.Blocked != 1 || !slices.Equal(store.parked, []int64{1}) {
		t.Errorf("stats=%+v parked=%v, want one park", stats, store.parked)
	}
}
