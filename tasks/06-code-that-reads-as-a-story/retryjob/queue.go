package retryjob

import (
	"errors"
	"fmt"
)

// You don't need to change this file. Queue stands in for a real message
// queue (like the Kafka topics our services use): messages are kept in order,
// each has an offset (its position), and old ones can expire.

// ErrOffsetNotFound means there's no message at the offset asked for, because
// it has expired or hasn't been written yet.
var ErrOffsetNotFound = errors.New("no message at offset")

// Message is one entry on the queue.
type Message struct {
	Offset int
	Body   []byte
}

// Queue is an in-memory, ordered list of messages, with a saved position for
// each consumer group.
type Queue struct {
	oldestOffset    int
	bodies          [][]byte
	committedOffset map[string]int
}

// NewQueue returns a queue whose first message is at oldestOffset (earlier
// ones have expired), holding bodies in order.
func NewQueue(oldestOffset int, bodies ...[]byte) *Queue {
	return &Queue{oldestOffset: oldestOffset, bodies: bodies, committedOffset: map[string]int{}}
}

// OldestOffset returns the offset of the oldest message still on the queue.
func (queue *Queue) OldestOffset() int {
	return queue.oldestOffset
}

// NewestOffset returns the offset of the newest message, or OldestOffset-1 if
// the queue is empty.
func (queue *Queue) NewestOffset() int {
	return queue.oldestOffset + len(queue.bodies) - 1
}

// Read returns the message at offset.
func (queue *Queue) Read(offset int) (Message, error) {
	index := offset - queue.oldestOffset
	if index < 0 || index >= len(queue.bodies) {
		return Message{}, fmt.Errorf("read offset %d: %w", offset, ErrOffsetNotFound)
	}
	return Message{Offset: offset, Body: queue.bodies[index]}, nil
}

// Append adds a message to the end of the queue.
func (queue *Queue) Append(body []byte) error {
	queue.bodies = append(queue.bodies, body)
	return nil
}

// Committed returns the offset a consumer group saved as the next one to
// read, and false if it has never saved one.
func (queue *Queue) Committed(consumerGroup string) (int, bool) {
	offset, found := queue.committedOffset[consumerGroup]
	return offset, found
}

// Commit saves the next offset a consumer group should read.
func (queue *Queue) Commit(consumerGroup string, nextOffset int) error {
	queue.committedOffset[consumerGroup] = nextOffset
	return nil
}
