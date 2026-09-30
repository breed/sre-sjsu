package pubsub

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"
)

// The broker speaks the server's wire format with its own types so that the
// package under test is held to the contract, not to its own struct tags.
type wireMessage struct {
	ID        int64     `json:"id"`
	Topic     string    `json:"topic"`
	Payload   string    `json:"payload"`
	CreatedAt time.Time `json:"created_at"`
}

type wirePublishRequest struct {
	Topic   string `json:"topic"`
	Payload string `json:"payload"`
}

type wirePublishResponse struct {
	MessageID int64  `json:"message_id"`
	Topic     string `json:"topic"`
	Status    string `json:"status"`
}

type wireFetchResponse struct {
	Topic           string        `json:"topic"`
	LastSeenID      int64         `json:"last_seen_id"`
	LatestMessageID int64         `json:"latest_message_id"`
	Count           int           `json:"count"`
	Messages        []wireMessage `json:"messages"`
}

// broker is an in-memory stand-in for the pub/sub server with the same HTTP
// contract: POST /publish and GET /fetch. It records every request it sees.
type broker struct {
	mu       sync.Mutex
	nextID   int64
	topics   map[string][]wireMessage
	requests []*http.Request
	bodies   []wirePublishRequest
	// failStatus, when non-zero, makes every request fail with that status.
	failStatus int
	// garbage, when set, makes /fetch answer 200 with a body that is not JSON.
	garbage bool
	srv     *httptest.Server
}

func newBroker(t *testing.T) *broker {
	t.Helper()
	b := &broker{nextID: 1, topics: map[string][]wireMessage{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/publish", b.handlePublish)
	mux.HandleFunc("/fetch", b.handleFetch)
	b.srv = httptest.NewServer(mux)
	t.Cleanup(b.srv.Close)
	return b
}

func (b *broker) URL() string { return b.srv.URL }

// add appends a message directly, bypassing HTTP, and returns its id.
func (b *broker) add(topic, payload string) int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	m := wireMessage{ID: b.nextID, Topic: topic, Payload: payload, CreatedAt: time.Now().UTC()}
	b.nextID++
	b.topics[topic] = append(b.topics[topic], m)
	return m.ID
}

func (b *broker) handlePublish(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()
	b.requests = append(b.requests, r)
	fail := b.failStatus
	b.mu.Unlock()
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if fail != 0 {
		http.Error(w, "simulated failure", fail)
		return
	}
	var req wirePublishRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Topic == "" || req.Payload == "" {
		http.Error(w, "Invalid JSON payload: 'topic' and 'payload' are required", http.StatusBadRequest)
		return
	}
	b.mu.Lock()
	b.bodies = append(b.bodies, req)
	b.mu.Unlock()
	id := b.add(req.Topic, req.Payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(wirePublishResponse{MessageID: id, Topic: req.Topic, Status: "published"})
}

func (b *broker) handleFetch(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()
	b.requests = append(b.requests, r)
	fail, garbage := b.failStatus, b.garbage
	b.mu.Unlock()
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if fail != 0 {
		http.Error(w, "simulated failure", fail)
		return
	}
	if garbage {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, "<html>this is not json</html>")
		return
	}
	q := r.URL.Query()
	topic := q.Get("topic")
	if topic == "" {
		http.Error(w, "Missing required query parameter 'topic'", http.StatusBadRequest)
		return
	}
	var lastSeen int64
	if s := q.Get("last_seen_id"); s != "" {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil || n < 0 {
			http.Error(w, "Invalid 'last_seen_id' parameter", http.StatusBadRequest)
			return
		}
		lastSeen = n
	}
	limit := 50
	if s := q.Get("limit"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 && n <= 500 {
			limit = n
		}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]wireMessage, 0)
	var latest int64
	for _, m := range b.topics[topic] {
		if m.ID > latest {
			latest = m.ID
		}
		if m.ID > lastSeen && len(out) < limit {
			out = append(out, m)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(wireFetchResponse{
		Topic: topic, LastSeenID: lastSeen, LatestMessageID: latest, Count: len(out), Messages: out,
	})
}

// fetches returns the recorded GET /fetch requests.
func (b *broker) fetches() []*http.Request {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []*http.Request
	for _, r := range b.requests {
		if r.URL.Path == "/fetch" {
			out = append(out, r)
		}
	}
	return out
}

func ids(msgs []Message) []int64 {
	out := make([]int64, len(msgs))
	for i, m := range msgs {
		out[i] = m.ID
	}
	return out
}

func wantIDs(t *testing.T, what string, msgs []Message, from, to int64) {
	t.Helper()
	var want []int64
	for id := from; id <= to; id++ {
		want = append(want, id)
	}
	got := ids(msgs)
	if len(got) != len(want) {
		t.Fatalf("%s: expected %d messages with ids %v, got %d: %v", what, len(want), want, len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s: expected ids %v in order, got %v", what, want, got)
		}
	}
}

func TestNewSubscriberStartsAtZero(t *testing.T) {
	sub := NewSubscriber("http://localhost:8080", "sports", 0)
	if sub == nil {
		t.Fatal("NewSubscriber returned nil")
	}
	if got := sub.LastSeenID(); got != 0 {
		t.Errorf("a new subscriber should have LastSeenID 0, got %d", got)
	}
	if got := sub.Lag(); got != 0 {
		t.Errorf("a new subscriber should have Lag 0, got %d", got)
	}
	if got, want := sub.Report(), "This is the last thing I saw on topic 'sports': Message ID #0"; got != want {
		t.Errorf("Report() before any poll:\n got %q\nwant %q", got, want)
	}
	if sub.Limit != DefaultLimit {
		t.Errorf("a limit of 0 should become DefaultLimit (%d), got %d", DefaultLimit, sub.Limit)
	}
	if sub.Topic != "sports" || sub.ServerURL != "http://localhost:8080" {
		t.Errorf("subscriber should keep its topic and server url, got %q and %q", sub.Topic, sub.ServerURL)
	}
}

func TestPublish(t *testing.T) {
	b := newBroker(t)
	ctx := context.Background()
	id1, err := Publish(ctx, b.URL(), "sports", "Team A defeated Team B 3-2 in overtime.")
	if err != nil {
		t.Fatalf("Publish returned an error: %v", err)
	}
	id2, err := Publish(ctx, b.URL(), "sports", "Player X scored 25 points.")
	if err != nil {
		t.Fatalf("second Publish returned an error: %v", err)
	}
	if id1 != 1 || id2 != 2 {
		t.Errorf("expected the server's message ids 1 and 2, got %d and %d", id1, id2)
	}
	b.mu.Lock()
	bodies := append([]wirePublishRequest(nil), b.bodies...)
	reqs := append([]*http.Request(nil), b.requests...)
	b.mu.Unlock()
	if len(bodies) != 2 {
		t.Fatalf("expected the broker to receive 2 publish bodies, got %d", len(bodies))
	}
	if bodies[0].Topic != "sports" || bodies[0].Payload != "Team A defeated Team B 3-2 in overtime." {
		t.Errorf("first publish body should carry the topic and payload, got %+v", bodies[0])
	}
	for _, r := range reqs {
		if r.Method != http.MethodPost || r.URL.Path != "/publish" {
			t.Errorf("Publish must POST to /publish, got %s %s", r.Method, r.URL.Path)
		}
	}
	if msgs := b.topics["sports"]; len(msgs) != 2 || msgs[1].Payload != "Player X scored 25 points." {
		t.Errorf("published messages should be stored on the topic in order, got %+v", msgs)
	}
	b.mu.Lock()
	b.failStatus = http.StatusInternalServerError
	b.mu.Unlock()
	if _, err := Publish(ctx, b.URL(), "sports", "boom"); err == nil {
		t.Error("Publish must return an error when the server does not answer 201 Created")
	}
}

func TestPollFromStart(t *testing.T) {
	b := newBroker(t)
	b.add("sports", "Team A defeated Team B 3-2 in overtime.")
	b.add("sports", "Player X scored 25 points.")
	b.add("sports", "Championship match scheduled for Sunday.")

	sub := NewSubscriber(b.URL(), "sports", 50)
	msgs, err := sub.Poll(context.Background())
	if err != nil {
		t.Fatalf("Poll returned an error: %v", err)
	}
	wantIDs(t, "first poll", msgs, 1, 3)
	if msgs[1].Payload != "Player X scored 25 points." || msgs[1].Topic != "sports" {
		t.Errorf("messages must carry the server's topic and payload, got %+v", msgs[1])
	}
	if msgs[2].CreatedAt.IsZero() {
		t.Errorf("messages must decode created_at, got a zero time")
	}
	if got := sub.LastSeenID(); got != 3 {
		t.Errorf("after fetching ids 1-3 LastSeenID should be 3, got %d", got)
	}
	reqs := b.fetches()
	if len(reqs) != 1 {
		t.Fatalf("expected exactly one GET /fetch, got %d", len(reqs))
	}
	q := reqs[0].URL.Query()
	if q.Get("topic") != "sports" {
		t.Errorf("fetch must send topic=sports, got %q", q.Get("topic"))
	}
	if q.Get("last_seen_id") != "0" {
		t.Errorf("first fetch must send last_seen_id=0, got %q", q.Get("last_seen_id"))
	}
	if q.Get("limit") != "50" {
		t.Errorf("fetch must send the subscriber's limit (50), got %q", q.Get("limit"))
	}
}

func TestPollAdvancesCursor(t *testing.T) {
	b := newBroker(t)
	for i := 1; i <= 3; i++ {
		b.add("sports", fmt.Sprintf("message %d", i))
	}
	sub := NewSubscriber(b.URL(), "sports", 50)
	ctx := context.Background()
	msgs, err := sub.Poll(ctx)
	if err != nil {
		t.Fatalf("first Poll returned an error: %v", err)
	}
	wantIDs(t, "first poll", msgs, 1, 3)

	b.add("sports", "message 4")
	b.add("sports", "message 5")
	msgs, err = sub.Poll(ctx)
	if err != nil {
		t.Fatalf("second Poll returned an error: %v", err)
	}
	wantIDs(t, "second poll", msgs, 4, 5)
	if got := sub.LastSeenID(); got != 5 {
		t.Errorf("after the second poll LastSeenID should be 5, got %d", got)
	}
	reqs := b.fetches()
	if len(reqs) != 2 {
		t.Fatalf("expected two GET /fetch requests, got %d", len(reqs))
	}
	if got := reqs[1].URL.Query().Get("last_seen_id"); got != "3" {
		t.Errorf("second fetch must send last_seen_id=3 (the last id returned), got %q", got)
	}

	msgs, err = sub.Poll(ctx)
	if err != nil {
		t.Fatalf("third Poll returned an error: %v", err)
	}
	if len(msgs) != 0 {
		t.Errorf("a poll with nothing new must return no messages, got ids %v", ids(msgs))
	}
	if got := sub.LastSeenID(); got != 5 {
		t.Errorf("an empty poll must not move LastSeenID, got %d", got)
	}
}

func TestPollTopicIsolationAndEscaping(t *testing.T) {
	b := newBroker(t)
	b.add("sports", "sports 1")
	b.add("world news", "news 1")
	b.add("sports", "sports 2")
	b.add("world news", "news 2")
	b.add("q&a", "question 1")

	ctx := context.Background()
	news := NewSubscriber(b.URL(), "world news", 50)
	msgs, err := news.Poll(ctx)
	if err != nil {
		t.Fatalf("Poll on topic 'world news' returned an error: %v", err)
	}
	if got := ids(msgs); len(got) != 2 || got[0] != 2 || got[1] != 4 {
		t.Fatalf("topic 'world news' should return ids [2 4], got %v (is the topic query-escaped?)", got)
	}
	if got := news.LastSeenID(); got != 4 {
		t.Errorf("LastSeenID should be 4, got %d", got)
	}
	qa := NewSubscriber(b.URL(), "q&a", 50)
	msgs, err = qa.Poll(ctx)
	if err != nil {
		t.Fatalf("Poll on topic 'q&a' returned an error: %v", err)
	}
	if got := ids(msgs); len(got) != 1 || got[0] != 5 {
		t.Fatalf("topic 'q&a' should return id [5], got %v (an unescaped & splits the query string)", got)
	}
	for _, r := range b.fetches() {
		if topic := r.URL.Query().Get("topic"); topic != "world news" && topic != "q&a" {
			t.Errorf("the server should decode the topic exactly, got %q", topic)
		}
	}
}

func TestPollHonorsLimit(t *testing.T) {
	b := newBroker(t)
	for i := 1; i <= 120; i++ {
		b.add("sports", fmt.Sprintf("message %d", i))
	}
	sub := NewSubscriber(b.URL(), "sports", 50)
	ctx := context.Background()

	msgs, err := sub.Poll(ctx)
	if err != nil {
		t.Fatalf("first Poll returned an error: %v", err)
	}
	wantIDs(t, "first poll", msgs, 1, 50)
	if got := sub.Lag(); got != 70 {
		t.Errorf("after seeing 50 of 120 messages Lag should be 70, got %d", got)
	}
	msgs, err = sub.Poll(ctx)
	if err != nil {
		t.Fatalf("second Poll returned an error: %v", err)
	}
	wantIDs(t, "second poll", msgs, 51, 100)
	if got := sub.Lag(); got != 20 {
		t.Errorf("after seeing 100 of 120 messages Lag should be 20, got %d", got)
	}
	msgs, err = sub.Poll(ctx)
	if err != nil {
		t.Fatalf("third Poll returned an error: %v", err)
	}
	wantIDs(t, "third poll", msgs, 101, 120)
	if got := sub.Lag(); got != 0 {
		t.Errorf("once caught up Lag should be 0, got %d", got)
	}
	if got := sub.LastSeenID(); got != 120 {
		t.Errorf("LastSeenID should be 120, got %d", got)
	}
	for i, r := range b.fetches() {
		if got := r.URL.Query().Get("limit"); got != "50" {
			t.Errorf("fetch %d must send limit=50, got %q", i+1, got)
		}
	}
}

func TestReport(t *testing.T) {
	b := newBroker(t)
	for i := 1; i <= 42; i++ {
		b.add("sports", fmt.Sprintf("message %d", i))
	}
	sub := NewSubscriber(b.URL(), "sports", 100)
	if _, err := sub.Poll(context.Background()); err != nil {
		t.Fatalf("Poll returned an error: %v", err)
	}
	want := "This is the last thing I saw on topic 'sports': Message ID #42"
	if got := sub.Report(); got != want {
		t.Errorf("Report():\n got %q\nwant %q", got, want)
	}
}

func TestCatchUp(t *testing.T) {
	b := newBroker(t)
	for i := 1; i <= 120; i++ {
		b.add("sports", fmt.Sprintf("message %d", i))
	}
	sub := NewSubscriber(b.URL(), "sports", 50)
	msgs, err := sub.CatchUp(context.Background())
	if err != nil {
		t.Fatalf("CatchUp returned an error: %v", err)
	}
	wantIDs(t, "CatchUp", msgs, 1, 120)
	if got := sub.LastSeenID(); got != 120 {
		t.Errorf("after CatchUp LastSeenID should be 120, got %d", got)
	}
	if got := sub.Lag(); got != 0 {
		t.Errorf("after CatchUp Lag should be 0, got %d", got)
	}
	n := len(b.fetches())
	if n < 3 || n > 4 {
		t.Errorf("CatchUp over 120 messages with limit 50 should take 3 or 4 fetches, took %d", n)
	}

	msgs, err = sub.CatchUp(context.Background())
	if err != nil {
		t.Fatalf("second CatchUp returned an error: %v", err)
	}
	if len(msgs) != 0 {
		t.Errorf("a CatchUp with nothing new must return no messages, got ids %v", ids(msgs))
	}
}

func TestPollErrors(t *testing.T) {
	b := newBroker(t)
	for i := 1; i <= 3; i++ {
		b.add("sports", fmt.Sprintf("message %d", i))
	}
	sub := NewSubscriber(b.URL(), "sports", 50)
	ctx := context.Background()
	if _, err := sub.Poll(ctx); err != nil {
		t.Fatalf("Poll returned an error: %v", err)
	}
	b.add("sports", "message 4")

	b.mu.Lock()
	b.failStatus = http.StatusInternalServerError
	b.mu.Unlock()
	msgs, err := sub.Poll(ctx)
	if err == nil {
		t.Error("Poll must return an error when the server answers HTTP 500")
	}
	if len(msgs) != 0 {
		t.Errorf("a failed poll must not return messages, got ids %v", ids(msgs))
	}
	if got := sub.LastSeenID(); got != 3 {
		t.Errorf("a failed poll must not move LastSeenID, got %d", got)
	}

	b.mu.Lock()
	b.failStatus = 0
	b.garbage = true
	b.mu.Unlock()
	if _, err := sub.Poll(ctx); err == nil {
		t.Error("Poll must return an error when the response body is not JSON")
	}
	if got := sub.LastSeenID(); got != 3 {
		t.Errorf("a poll that could not be decoded must not move LastSeenID, got %d", got)
	}

	b.mu.Lock()
	b.garbage = false
	b.mu.Unlock()
	msgs, err = sub.Poll(ctx)
	if err != nil {
		t.Fatalf("Poll after the server recovered returned an error: %v", err)
	}
	wantIDs(t, "poll after recovery", msgs, 4, 4)

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := sub.Poll(cancelled); err == nil {
		t.Error("Poll with a cancelled context must return an error")
	}
}

func TestRun(t *testing.T) {
	b := newBroker(t)
	for i := 1; i <= 5; i++ {
		b.add("sports", fmt.Sprintf("message %d", i))
	}
	sub := NewSubscriber(b.URL(), "sports", 2)

	var mu sync.Mutex
	var got []int64
	seen := make(chan int64, 100)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		sub.Run(ctx, 10*time.Millisecond, func(m Message) {
			mu.Lock()
			got = append(got, m.ID)
			mu.Unlock()
			seen <- m.ID
		})
		close(done)
	}()

	waitFor := func(id int64) {
		t.Helper()
		deadline := time.After(5 * time.Second)
		for {
			select {
			case n := <-seen:
				if n == id {
					return
				}
			case <-deadline:
				t.Fatalf("timed out waiting for Run to deliver message %d", id)
			}
		}
	}
	waitFor(5)
	for i := 6; i <= 10; i++ {
		b.add("sports", fmt.Sprintf("message %d", i))
	}
	waitFor(10)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return within 2s of its context being cancelled")
	}

	mu.Lock()
	defer mu.Unlock()
	if len(got) != 10 {
		t.Fatalf("Run should deliver each of the 10 messages exactly once, delivered %d: %v", len(got), got)
	}
	for i, id := range got {
		if id != int64(i+1) {
			t.Fatalf("Run must deliver messages in id order with no repeats, got %v", got)
		}
	}
	if sub.LastSeenID() != 10 {
		t.Errorf("after Run LastSeenID should be 10, got %d", sub.LastSeenID())
	}
}
