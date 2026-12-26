// Package tasks defines the background job types processed by jobs.Worker.
package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/parkerwinner/kor-AssetForge/models"
	"github.com/parkerwinner/kor-AssetForge/services"
	"github.com/parkerwinner/kor-AssetForge/services/compliance"
)

const (
	TypeAMLScreen    = "compliance:aml_screen"
	TypeEmailDeliver = "email:deliver"

	QueueCritical = "critical"
	QueueDefault  = "default"
)

// AMLScreenPayload identifies the KYC record to screen.
type AMLScreenPayload struct {
	KYCRecordID uint   `json:"kyc_record_id"`
	ClientIP    string `json:"client_ip"`
}

// NewAMLScreenTask builds a compliance:aml_screen task.
func NewAMLScreenTask(kycRecordID uint, clientIP string) (*asynq.Task, error) {
	payload, err := json.Marshal(AMLScreenPayload{KYCRecordID: kycRecordID, ClientIP: clientIP})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeAMLScreen, payload,
		asynq.Queue(QueueCritical), asynq.MaxRetry(5), asynq.Timeout(2*time.Minute)), nil
}

// AMLScreener is the part of compliance.AMLScreener the job needs.
type AMLScreener interface {
	ScreenByID(ctx context.Context, kycID uint, clientIP string) (*models.AMLScreening, error)
}

// HandleAMLScreen screens the record named in the payload. Provider errors are
// returned so the task is retried with backoff; the screener has already
// routed the record to manual review by then.
func HandleAMLScreen(screener AMLScreener) asynq.HandlerFunc {
	return func(ctx context.Context, t *asynq.Task) error {
		var p AMLScreenPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil || p.KYCRecordID == 0 {
			return fmt.Errorf("invalid aml screen payload: %v: %w", err, asynq.SkipRetry)
		}
		if _, err := screener.ScreenByID(ctx, p.KYCRecordID, p.ClientIP); err != nil {
			if errors.Is(err, compliance.ErrKYCRecordNotFound) {
				return fmt.Errorf("%v: %w", err, asynq.SkipRetry)
			}
			return err
		}
		return nil
	}
}

// NewEmailDeliverTask builds an email:deliver task for a rendered message.
func NewEmailDeliverTask(msg *services.EmailMessage) (*asynq.Task, error) {
	payload, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeEmailDeliver, payload,
		asynq.Queue(QueueDefault), asynq.MaxRetry(8), asynq.Timeout(time.Minute)), nil
}

// EmailSender delivers a rendered message through the configured providers.
type EmailSender interface {
	SendWithFailover(msg *services.EmailMessage) error
}

// HandleEmailDeliver sends the message; a delivery error is retried with backoff.
func HandleEmailDeliver(sender EmailSender) asynq.HandlerFunc {
	return func(_ context.Context, t *asynq.Task) error {
		var msg services.EmailMessage
		if err := json.Unmarshal(t.Payload(), &msg); err != nil || msg.To == "" {
			return fmt.Errorf("invalid email payload: %v: %w", err, asynq.SkipRetry)
		}
		return sender.SendWithFailover(&msg)
	}
}
