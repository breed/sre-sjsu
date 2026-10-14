---
quiz: 4
---

1. (50 points) 50 points minimum. (You don't need to do anything for this question.)

2. (50 points) Write a Go program that reads JSON from stdin with the format of a `/fetch` reply.
It then prints the topic and the latest message id --- you don't need to worry about the other info.
Write the whole program: the package, the imports, the struct the reply is decoded into, and `main`.

   Example: (The normal text is what the user types, the *italics* is what the program outputs.) The file `reply.json` contains:

   ```json
   {"topic": "sports", "last_seen_id": 42,
    "latest_message_id": 45, "count": 0, "messages": []}
   ```

   ```io
   go run latest.go < reply.json
   _sports is at message 45_
   ```

