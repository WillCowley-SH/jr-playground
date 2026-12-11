package retryjob

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests check what the job does, through Run. Keep every case passing
// while you refactor. If you change how the job is built (Part 3), change how
// the tests build it, not what they check.

const consumerGroup = "claim-retry-job"

// fakeInsurer records the claims sent to it, and fails the ones listed in
// failIDs.
type fakeInsurer struct {
	sentIDs []string
	failIDs map[string]bool
}

func (insurer *fakeInsurer) send(claim Claim) error {
	insurer.sentIDs = append(insurer.sentIDs, claim.ID)
	if insurer.failIDs[claim.ID] {
		return errors.New("insurer unavailable")
	}
	return nil
}

func setupClaimBody(t *testing.T, id string) []byte {
	t.Helper()
	body, err := json.Marshal(Claim{ID: id, MemberID: "M-" + id})
	require.NoError(t, err)
	return body
}

func readClaim(t *testing.T, queue *Queue, offset int) Claim {
	t.Helper()
	message, err := queue.Read(offset)
	require.NoError(t, err)
	var claim Claim
	require.NoError(t, json.Unmarshal(message.Body, &claim))
	return claim
}

func TestRun_ShouldSendEveryClaimAndSaveProgress_WhenFirstRun(t *testing.T) {
	// Arrange
	queue := NewQueue(0, setupClaimBody(t, "C-1"), setupClaimBody(t, "C-2"))
	insurer := &fakeInsurer{}

	// Act
	err := Run(Config{Group: consumerGroup}, queue, insurer.send)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, []string{"C-1", "C-2"}, insurer.sentIDs)
	committed, found := queue.Committed(consumerGroup)
	assert.True(t, found)
	assert.Equal(t, 2, committed)
}

func TestRun_ShouldSendOnlyNewClaims_WhenRunAgain(t *testing.T) {
	// Arrange
	queue := NewQueue(0, setupClaimBody(t, "C-1"))
	require.NoError(t, Run(Config{Group: consumerGroup}, queue, (&fakeInsurer{}).send))
	require.NoError(t, queue.Append(setupClaimBody(t, "C-2")))
	insurer := &fakeInsurer{}

	// Act
	err := Run(Config{Group: consumerGroup}, queue, insurer.send)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, []string{"C-2"}, insurer.sentIDs)
}

func TestRun_ShouldPutFailedClaimBackOnQueue_WhenInsurerFails(t *testing.T) {
	// Arrange
	queue := NewQueue(0, setupClaimBody(t, "C-1"), setupClaimBody(t, "C-2"))
	insurer := &fakeInsurer{failIDs: map[string]bool{"C-1": true}}

	// Act
	err := Run(Config{Group: consumerGroup}, queue, insurer.send)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, []string{"C-1", "C-2"}, insurer.sentIDs)
	assert.Equal(t, 2, queue.NewestOffset())
	requeued := readClaim(t, queue, 2)
	assert.Equal(t, "C-1", requeued.ID)
	assert.Equal(t, 1, requeued.Attempts)
}

func TestRun_ShouldStartAtOldest_WhenSavedProgressHasExpired(t *testing.T) {
	// Arrange
	queue := NewQueue(5, setupClaimBody(t, "C-5"), setupClaimBody(t, "C-6"))
	require.NoError(t, queue.Commit(consumerGroup, 2))
	insurer := &fakeInsurer{}

	// Act
	err := Run(Config{Group: consumerGroup}, queue, insurer.send)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, []string{"C-5", "C-6"}, insurer.sentIDs)
}

func TestRun_ShouldSendOnlyRangeAndSaveNothing_WhenReplaying(t *testing.T) {
	// Arrange
	queue := NewQueue(0, setupClaimBody(t, "C-1"), setupClaimBody(t, "C-2"), setupClaimBody(t, "C-3"))
	insurer := &fakeInsurer{}

	// Act
	err := Run(Config{Group: consumerGroup, Range: &Range{Start: 1, End: 2}}, queue, insurer.send)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, []string{"C-2", "C-3"}, insurer.sentIDs)
	_, found := queue.Committed(consumerGroup)
	assert.False(t, found)
}

func TestRun_ShouldReturnError_WhenReplayRangeHasExpired(t *testing.T) {
	// Arrange
	queue := NewQueue(5, setupClaimBody(t, "C-5"))

	// Act
	err := Run(Config{Group: consumerGroup, Range: &Range{Start: 1, End: 5}}, queue, (&fakeInsurer{}).send)

	// Assert
	assert.Error(t, err)
}
