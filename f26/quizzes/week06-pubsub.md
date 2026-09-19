Quiz Title: Pub/Sub Quiz
Quiz description: This is a graded quiz that must be done on your own. You are allowed to use the book from class, but no online resources, no notes from others, and no answers from others.

shuffle answers: true

GROUP
points per question: 10
pick: 10

1. What does a publish/subscribe messaging system add over a Unix pipe or a TCP connection?
a) It encrypts every message in transit, so a sender and recipient need no shared secret
b) It guarantees exactly-once delivery, so a recipient never sees the same message twice
*c) It lets many producers send to one topic and many consumers receive from that topic
d) It removes the need for a network, so a sender and recipient can share memory directly

2. What is an event, in the book's stream processing terminology?
*a) A small, self-contained, immutable object recording something that happened at a point in time
b) A mutable row in a database table that a producer updates in place whenever its state changes
c) A request from a consumer asking a producer to resend the records it has not yet received
d) A pointer into a shared file that tells a consumer where the next unread record begins

3. Why does the book say polling a database for new events works poorly as delays shrink?
a) Databases lock the table during each poll, so frequent polls block the producer's writes
b) Each poll returns the full history, so the cost of a poll grows with the size of the table
c) Databases cannot order events reliably, so a poller may skip records written concurrently
*d) The more often you poll, the fewer polls return new events, so the overhead rises

4. Which two questions does the book use to tell messaging systems apart?
a) How messages are encoded on the wire, and whether the system exposes a query language
*b) What happens when producers outrun consumers, and whether crashes lose messages
c) How many topics a producer may write to, and whether consumers must always be online
d) Whether the system requires a broker, and how it authenticates producers and consumers

5. When producers send faster than consumers can process, what options does a system have?
a) Compress messages, split them into shards, or reject any producer that sends too quickly
b) Replicate messages, archive them to object storage, or route them to a dead letter queue
c) Batch messages, rewrite the consumer as a thread pool, or add a second broker node
*d) Drop messages, buffer them in a queue, or apply backpressure to block the producer

6. What does the book say you gain if your application can afford to lose some messages?
*a) Higher throughput and lower latency on the same hardware, since durability has a cost
b) Simpler consumer code, since acknowledgments and redelivery are no longer required
c) Stronger ordering, since the broker can skip any message that would arrive out of order
d) Smaller messages, since sequence numbers and checksums can be left out of each one

7. Why does the book treat a lost sensor reading differently from a lost event that is being counted?
a) Sensor readings are small and cheap to resend, while counted events are too large to resend
b) Sensor readings are timestamped, so gaps are visible, while counted events carry no timestamps
*c) A newer reading soon replaces a missing one, while every lost event makes a counter wrong
d) Readings go to a single subscriber, while counted events fan out to many that must agree

8. What do direct producer-to-consumer systems such as UDP multicast and ZeroMQ generally assume?
a) That a broker will eventually receive a copy of every message for durable long-term storage
*b) That producers and consumers are constantly online, so application code must handle loss
c) That consumers acknowledge each message, so the producer can delete its copy afterward
d) That messages are idempotent, so a duplicate delivery never changes the consumer's result

9. What does the book say a message broker essentially is?
*a) A kind of database optimized for message streams, with producers and consumers as clients
b) A stateless router that forwards each message to consumers without storing it anywhere
c) A distributed filesystem in which each topic is stored as a directory of immutable files
d) A load balancer that spreads RPC requests from producers evenly across the consumers

10. Which difference between message brokers and databases does the book point out?
a) Brokers keep every message forever by default, so they need far more disk than a database does
b) Brokers support richer secondary indexes, so clients can query message history flexibly
c) Brokers return point-in-time snapshots, so clients never learn when new data arrives
*d) Some brokers delete a message once delivered, so they are unsuitable for long-term storage

11. How do the load balancing and fan-out patterns differ for multiple consumers of a topic?
a) Load balancing keeps messages strictly in order, while fan-out delivers them in arbitrary order
*b) Load balancing delivers each message to one consumer, while fan-out delivers it to all
c) Load balancing requires a broker, while fan-out works only with direct messaging
d) Load balancing stores messages on disk, while fan-out keeps them only in memory

12. How do Kafka consumer groups combine load balancing with fan-out?
a) Each group receives a copy of every message, and each consumer in a group gets every copy
b) Each consumer picks the groups it belongs to, and the broker copies messages between them
*c) Each message goes to one consumer within a group, and every subscribed group receives it
d) Each group is assigned a single consumer, and additional consumers wait as hot standbys

13. What does a broker assume when a client's connection closes without acknowledging a message?
*a) That the message was not processed, so the broker redelivers it to another consumer
b) That the client processed it successfully, so the broker deletes the message from the queue
c) That the client is merely slow, so the broker waits until the client reconnects to ask
d) That the message was malformed, so the broker moves it directly to a dead letter queue

14. What does the book conclude about combining load balancing with redelivery?
a) It doubles delivery latency, since each message must be acknowledged by two consumers
b) It prevents fan-out, since a redelivered message can no longer reach every subscriber
*c) It inevitably reorders messages, even in brokers that otherwise try to preserve order
d) It requires a dead letter queue, since redelivered messages are never acknowledged

15. What problem does a dead letter queue solve?
a) A consumer that falls behind loses messages when the broker deletes old log segments
b) A producer that sends faster than consumers can process fills the broker's memory
c) A broker that crashes loses messages that were buffered only in memory before delivery
*d) A message that crashes every consumer is redelivered forever and can block the stream

16. Why does the book call receiving a message from an AMQP/JMS-style broker "destructive"?
a) Because the broker overwrites the message with the consumer's result once it is processed
*b) Because acknowledging the message deletes it, so the same consumer cannot be run again
c) Because the consumer must decode the message in place, altering the broker's stored bytes
d) Because the broker closes the topic once every buffered message has been consumed

17. How do a producer and a consumer interact with a log-based message broker?
a) The producer inserts into an indexed table, and the consumer queries it by timestamp
b) The producer opens a TCP connection to each consumer and streams messages directly
*c) The producer appends to the end of the log, and the consumer reads it sequentially
d) The producer writes to a queue, and the broker deletes each message on delivery

18. What ordering guarantee does a sharded log-based broker provide?
*a) Messages are totally ordered within a partition, with no guarantee across partitions
b) Messages are totally ordered across the whole topic, regardless of the partition
c) Messages are ordered by their embedded timestamps, so out-of-order sends are corrected
d) Messages carry no ordering at all, and consumers must sort them by sequence number

19. What limits how many consumers can share the work of consuming a topic in a log-based broker?
a) The number of producers, since each consumer is paired with exactly one producer
*b) The number of partitions, since all messages in one partition go to the same consumer
c) The size of the broker's memory, since each consumer needs a dedicated buffer of its own
d) The rate of acknowledgments the broker can track for the whole consumer group

20. When does the book say a JMS/AMQP-style broker is preferable to a log-based one?
a) When throughput is very high, each message is cheap to process, and ordering must be preserved
b) When consumers need to replay old messages many times while experimenting with code
c) When every message must be retained for days so that new consumers can read history
*d) When messages are costly to process, per-message parallelism matters, and order does not

21. How can an application keep all events for one user in order on a sharded log?
*a) By choosing the shard from the user ID, so all of that user's events land in one partition
b) By giving each user a dedicated topic, so no other user's events can interleave with theirs
c) By having the consumer sort each batch by timestamp before processing any event in it
d) By sending each user's events through a single producer, which serializes them in order

22. What can happen when a consumer in a log-based broker fails and another takes over its shards?
a) The new consumer skips every message the failed one had received but not yet processed
b) The broker discards the unprocessed messages, since no acknowledgment was ever recorded
*c) Messages processed after the last recorded offset are processed a second time
d) The new consumer starts at the head of the log, missing everything that came before

23. What happens to other consumers when one consumer of a log-based broker falls far behind?
a) They slow down, since the broker must keep the lagging consumer's messages in memory
b) They stall, since the broker cannot delete a log segment until every consumer has read it
c) They lose messages, since the broker drops old segments to make room for the backlog
*d) Nothing, since only the lagging consumer is affected and it costs the broker no memory

24. Why is replaying old messages easy with a log-based broker but not with a traditional one?
a) The log stores a compressed copy of each message that traditional brokers do not keep
*b) Consuming is a read-only operation, and the offset is under the consumer's own control
c) The log keeps a second queue per consumer that holds every acknowledged message
d) Consumers of a log receive a snapshot of the topic that they can reread from memory

END_GROUP
