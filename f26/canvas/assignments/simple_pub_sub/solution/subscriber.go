package pubsub

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Message is one element of the messages array in a fetch response.
type Message struct {
	ID        int64     `json:"id"`
	Topic     string    `json:"topic"`
	Payload   string    `json:"payload"`
	CreatedAt time.Time `json:"created_at"`
}

// PublishRequest is the body of POST /publish.
type PublishRequest struct {
	Topic   string `json:"topic"`
	Payload string `json:"payload"`
}

// PublishResponse is the body the server returns for POST /publish.
type PublishResponse struct {
	MessageID int64  `json:"message_id"`
	Topic     string `json:"topic"`
	Status    string `json:"status"`
}

// FetchResponse is the body the server returns for GET /fetch.
type FetchResponse struct {
	Topic           string    `json:"topic"`
	LastSeenID      int64     `json:"last_seen_id"`
	LatestMessageID int64     `json:"latest_message_id"`
	Count           int       `json:"count"`
	Messages        []Message `json:"messages"`
}

// DefaultLimit is the batch size a Subscriber asks for when none is given.
const DefaultLimit = 50

// Publish appends payload to topic on the server at serverURL and returns
// the message id the server assigned.
func Publish(ctx context.Context, serverURL, topic, payload string) (int64, error) {
	body, err := json.Marshal(PublishRequest{Topic: topic, Payload: payload})
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, serverURL+"/publish", bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		text, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return 0, fmt.Errorf("publish: server returned HTTP %d: %s", resp.StatusCode, bytes.TrimSpace(text))
	}
	var pr PublishResponse
	if err := json.NewDecoder(resp.Body).Decode(&pr); err != nil {
		return 0, fmt.Errorf("publish: decoding response: %w", err)
	}
	if pr.MessageID <= 0 {
		return 0, errors.New("publish: server did not return a message id")
	}
	return pr.MessageID, nil
}

// Subscriber polls one topic and remembers the id of the last message it
// returned to its caller. That id is the only state a subscriber keeps.
type Subscriber struct {
	ServerURL string
	Topic     string
	Limit     int
	Client    *http.Client

	lastSeenID int64
	latestID   int64
}

// NewSubscriber returns a subscriber for topic that has seen nothing yet and
// asks for at most limit messages per poll. A limit of 0 or less means
// DefaultLimit.
func NewSubscriber(serverURL, topic string, limit int) *Subscriber {
	if limit <= 0 {
		limit = DefaultLimit
	}
	return &Subscriber{
		ServerURL: serverURL,
		Topic:     topic,
		Limit:     limit,
		Client:    &http.Client{Timeout: 5 * time.Second},
	}
}

// LastSeenID returns the id of the last message the subscriber has processed,
// or 0 if it has not processed any.
func (s *Subscriber) LastSeenID() int64 {
	return s.lastSeenID
}

// Lag returns how many messages the server had published to the topic beyond
// the last seen id as of the most recent successful poll, or 0 before any poll.
func (s *Subscriber) Lag() int64 {
	if s.latestID <= s.lastSeenID {
		return 0
	}
	return s.latestID - s.lastSeenID
}

// Report describes the subscriber's position on its topic.
func (s *Subscriber) Report() string {
	return fmt.Sprintf("This is the last thing I saw on topic '%s': Message ID #%d", s.Topic, s.lastSeenID)
}

// Poll fetches one batch of messages published after the last seen id, in id
// order, and advances the last seen id to the last message returned. On error
// the last seen id does not change.
func (s *Subscriber) Poll(ctx context.Context) ([]Message, error) {
	q := url.Values{}
	q.Set("topic", s.Topic)
	q.Set("last_seen_id", strconv.FormatInt(s.lastSeenID, 10))
	q.Set("limit", strconv.Itoa(s.Limit))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.ServerURL+"/fetch?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		text, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("fetch: server returned HTTP %d: %s", resp.StatusCode, bytes.TrimSpace(text))
	}
	var fr FetchResponse
	if err := json.NewDecoder(resp.Body).Decode(&fr); err != nil {
		return nil, fmt.Errorf("fetch: decoding response: %w", err)
	}
	s.latestID = fr.LatestMessageID
	for _, m := range fr.Messages {
		if m.ID > s.lastSeenID {
			s.lastSeenID = m.ID
		}
	}
	return fr.Messages, nil
}

// CatchUp polls until the subscriber has seen everything the server has for
// the topic, returning every message it fetched in id order.
func (s *Subscriber) CatchUp(ctx context.Context) ([]Message, error) {
	var all []Message
	for {
		batch, err := s.Poll(ctx)
		if err != nil {
			return all, err
		}
		all = append(all, batch...)
		if len(batch) == 0 || s.Lag() == 0 {
			return all, nil
		}
	}
}

// Run polls immediately and then once every interval, calling handle for each
// new message in id order, until ctx is done. A failed poll is logged and
// retried at the next tick.
func (s *Subscriber) Run(ctx context.Context, interval time.Duration, handle func(Message)) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		msgs, err := s.CatchUp(ctx)
		for _, m := range msgs {
			handle(m)
		}
		if err != nil && ctx.Err() == nil {
			log.Printf("subscriber %q: poll failed: %v", s.Topic, err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
