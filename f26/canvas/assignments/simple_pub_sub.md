title: Simple Pub/Sub
points: 20
assignment_group: Assignments
submission_types: online_text_entry
published: true

**Topic:** Week 6: Messages: Pub/Sub

**Weight:** Take-Home Lab (20 points)

**Assigned Reading:** M. Kleppmann and C. Riccomini, *Designing Data-Intensive Applications*, 2nd ed., Ch. 12 "Stream Processing", section [Transmitting Event Streams](https://learning.oreilly.com/library/view/designing-data-intensive-applications/9781098119058/ch12.html#sec_stream_transmit) through the end of "Replaying old messages"

**Due:** Tuesday, October 13, 2026 at 1:00 PM

**Questions and issues:** post to [Discussion: Simple Pub/Sub](https://sjsu.instructure.com/courses/1632479/discussion_topics/5948341)

---

## 1. Objective

Given the skeleton of a pub/sub server, finish its two endpoints, then write a client that reports on the last message ID.

The server is a tiny message broker of the log-based kind: every message published to a topic is appended to a durable table and gets an id from a single increasing sequence. A consumer never asks the broker to *remember* anything about it. It keeps one number of its own, the id of the last message it processed, and asks for whatever came after. That number is the consumer's **offset**, and it is what lets a subscriber crash, restart, and pick up exactly where it left off, or be rewound to zero to replay the whole topic.

In this lab you write both sides of that protocol: the two HTTP handlers of the server, and a Go subscriber package plus a small program that uses it to follow a topic and announce, whenever asked:

```
This is the last thing I saw on topic 'sports': Message ID #42
```

Three things to watch for as you build it:

- the cursor only moves when a message has actually been handed to the caller, so a failed fetch costs nothing but a retry
- the broker tells you the newest id on the topic with every reply, which is how a subscriber knows how far behind it is
- a topic name is user input and goes into a URL, so it has to be escaped on the way out and decoded on the way in

> 📖 **Reading:** "Messaging systems" and "Direct messaging from producers to consumers" describe the pull model you are implementing and why polling a database is the naive version of it; "Partitioned logs" and "Consumer offsets" explain why a monotonic message id per topic is all a consumer needs to keep; "Replaying old messages" is what resetting that id to zero gets you.

---

## 2. The Server

Two endpoints, JSON in and out. This is the contract both your handlers and your client are held to.

### `POST /publish`

Appends a message to a topic.

```json
{
  "topic": "sports",
  "payload": "Team A defeated Team B 3-2 in overtime."
}
```

Response, HTTP 201 Created:

```json
{
  "message_id": 43,
  "topic": "sports",
  "status": "published"
}
```

A body that does not decode, or a missing `topic` or `payload`, is a 400 and nothing is stored. Any method other than POST is a 405.

### `GET /fetch`

Returns the messages on a topic with ids after the subscriber's last seen id.

| query parameter | type | meaning |
|---|---|---|
| `topic` | string, required | the topic name |
| `last_seen_id` | int64, optional, default 0 | the highest message id the subscriber has processed |
| `limit` | int, optional, default 50 | maximum messages to return; values outside 1 to 500 fall back to 50 |

Response, HTTP 200 OK, messages in ascending id order:

```json
{
  "topic": "sports",
  "last_seen_id": 42,
  "latest_message_id": 45,
  "count": 3,
  "messages": [
    { "id": 43, "topic": "sports", "payload": "Team A defeated Team B 3-2 in overtime.", "created_at": "2026-09-29T11:25:00Z" },
    { "id": 44, "topic": "sports", "payload": "Player X scored 25 points.", "created_at": "2026-09-29T11:26:00Z" },
    { "id": 45, "topic": "sports", "payload": "Championship match scheduled for Sunday.", "created_at": "2026-09-29T11:27:00Z" }
  ]
}
```

`last_seen_id` echoes what the caller sent. `latest_message_id` is the highest id on the topic right now, whether or not it is in this reply, and 0 for a topic with no messages. A missing `topic`, or a `last_seen_id` that is negative or not a number, is a 400. Any method other than GET is a 405. When nothing is new, `count` is 0 and `messages` is an empty array, never `null`.

### Finishing it

Create a `pubsub-server` directory in your repo, next to (not inside) the `pubsub` directory you will create in Section 3, save the skeleton below as `pubsub-server/main.go`, and set up its module:

```bash
cd pubsub-server
go mod init pubsubserver
go get modernc.org/sqlite@v1.35.0
```

The skeleton opens the SQLite database, creates the `messages` table, wires the two routes, and shuts down cleanly. The two handlers are yours: replace each `TODO` list with the code it describes, and keep every name in the skeleton, because the hidden tests construct a `PubSubServer` with `NewPubSubServer` and call `handlePublish` and `handleFetch` directly.

The skeleton compiles, but it is not bug-free: some of what is handed to you does not match the contract above. Finding and fixing those bugs is part of the assignment, and the hidden tests will not pass until you do.

Ids come from the table's one `AUTOINCREMENT` column, which every topic shares, so ids on a single topic are increasing but not consecutive when other topics are busy. Do not assume that id `n+1` follows id `n`. The id a new row was given comes back from `sql.Result`'s `LastInsertId`; the highest id on a topic is `COALESCE(MAX(id), 0)` so that a topic with no rows gives 0 instead of `NULL`. Bind every value with `?` placeholders, never by pasting it into the SQL string.

Run it and try it from another terminal:

```bash
go run . -port 8080 -db pubsub.db
```

```bash
curl -s -X POST localhost:8080/publish -H 'Content-Type: application/json' \
  -d '{"topic": "sports", "payload": "Team A defeated Team B 3-2 in overtime."}'
curl -s 'localhost:8080/fetch?topic=sports&last_seen_id=0&limit=50'
```

The messages are in `pubsub.db`, so they survive a restart of the server. Delete the file to start over.

```go
// Command pubsub-server is a small HTTP pub/sub broker backed by SQLite.
//
//	POST /publish  {"topic": "sports", "payload": "..."}  -> 201 {"message_id": 43, "topic": "sports", "status": "published"}
//	GET  /fetch?topic=sports&last_seen_id=42&limit=50     -> 200 {"topic", "last_seen_id", "latest_message_id", "count", "messages": [...]}
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	// add "encoding/json" and "strconv" as you need them for the handlers

	_ "modernc.org/sqlite"
)

// Message is a single published payload stored in the database.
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

// PublishResponse confirms that a message was stored and reports its id.
type PublishResponse struct {
	MessageID int64  `json:"message_id`
	Topic     string `json:"topic"`
	Status    string `json:"status"`
}

// FetchResponse carries the messages published after the subscriber's last seen id.
type FetchResponse struct {
	Topic           string    `json:"topic"`
	LastSeenID      int64     `json:"last_seen_id"`
	LatestMessageID int64     `json:"latest_message_id"`
	Count           int       `json:"count"`
	Messages        []Message `json:"messages"`
}

// PubSubServer serves the two endpoints on top of one SQLite table.
type PubSubServer struct {
	db *sql.DB
}

// NewPubSubServer opens (or creates) the database and its schema.
func NewPubSubServer(dbPath string) (*PubSubServer, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	if _, err := db.Exec("PRAGMA journal_mode=WAL;"); err != nil {
		return nil, fmt.Errorf("failed to set WAL mode: %w", err)
	}
	schema := `
	CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		topic TEXT NOT NULL,
		payload TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_topic_id ON messages(topic, id);
	`
	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}
	return &PubSubServer{db: db}, nil
}

// handlePublish appends a message to a topic and returns the id it was assigned.
func (s *PubSubServer) handlePublish(w http.ResponseWriter, r *http.Request) {
	// TODO: Reject any method other than POST with 405 Method Not Allowed.
	// TODO: Decode the JSON body into a PublishRequest; a body that does not
	//       decode, or an empty topic or payload, is 400 Bad Request.
	// TODO: INSERT the message with time.Now().UTC() as created_at and take
	//       the id the database assigned from the result.
	// TODO: Reply 201 Created with a JSON PublishResponse; status is "published".
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

// handleFetch returns up to limit messages on a topic with ids greater than last_seen_id.
func (s *PubSubServer) handleFetch(w http.ResponseWriter, r *http.Request) {
	// TODO: Reject any method other than GET with 405 Method Not Allowed.
	// TODO: Read topic (required, else 400), last_seen_id (optional, default 0,
	//       a value that does not parse or is negative is 400), and limit
	//       (optional, default 50; anything outside 1 to 500 falls back to 50).
	// TODO: SELECT the messages on the topic with id > last_seen_id in ascending
	//       id order, at most limit of them.
	// TODO: Look up the highest id on the topic (0 if there is none).
	// TODO: Reply 200 OK with a JSON FetchResponse. Messages must be an empty
	//       array, not null, when there is nothing new.
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func main() {
	port := flag.Int("port", 8080, "HTTP server listening port")
	dbPath := flag.String("db", "pubsub.db", "path to the SQLite database file")
	flag.Parse()

	server, err := NewPubSubServer(*dbPath)
	if err != nil {
		log.Fatalf("Server startup failed: %v", err)
	}
	defer server.db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/publish", server.handlePublish)
	mux.HandleFunc("/fetch", server.handleFetch)
	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%d", *port),
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	go func() {
		log.Printf("[PubSub Server] Running on http://localhost:%d (DB: %s)", *port, *dbPath)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	log.Println("[PubSub Server] Shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Fatalf("Graceful shutdown failed: %v", err)
	}
	log.Println("[PubSub Server] Shutdown complete.")
}
```

---

## 3. The Subscriber

Create a `pubsub` directory in your repo, run `go mod init pubsub` in it, and save the skeleton below as `pubsub/subscriber.go`. Implement every function marked `TODO`; keep the exported names, signatures, and struct fields exactly as given, because the hidden tests call them.

Like the server skeleton, this one compiles but is not bug-free: some of what is handed to you does not match the contract in Section 2, and finding and fixing those bugs is part of the assignment.

What each piece has to do:

| function | behavior |
|---|---|
| `Publish` | POSTs a JSON `PublishRequest` to `/publish` and returns the `message_id` from the reply. Any status other than 201 Created, or a body that does not decode, is an error. |
| `NewSubscriber` | a subscriber that has seen nothing: `LastSeenID()` is 0, `Lag()` is 0. A `limit` of 0 or less becomes `DefaultLimit` (50). Give `Client` a timeout so a hung server cannot hang the subscriber. |
| `Poll` | one `GET /fetch` with `topic`, `last_seen_id`, and `limit` as query parameters. Returns the batch in the order the server sent it and moves the cursor to the last id in the batch. Records `latest_message_id`. A non-200 status, a body that does not decode, or a cancelled context is an error, and **the cursor does not move on an error**. An empty batch is not an error. |
| `LastSeenID` | the cursor: the id of the last message `Poll` returned, or 0. |
| `Lag` | `latest_message_id` from the most recent successful poll minus the cursor, never negative; 0 before the first poll. |
| `Report` | exactly `This is the last thing I saw on topic 'sports': Message ID #42` for topic `sports` and cursor 42, with no trailing newline. |
| `CatchUp` | polls until a poll comes back empty or `Lag()` is 0, and returns everything it fetched in order. 120 messages with a limit of 50 takes three fetches, or four if you only stop on an empty batch; either is fine. |
| `Run` | polls right away, then once per `interval`, until `ctx` is done, calling `handle` for every new message in id order. Each message is handed to `handle` exactly once. A poll error is logged and retried at the next tick, not fatal. Returns promptly once the context is cancelled. |

Query-escape the topic. The tests subscribe to `world news` and `q&a`; a topic pasted raw into the URL either loses its space or splits the query string at the `&`.

```go
package pubsub

import (
	"context"
	"net/http"
	"time"
	// add "bytes", "encoding/json", "fmt", "io", "log", "net/url", and
	// "strconv" as you need them for your implementation
)

// Message is one element of the messages array in a fetch response.
type Message struct {
	ID        int64     `json:"id"`
	Topic     string    `json:"topic"`
	Payload   string    `json:"payload"`
	CreatedAt time.Time `json:"createdAt"`
}

// PublishRequest is the body of POST /publish.
type PublishRequest struct {
	Topic   string `json:"topic"`
	Payload string `json:"payload"`
}

// PublishResponse is the body the server returns for POST /publish.
type PublishResponse struct {
	MessageID int64  `json:"messageId"`
	Topic     string `json:"topic"`
	Status    string `json:"status"`
}

// FetchResponse is the body the server returns for GET /fetch.
type FetchResponse struct {
	Topic           string    `json:"topic"`
	LastSeenID      int64     `json:"lastSeenId"`
	LatestMessageID int64     `json:"latestMessageId"`
	Count           int       `json:"count"`
	Messages        []Message `json:"messages"`
}

// DefaultLimit is the batch size a Subscriber asks for when none is given.
const DefaultLimit = 50

// Publish appends payload to topic on the server at serverURL and returns
// the message id the server assigned. Any response other than 201 Created
// is an error.
func Publish(ctx context.Context, serverURL, topic, payload string) (int64, error) {
	// TODO: POST a JSON PublishRequest to serverURL + "/publish".
	// TODO: Decode the PublishResponse and return its message id.
	return 0, nil
}

// Subscriber polls one topic and remembers the id of the last message it
// returned to its caller. That id is the only state a subscriber keeps.
type Subscriber struct {
	ServerURL string
	Topic     string
	Limit     int
	Client    *http.Client

	lastSeenID int64
	latestID   int64 // latest_message_id from the most recent successful poll
}

// NewSubscriber returns a subscriber for topic that has seen nothing yet and
// asks for at most limit messages per poll. A limit of 0 or less means
// DefaultLimit.
func NewSubscriber(serverURL, topic string, limit int) *Subscriber {
	// TODO: Build the subscriber with an http.Client that has a timeout.
	return nil
}

// LastSeenID returns the id of the last message the subscriber has processed,
// or 0 if it has not processed any.
func (s *Subscriber) LastSeenID() int64 {
	return 0
}

// Lag returns how many messages the server had published to the topic beyond
// the last seen id as of the most recent successful poll, or 0 before any poll.
func (s *Subscriber) Lag() int64 {
	return 0
}

// Report describes the subscriber's position on its topic, for example
// "This is the last thing I saw on topic 'sports': Message ID #42".
func (s *Subscriber) Report() string {
	return ""
}

// Poll fetches one batch of messages published after the last seen id, in id
// order, and advances the last seen id to the last message returned. On error
// the last seen id does not change.
func (s *Subscriber) Poll(ctx context.Context) ([]Message, error) {
	// TODO: GET serverURL + "/fetch" with topic, last_seen_id, and limit as
	//       query parameters. Remember that a topic can contain spaces or '&'.
	// TODO: Any response other than 200 OK, or a body that does not decode,
	//       is an error that leaves the cursor where it was.
	// TODO: Record latest_message_id, advance the cursor past each message,
	//       and return the batch.
	return nil, nil
}

// CatchUp polls until the subscriber has seen everything the server has for
// the topic, returning every message it fetched in id order.
func (s *Subscriber) CatchUp(ctx context.Context) ([]Message, error) {
	// TODO: Poll repeatedly until a poll comes back empty or Lag() is 0.
	return nil, nil
}

// Run polls immediately and then once every interval, calling handle for each
// new message in id order, until ctx is done. A failed poll is logged and
// retried at the next tick.
func (s *Subscriber) Run(ctx context.Context, interval time.Duration, handle func(Message)) {
	// TODO: Loop on a time.Ticker; return as soon as ctx is done.
}
```

### The program

Write `pubsub/cmd/subscribe/main.go`, a `package main` that uses your package to follow a topic against your server:

```
go run ./cmd/subscribe -server http://localhost:8080 -topic sports -interval 2s
```

It prints `Report()` when it starts, prints each message as it arrives, and prints `Report()` again when you stop it with Ctrl-C. Run it in one terminal while you publish with `curl` in another, then stop it, publish a few more messages, and start it again: it starts from id 0 and replays the topic, because the offset lives in the process. Where would you put the offset so a restart picks up where it left off, and what would you have to decide about messages that were fetched but never handled? The program is not autograded, but it is how you check your package and your server against each other rather than against the tests' fakes.

---

## 4. Verification and Submission

Your Go code must compile cleanly and will be graded against a hidden unit test suite. The tests are not published, but every failure shows the `go test` output and a hint. The server tests build a `PubSubServer` on a scratch database file and drive your two handlers through an in-process `httptest` server; the subscriber tests use an in-process fake broker that speaks the same contract, so a bug in one side cannot fail the tests for the other.

**How the autograder runs your code.** It checks out your repository at the commit you submit, then:

- copies its own `subscriber_test.go` into `pubsub/` (replacing any file with that name), deletes any other `*_test.go` files there, and compiles `pubsub/` as a standalone module without network access. So `pubsub/` must contain only `package pubsub` source files, and they may import only the standard library. Subdirectories such as `cmd/subscribe` are fine; the grader does not build them.
- copies its own `server_test.go`, `go.mod`, and `go.sum` into `pubsub-server/` (replacing yours), deletes any other `*_test.go` files there, and compiles it with `modernc.org/sqlite` v1.35.0 under Go 1.22. So `pubsub-server/` must contain only `package main` source files that use nothing newer than Go 1.22 and no module other than the standard library and `modernc.org/sqlite`.
- keep your own tests in files with other names or in another directory; the grader does not run them.
- the grader stops at the first failing test and reports which one failed with a hint. The tests run in the order of the rubric below: the server first, then the subscriber from constructing one to `Run`.

To submit: commit `pubsub-server/main.go`, `pubsub/subscriber.go`, and `pubsub/cmd/subscribe/main.go` to your repo, push, and enter the git commit hash of your submission in the text box for this assignment. Do not commit `pubsub.db`.

### Grading Rubric (20 Points Total)

- **Publish Endpoint (3 Points):** `POST /publish` stores the message, answers 201 with the id from the shared sequence, the topic, and `published`; a body that does not decode or an empty topic or payload is a 400 and stores nothing; any other method is a 405.
- **Fetch Endpoint (5 Points):** `GET /fetch` returns the messages after `last_seen_id` in id order, honors `limit` with the default and the 1 to 500 fallback, reports `latest_message_id` for the whole topic, keeps topics apart, encodes an empty batch as `[]`, and answers 400 for a missing topic or a bad `last_seen_id` and 405 for any method but GET.
- **Publishing Client (2 Points):** `Publish` POSTs the topic and payload as JSON to `/publish`, returns the server's `message_id`, and returns an error for any status other than 201.
- **Polling with a Cursor (4 Points):** `Poll` sends `topic`, `last_seen_id`, and `limit`, returns each batch in order, advances `LastSeenID` to the last id returned, leaves it alone on an empty batch, and escapes the topic so `world news` and `q&a` work.
- **Limits, Lag, and Catching Up (3 Points):** with 120 messages and a limit of 50, three polls return ids 1 to 50, 51 to 100, and 101 to 120 with `Lag` of 70, 20, and 0; `CatchUp` fetches all 120 in at most four requests.
- **Reporting and Errors (1 Point):** `Report` produces the exact sentence; an HTTP 500, a body that is not JSON, or a cancelled context makes `Poll` return an error without moving the cursor.
- **Running (2 Points):** `Run` delivers every message exactly once in id order, picks up messages published while it is running, and returns once its context is cancelled.
