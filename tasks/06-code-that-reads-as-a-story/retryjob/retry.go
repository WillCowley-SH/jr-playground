// Package retryjob retries claims that failed to reach the insurer. Each
// failed claim sits on a retry queue. The job reads the queue and sends each
// claim to the insurer again.
package retryjob

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
)

// Claim is a claim waiting to be sent to the insurer.
type Claim struct {
	ID       string `json:"id"`
	MemberID string `json:"member_id"`
	Attempts int    `json:"attempts"`
}

// Range is the first and last offset to read, both included.
type Range struct {
	Start, End int
}

// Config is the job's settings.
type Config struct {
	Group string
	Range *Range
}

// SendFunc sends a claim to the insurer.
type SendFunc func(claim Claim) error

type publishFunc func(body []byte) error

// Run sends each claim on the queue to the insurer: only cfg.Range if set,
// otherwise everything new since the last run, then saves where it got to. A
// claim that fails again is put back on the end of the queue with Attempts one
// higher. A replay of cfg.Range saves nothing and re-adds nothing.
func Run(cfg Config, queue *Queue, send SendFunc) error {
	if cfg.Range != nil {
		return replayRange(cfg, queue, send)
	}
	return replayAll(cfg, queue, send)
}

func replayRange(cfg Config, queue *Queue, send SendFunc) error {
	oldest, newest := getFirstAndLast(queue)
	if err := checkRange(*cfg.Range, oldest, newest); err != nil {
		return fmt.Errorf("replay range: %w", err)
	}
	_, err := processMessages(queue, *cfg.Range, send, queue.Append)
	return err
}

func replayAll(cfg Config, queue *Queue, send SendFunc) error {
	oldest, newest := getFirstAndLast(queue)
	committed := getCommitted(queue, cfg)
	if committed >= 0 && committed < oldest {
		log.Printf("committed offset %d expired, oldest is %d", committed, oldest)
	}
	start := max(committed, oldest)
	if start > newest {
		return nil
	}
	latest, err := processMessages(queue, Range{Start: start, End: newest}, send, queue.Append)
	if latest < start {
		return err
	}
	return errors.Join(err, commit(queue, cfg, latest+1))
}

func processMessages(queue *Queue, offsets Range, send SendFunc, publish publishFunc) (int, error) {
	latest := offsets.Start - 1
	for offset := offsets.Start; offset <= offsets.End; offset++ {
		msg, err := queue.Read(offset)
		if err != nil {
			return latest, err
		}
		if err := processMessage(msg, send, publish); err != nil {
			return latest, fmt.Errorf("offset %d: %w", msg.Offset, err)
		}
		latest = msg.Offset
	}
	return latest, nil
}

func processMessage(msg Message, send SendFunc, publish publishFunc) error {
	claim, err := decodeAndSend(msg, send)
	if err == nil {
		return nil
	}
	if publish == nil {
		log.Printf("replay: claim %s failed, not re-added: %v", claim.ID, err)
		return nil
	}
	claim.Attempts++
	body, err := json.Marshal(claim)
	if err != nil {
		return err
	}
	return publish(body)
}

func decodeAndSend(msg Message, send SendFunc) (Claim, error) {
	var claim Claim
	if err := json.Unmarshal(msg.Body, &claim); err != nil {
		return claim, err
	}
	return claim, send(claim)
}

func getFirstAndLast(queue *Queue) (int, int) {
	return queue.OldestOffset(), queue.NewestOffset()
}

func getCommitted(queue *Queue, cfg Config) int {
	offset, ok := queue.Committed(cfg.Group)
	if !ok {
		return -1
	}
	return offset
}

func commit(queue *Queue, cfg Config, offset int) error {
	return queue.Commit(cfg.Group, offset)
}

func checkRange(offsets Range, oldest, newest int) error {
	if offsets.Start > offsets.End {
		return fmt.Errorf("start %d is after end %d", offsets.Start, offsets.End)
	}
	if offsets.Start < oldest {
		return fmt.Errorf("start %d has expired, oldest is %d", offsets.Start, oldest)
	}
	if offsets.End > newest {
		return fmt.Errorf("end %d is not written yet, newest is %d", offsets.End, newest)
	}
	return nil
}
