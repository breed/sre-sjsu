---
quiz: 4
---

1. (50 points) 50 points minimum. (You don't need to do anything for this question.)

2. (25 points) Write a Go program that reads a `/fetch` reply from standard input and prints the topic and the latest message id. Write the whole program: the package, the imports, the struct the reply is decoded into, and `main`. Only the two fields you print need to be in the struct.

   Example: (The normal text is what the user types, the *italics* is what the program outputs.) The file `reply.json` contains:

   ```json
   {"topic": "sports", "last_seen_id": 42,
    "latest_message_id": 45, "count": 0, "messages": []}
   ```

   ```io
   go run latest.go < reply.json
   _sports is at message 45_
   ```

\newpage

3. (25 points) Implement `CatchUp` for the `Subscriber` from the lab. You can use these two methods, which already work:

   - `s.Poll(ctx)` fetches one batch of messages after the cursor, in id order, advances the cursor past them, and returns the batch. It returns an empty batch when there is nothing new, and an error if the server could not be reached.
   - `s.Lag()` returns how many messages the server had beyond the cursor as of the last successful poll.

   `CatchUp` keeps polling until the subscriber has seen everything on the topic and returns every message it fetched, in order. If a poll fails, stop and return the error.

   Example: with 120 messages on the topic and a limit of 50 per poll, `CatchUp` calls `Poll` three times and returns all 120 messages.

   ```go
   func (s *Subscriber) CatchUp(ctx context.Context) ([]Message, error) {
   ```
