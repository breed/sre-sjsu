// Command pubsub-server is a small HTTP pub/sub broker backed by SQLite.
//
//	POST /publish  {"topic": "sports", "payload": "..."}  -> 201 {"message_id": 43, "topic": "sports", "status": "published"}
//	GET  /fetch?topic=sports&last_seen_id=42&limit=50     -> 200 {"topic", "last_seen_id", "latest_message_id", "count", "messages": [...]}
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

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
	MessageID int64  `json:"message_id"`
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
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req PublishRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Topic == "" || req.Payload == "" {
		http.Error(w, "Invalid JSON payload: 'topic' and 'payload' are required", http.StatusBadRequest)
		return
	}
	now := time.Now().UTC()
	res, err := s.db.ExecContext(r.Context(),
		`INSERT INTO messages (topic, payload, created_at) VALUES (?, ?, ?)`, req.Topic, req.Payload, now)
	if err != nil {
		log.Printf("Error inserting message: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	msgID, err := res.LastInsertId()
	if err != nil {
		log.Printf("Error getting last insert ID: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(PublishResponse{MessageID: msgID, Topic: req.Topic, Status: "published"})
}

// handleFetch returns up to limit messages on a topic with ids greater than last_seen_id.
func (s *PubSubServer) handleFetch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	topic := r.URL.Query().Get("topic")
	if topic == "" {
		http.Error(w, "Missing required query parameter 'topic'", http.StatusBadRequest)
		return
	}
	var lastSeenID int64
	if str := r.URL.Query().Get("last_seen_id"); str != "" {
		parsed, err := strconv.ParseInt(str, 10, 64)
		if err != nil || parsed < 0 {
			http.Error(w, "Invalid 'last_seen_id' parameter", http.StatusBadRequest)
			return
		}
		lastSeenID = parsed
	}
	limit := 50
	if str := r.URL.Query().Get("limit"); str != "" {
		if parsed, err := strconv.Atoi(str); err == nil && parsed > 0 && parsed <= 500 {
			limit = parsed
		}
	}
	rows, err := s.db.QueryContext(r.Context(),
		`SELECT id, topic, payload, created_at FROM messages WHERE topic = ? AND id > ? ORDER BY id ASC LIMIT ?`,
		topic, lastSeenID, limit)
	if err != nil {
		log.Printf("Database fetch error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	messages := make([]Message, 0)
	for rows.Next() {
		var msg Message
		if err := rows.Scan(&msg.ID, &msg.Topic, &msg.Payload, &msg.CreatedAt); err != nil {
			log.Printf("Row scan error: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		messages = append(messages, msg)
	}
	var latestID int64
	_ = s.db.QueryRowContext(r.Context(), `SELECT COALESCE(MAX(id), 0) FROM messages WHERE topic = ?`, topic).Scan(&latestID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(FetchResponse{
		Topic:           topic,
		LastSeenID:      lastSeenID,
		LatestMessageID: latestID,
		Count:           len(messages),
		Messages:        messages,
	})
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
