Quiz Title: Managing Critical State Quiz
Quiz description: This is a graded quiz that must be done on your own. You are allowed to use the book from class, but no online resources, no notes from others, and no answers from others.

shuffle answers: true

GROUP
points per question: 10
pick: 10

2. What mechanism do most BASE datastores rely on, and how do they usually resolve conflicts?
*a) Multimaster replication, with a rule such as "latest timestamp wins" deciding between writes
b) Single-leader replication, with the leader rejecting any write that conflicts with an earlier one
c) Synchronous replication to every node, with a two-phase commit deciding which write is applied
d) Majority quorums, with any two overlapping majorities guaranteeing a single winning write

3. In the split-brain case study, why does the book call the STONITH-plus-heartbeat approach conceptually unsound?
a) Because STONITH commands are sent unencrypted, so an attacker can shut down either file server
b) Because a shot follower cannot rejoin, so every network blip permanently halves the capacity
c) Because heartbeats consume too much bandwidth, so under load they arrive late and trigger a failover
*d) Because it solves leader election with timeouts, and consensus cannot be solved by heartbeats

4. Which failure model does the book say is much more useful for real systems, and why?
a) Crash-fail, because it lets the group drop a failed node immediately and elect a replacement
*b) Crash-recover, because most real problems are transient, such as a restart or a slow network
c) Synchronous, because dedicated hardware gives messages specific timing guarantees to rely on
d) Byzantine, because bugs and malicious processes are the most common failures in production

5. The FLP result says no asynchronous consensus algorithm can guarantee progress on an unreliable network. How do practical systems cope?
*a) By keeping enough healthy replicas and connectivity, and using backoffs with randomized delays
b) By letting any node declare itself the leader after a fixed timeout so that proposals can continue
c) By switching to synchronous consensus, which bounds message delays with dedicated hardware
d) By allowing a minority of replicas to commit values whenever the majority is unreachable

6. In Paxos, why does requiring a majority to commit prevent two different values from being committed for the same proposal?
a) Because acceptors broadcast every value they accept, so conflicting proposers back off
b) Because sequence numbers are assigned by a single clock, so no two proposals collide
c) Because the proposer with the highest hostname always wins, so only one value is ever sent
*d) Because any two majorities overlap in at least one node, which cannot accept both values

7. Why must a Paxos acceptor write to a journal on persistent storage whenever it agrees to accept a proposal?
a) So that proposers can read the journal to learn which sequence numbers are still unused
*b) So that the acceptor still honors its promises after a crash and restart
c) So that a new group member can copy the journal instead of replaying every proposal
d) So that the acceptor can serve strongly consistent reads without contacting the leader

8. Why does the book say that Paxos on its own "isn't that useful"?
a) It cannot tolerate any node failure, so it must be wrapped in a crash-recover layer first
b) It needs a stable leader, so it stalls until a separate election service chooses one
*c) It only lets you agree on a value and proposal number once, so it maps poorly to real tasks
d) It requires Byzantine fault tolerance, so it needs 3f + 1 replicas for any deployment

9. What is a replicated state machine (RSM)?
*a) A system that executes the same set of operations, in the same order, on several processes
b) A system in which one process executes operations and streams its resulting state to the others
c) A system in which each process executes the operations it receives, then votes on the result
d) A system that partitions its operations across processes so that each one handles a subset

10. In a service built on leader election, why is the consensus system's throughput usually not a major concern?
a) Because the leader caches every consensus decision, so followers rarely contact the group
b) Because leader election happens only once at startup, so the consensus group then sits idle forever
c) Because the workers coordinate among themselves, so the leader is only used for monitoring
*d) Because consensus is not in the critical path of the main work, unlike in a replicated datastore

11. Why does the book say to use renewable leases with timeouts instead of indefinite distributed locks?
a) Leases can be granted by a single coordinator, so they avoid the cost of a consensus operation
*b) Leases prevent a lock from being held forever by a process that has crashed
c) Leases let several workers share one input file, so the throughput of the system is higher
d) Leases are cheaper to store, so the lock service needs fewer replicas to stay available

12. What is atomic broadcast?
a) A primitive in which a message is delivered to exactly one of the subscribed participants
b) A primitive in which every message is retried until each participant acknowledges it twice
*c) A primitive in which messages are received reliably and in the same order by all participants
d) A primitive in which messages are delivered in timestamp order once all clocks are synchronized

13. What happens in Multi-Paxos when several processes act as proposers at the same time?
a) The proposals are merged into one batch, which raises throughput at the cost of ordering
b) Each proposal is accepted by a different subset of acceptors, producing divergent state
c) The proposal with the lowest sequence number wins, so older proposers starve newer ones
*d) Proposals can repeatedly interrupt each other so none is accepted, a livelock called dueling proposers

14. How does a stable leader in Multi-Paxos reduce the number of round trips needed to reach consensus?
*a) Once its view is established, the leader can skip Prepare/Promise and send Accept messages directly
b) The leader answers every proposal locally, so acceptors are contacted only after a failure
c) The leader batches all of the acceptors' replies into a single message, halving the network traffic
d) The leader holds a quorum lease, so it can commit proposals without contacting any acceptor

15. Why can Google's Photon system serve reads from any replica even though its state changes must be absolutely consistent?
a) Because the datastore is sharded, and each shard has only one replica that can serve it
b) Because writes are rare, so a replica can fall behind by at most a single operation
*c) Because stale data only causes extra work to be performed, not incorrect results
d) Because all clients are in one region, so every replica there shares the same clock

16. How do quorum leases allow strongly consistent local reads, and what do they cost?
a) A single leader replica serves all reads for the lease period, and writes must wait until the lease expires
*b) A quorum of replicas holds a read lease on some data, and writes to it must be acknowledged by all of them
c) Each client holds a lease on the data it reads, and writes by other clients are rejected until it ends
d) All replicas hold a permanent read lease, and every write must be applied by a two-phase commit

18. Why is the leader's outgoing network bandwidth a bottleneck in stable-leader protocols?
*a) The leader's Accept message carries all of a proposal's data, while other messages are just acknowledgments
b) The leader must forward every read request to a full quorum, while followers only serve their local state
c) The leader keeps a TCP connection open to every client, while followers only talk to the leader
d) The leader streams its whole log to each follower after every commit, while followers send nothing

19. If a small random disk write takes about 10 milliseconds, roughly what does the book say the consensus operation rate is limited to, assuming network round trips are negligible?
a) About 10 per second, since each operation needs a write on every replica in series
*b) About 100 per second, since each operation needs a synchronous log write before it can commit
c) About 1,000 per second, since the proposer's write fully overlaps with the acceptors' parallel writes
d) About 10,000 per second, since only the leader must write and it can write in batches

20. How many replicas does the book recommend for a consensus system that must stay available during maintenance, and why?
a) Three, since 2f + 1 replicas tolerate f failures, so one failure during maintenance is covered
b) Four, since an even number lets the leader break ties whenever half of the replicas become unavailable
*c) Five, since one replica may be down for maintenance and an unplanned failure can still be tolerated
d) Seven, since 3f + 1 replicas tolerate f Byzantine failures and two more cover maintenance

21. When does the book say it is probably not worth spreading a consensus system across a wider failure domain?
*a) When all of its clients run in the smaller domain, since they would be down too and generate no traffic
b) When the system is read-heavy, since the extra replicas would only add load to the leader process
c) When the system uses a stable leader, since the leader would then be far from most of the other acceptors
d) When the domain is a single rack, since a rack shares a power supply and cannot be split further

22. Why can adding a sixth replica to a five-replica Zookeeper or Chubby group reduce availability?
a) The sixth replica must become the leader, so the group is unavailable until it has caught up
b) A six-member group loses majority overlap, so two conflicting values can both be committed
c) The extra replica adds a round trip to every proposal, so the group times out more often
*d) A quorum grows from three to four, so only 33% of the replicas can be down instead of 40%

23. Under the hierarchical quorum approach, how is a quorum formed?
a) By a majority of all replicas, with each group's leader counted twice to break ties
*b) By a majority of groups, where each group counts if a majority of its members are available
c) By every group, where each group counts if at least one of its members is available to vote
d) By the group nearest the client, where all of that group's members must be available

24. Why should the number of leader changes (the term or view number) be monitored in a consensus system?
a) A rising view number means the log is being compacted, so replicas will need to resynchronize
b) A stable view number means the leader has stalled, since a healthy leader starts a new term per commit
*c) Rapid changes mean the leader is flapping, hurting performance, and a decrease signals a serious bug
d) A falling view number means the group has shrunk, so a replica should be added to restore quorum

END_GROUP
