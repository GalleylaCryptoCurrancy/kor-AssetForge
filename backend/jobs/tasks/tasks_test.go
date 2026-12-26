package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/hibiken/asynq"
	"github.com/parkerwinner/kor-AssetForge/models"
	"github.com/parkerwinner/kor-AssetForge/services"
	"github.com/parkerwinner/kor-AssetForge/services/compliance"
	"github.com/stretchr/testify/require"
)

type fakeScreener struct {
	gotID uint
	gotIP string
	err   error
}

func (f *fakeScreener) ScreenByID(_ context.Context, id uint, ip string) (*models.AMLScreening, error) {
	f.gotID, f.gotIP = id, ip
	return &models.AMLScreening{}, f.err
}

type fakeSender struct {
	got *services.EmailMessage
	err error
}

func (f *fakeSender) SendWithFailover(msg *services.EmailMessage) error {
	f.got = msg
	return f.err
}

func TestAMLScreenTaskRoundTrip(t *testing.T) {
	task, err := NewAMLScreenTask(42, "1.2.3.4")
	require.NoError(t, err)
	require.Equal(t, TypeAMLScreen, task.Type())

	s := &fakeScreener{}
	require.NoError(t, HandleAMLScreen(s)(context.Background(), task))
	require.EqualValues(t, 42, s.gotID)
	require.Equal(t, "1.2.3.4", s.gotIP)
}

func TestAMLScreenProviderErrorIsRetried(t *testing.T) {
	task, _ := NewAMLScreenTask(1, "")
	err := HandleAMLScreen(&fakeScreener{err: errors.New("provider down")})(context.Background(), task)
	require.EqualError(t, err, "provider down")
	require.False(t, errors.Is(err, asynq.SkipRetry))
}

func TestAMLScreenMissingRecordSkipsRetry(t *testing.T) {
	task, _ := NewAMLScreenTask(1, "")
	err := HandleAMLScreen(&fakeScreener{err: fmt.Errorf("%w: 1", compliance.ErrKYCRecordNotFound)})(context.Background(), task)
	require.ErrorIs(t, err, asynq.SkipRetry)
}

func TestAMLScreenBadPayloadSkipsRetry(t *testing.T) {
	s := &fakeScreener{}
	for _, payload := range []string{"not json", `{"kyc_record_id":0}`} {
		err := HandleAMLScreen(s)(context.Background(), asynq.NewTask(TypeAMLScreen, []byte(payload)))
		require.ErrorIs(t, err, asynq.SkipRetry)
	}
	require.Zero(t, s.gotID)
}

func TestEmailDeliverTaskRoundTrip(t *testing.T) {
	msg := &services.EmailMessage{To: "a@b.co", ToName: "A", Subject: "Hi", PlainText: "p", HTML: "<p>h</p>"}
	task, err := NewEmailDeliverTask(msg)
	require.NoError(t, err)
	require.Equal(t, TypeEmailDeliver, task.Type())
	var decoded services.EmailMessage
	require.NoError(t, json.Unmarshal(task.Payload(), &decoded))
	require.Equal(t, *msg, decoded)

	sender := &fakeSender{}
	require.NoError(t, HandleEmailDeliver(sender)(context.Background(), task))
	require.Equal(t, msg, sender.got)
}

func TestEmailDeliverErrorIsRetried(t *testing.T) {
	task, _ := NewEmailDeliverTask(&services.EmailMessage{To: "a@b.co"})
	err := HandleEmailDeliver(&fakeSender{err: errors.New("smtp down")})(context.Background(), task)
	require.EqualError(t, err, "smtp down")
}

func TestEmailDeliverBadPayloadSkipsRetry(t *testing.T) {
	sender := &fakeSender{}
	for _, payload := range []string{"{", `{"To":""}`} {
		err := HandleEmailDeliver(sender)(context.Background(), asynq.NewTask(TypeEmailDeliver, []byte(payload)))
		require.ErrorIs(t, err, asynq.SkipRetry)
	}
	require.Nil(t, sender.got)
}
