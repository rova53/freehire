package handler

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"

	"github.com/strelov1/freehire/internal/ai/plan"
	"github.com/strelov1/freehire/internal/api/apigen"
	"github.com/strelov1/freehire/internal/application/autoapply"
	"github.com/strelov1/freehire/internal/platform/config"
	"github.com/strelov1/freehire/internal/platform/db"
)

// Retry and cancel for an auto-apply attempt. Both are addressed by the job's slug, like the
// start route: a queue id dies on submission and cancel, while (caller, job) is the queue's
// unique key and what the tracker drawer and agents hold.

// autoApplyNoAttemptMessage answers a retry or cancel for a job the caller has no attempt on.
const autoApplyNoAttemptMessage = "there is no auto-apply attempt for this job"

// autoApplyEntryForSlug resolves the caller's attempt on the job behind slug. An unknown slug
// is pgx.ErrNoRows (404 over HTTP); a known job with no attempt is a 404 that says so.
func (h *assistantHandlers) autoApplyEntryForSlug(ctx context.Context, userID int64, slug string) (db.Job, db.GetAutoApplyQueueEntryForJobRow, error) {
	job, err := jobBySlugOrCode(ctx, h.queries, slug)
	if err != nil {
		return db.Job{}, db.GetAutoApplyQueueEntryForJobRow{}, err
	}
	row, err := h.queries.GetAutoApplyQueueEntryForJob(ctx, db.GetAutoApplyQueueEntryForJobParams{UserID: userID, JobID: job.ID})
	if errors.Is(err, pgx.ErrNoRows) {
		return job, row, fiber.NewError(fiber.StatusNotFound, autoApplyNoAttemptMessage)
	}
	return job, row, err
}

// retryAutoApply re-arms the caller's stuck attempt on the job behind slug — a park, a dead
// letter, or a tailoring failure — or refreshes the answer preview of one awaiting review, so
// an answer just added to the bank shows up in what is being approved.
//
// An attempt with no tailored CV yet has nothing the worker can pick up on its own: the
// orchestrator that tailors it ran and ended, so it is started again.
//
// A park or a terminal failure gave the day's unit back (the worker's ReleaseAllowance), so a
// retry charges again; one whose charge is still held (awaiting review, tailoring) is not
// charged twice, because the charge is idempotent by posting.
func (h *assistantHandlers) retryAutoApply(ctx context.Context, userID int64, slug string) error {
	job, entry, err := h.autoApplyEntryForSlug(ctx, userID, slug)
	if err != nil {
		return err
	}
	// The two refusals that read off the row alone answer before the charge, so a spent
	// allowance never hides why the attempt cannot be retried at all.
	if (entry.ReviewDecision.Valid && entry.ReviewDecision.String == autoApplyReviewDeclined) || entry.SubmitUncertainAt.Valid {
		return fiber.NewError(fiber.StatusConflict, autoApplyNotRetryableReason(entry))
	}
	// Only a stopped attempt (parked or failed) may have given its unit back; a live one still
	// holds its charge, so it skips the meter and RetryAutoApplyEntry answers it (a 409, or a
	// preview refresh) exactly as before.
	charged := false
	if autoapply.EntryStatusOf(entry.ReviewDecision, entry.FailedAt, entry.BlockedAt) == autoapply.EntryFailed {
		if charged, err = h.chargeAutoApplyRetry(ctx, userID, job.ID); err != nil {
			return err
		}
	}
	row, err := h.queries.RetryAutoApplyEntry(ctx, db.RetryAutoApplyEntryParams{ID: entry.ID, UserID: userID})
	if err != nil && charged {
		// The retry did not happen, so the unit it just took goes back. Only a unit taken HERE:
		// a charge the entry already held is not this call's to give back.
		h.releaseAutoApplyAllowance(ctx, userID, job.ID)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return fiber.NewError(fiber.StatusConflict, autoApplyNotRetryableReason(entry))
	}
	if err != nil {
		return err
	}
	if !row.TailoredCvID.Valid {
		h.publishSubmit(ctx, row.ID)
	}
	return nil
}

// autoApplyUncertainMessage refuses both retry and cancel of an attempt the employer may
// already hold: either would open the way to sending it twice.
const autoApplyUncertainMessage = "this application may already have reached the employer, so it is not sent again — check with the employer before applying another way"

// autoApplyNotRetryableReason says why RetryAutoApplyEntry declined the row the caller read.
// A concurrent change between that read and the write lands on the last case, which is still
// true of the row as it now stands.
func autoApplyNotRetryableReason(entry db.GetAutoApplyQueueEntryForJobRow) string {
	switch {
	case entry.ReviewDecision.Valid && entry.ReviewDecision.String == autoApplyReviewDeclined:
		return "this attempt was declined; cancel it and start a new one to apply after all"
	case entry.SubmitUncertainAt.Valid:
		return autoApplyUncertainMessage
	default:
		return "this attempt is not stuck, so there is nothing to retry"
	}
}

// cancelAutoApply withdraws the caller's attempt on the job behind slug, unless the worker
// may be submitting it at this moment — that window is refused rather than raced, because the
// browser driver cannot be called back.
//
// The orchestrator run that is waiting for this attempt's review decision is told, so it ends
// now rather than at its seven-day timeout.
func (h *assistantHandlers) cancelAutoApply(ctx context.Context, userID int64, slug string) error {
	job, entry, err := h.autoApplyEntryForSlug(ctx, userID, slug)
	if err != nil {
		return err
	}
	_, err = h.queries.CancelAutoApplyEntry(ctx, db.CancelAutoApplyEntryParams{
		ID: entry.ID, UserID: userID, LeaseSeconds: int64(config.LoadAutoApply().LeaseSeconds),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		if entry.SubmitUncertainAt.Valid {
			return fiber.NewError(fiber.StatusConflict, autoApplyUncertainMessage)
		}
		return fiber.NewError(fiber.StatusConflict, "this application is being submitted right now and can no longer be cancelled")
	}
	if err != nil {
		return err
	}
	// CancelAutoApplyEntry refuses a leased or uncertain entry and a submitted one has no row, so
	// a withdrawn attempt never reached the employer: its unit goes back.
	h.releaseAutoApplyAllowance(ctx, userID, job.ID)
	if !entry.ReviewDecision.Valid {
		h.publishReviewDecided(ctx, entry.ID, autoApplyCancelled)
	}
	return nil
}

// chargeAutoApplyRetry takes the caller's daily auto-apply unit for a retried posting and
// reports whether this call took a NEW one (false when the entry still held its charge).
//
// Like Enqueuer.charge, a fault refuses the retry rather than letting an uncharged submission
// through. A deployment without a plan store (test fixtures) retries unmetered.
func (h *assistantHandlers) chargeAutoApplyRetry(ctx context.Context, userID, jobID int64) (bool, error) {
	if h.plans == nil {
		return false, nil
	}
	d, err := h.plans.Consume(ctx, userID, plan.FeatureAutoApply, autoapply.AllowanceRef(jobID))
	switch {
	case err == nil:
		return d.Charge > 0, nil
	case errors.Is(err, plan.ErrRefused):
		return false, fiber.NewError(fiber.StatusPaymentRequired, autoApplyRetryAllowanceSpentMessage)
	default:
		return false, fmt.Errorf("charge auto-apply retry for job %d: %w", jobID, err)
	}
}

// autoApplyRetryAllowanceSpentMessage refuses a retry once the day's auto-apply units are spent.
const autoApplyRetryAllowanceSpentMessage = "today's auto-apply allowance is spent — retry this attempt tomorrow"

// releaseAutoApplyAllowance gives back the caller's daily auto-apply unit for a posting whose
// attempt ended with nothing sent (declined, cancelled, a retry that did not happen).
// Best-effort: the candidate's action already succeeded, so a failure is logged, never returned.
func (h *assistantHandlers) releaseAutoApplyAllowance(ctx context.Context, userID, jobID int64) {
	if h.plans == nil {
		return
	}
	if err := h.plans.Release(context.WithoutCancel(ctx), userID, plan.FeatureAutoApply, autoapply.AllowanceRef(jobID)); err != nil {
		log.Printf("auto-apply: releasing the allowance of user %d for job %d: %v", userID, jobID, err)
	}
}

// autoApplyCancelled is the decision an orchestrator run waiting on a review is told when the
// attempt it waits for was withdrawn instead. The run only records it.
const autoApplyCancelled = "cancelled"

// PostJobAutoApplyRetry is retryAutoApply over HTTP.
func (h *assistantHandlers) PostJobAutoApplyRetry(ctx context.Context, params apigen.PostJobAutoApplyRetryParams) (*apigen.PostJobAutoApplyRetryOK, error) {
	userID, err := requireUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.retryAutoApply(ctx, userID, params.Slug); err != nil {
		return nil, err
	}
	return &apigen.PostJobAutoApplyRetryOK{Data: apigen.AutoApplyRetried{Retried: true}}, nil
}

// DeleteJobAutoApply is cancelAutoApply over HTTP.
func (h *assistantHandlers) DeleteJobAutoApply(ctx context.Context, params apigen.DeleteJobAutoApplyParams) (*apigen.DeleteJobAutoApplyOK, error) {
	userID, err := requireUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.cancelAutoApply(ctx, userID, params.Slug); err != nil {
		return nil, err
	}
	return &apigen.DeleteJobAutoApplyOK{Data: apigen.AutoApplyCancelled{Cancelled: true}}, nil
}
