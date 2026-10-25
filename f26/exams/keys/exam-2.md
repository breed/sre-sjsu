# CMPE 189 Midterm 2 key

Q1 (50 points): minimum grade, no response needed.

Q2--Q27 are 2 points each. Grade each one 2 / 1 / 0:

- **2** --- every element under "needs" is there, in any wording
- **1** --- one of two required elements is missing, or the right idea stated so loosely that it could describe something else
- **0** --- wrong, blank, or a restatement of the question

Q28 is a 2-point bonus question with its own scoring rule, given on the exam; it can raise a
score above the maximum.

The key runs in exam order: two openers --- golden signals from week 1 (Q2) and a week 10
question (Q3) --- then week 7 (Q4--Q11), week 8 (Q12--Q14), week 9 (Q15--Q20), week 10
(Q21--Q25), two more week 8 questions (Q26--Q27), and the bonus (Q28).

## Openers

**Q2. two of the four golden signals**

Any two of: latency, traffic, errors, saturation.

needs: two of the four. One of the four is 1. Accept "utilization" for saturation,
"load"/"demand"/"QPS" for traffic, "failures" for errors, "response time" for latency. "CPU"
or "memory" alone is 0 --- those are things you measure, not signals.

**Q3. what triggers most incidents**

A push to production: a binary release or a configuration change.

needs: a change/push (binary or config). "Bugs" or "hardware failures" is 0.

## Week 7 --- addressing cascading failures

**Q4. N + 2 (calculate)**

14,000 / 4,000 = 3.5, so 4 clusters are needed to carry the peak; N + 2 = **6 clusters**.

needs: 6 with the work shown. Rounding 3.5 down and answering 5 is 1. Answering 4 (no
redundancy) is 0.

**Q5. full queue latency (calculate)**

The 18 queued requests are ahead of the new one and 16 threads retire 16 requests every 100 ms,
so the queue drains in two rounds (16, then 2) and the new request reaches a thread after about
200 ms, then spends 100 ms being processed: **about 300 ms**, two-thirds of it waiting in the
queue. Accept about 210 ms from averaging the wait as 18 / 16 x 100 ms = 112 ms plus 100 ms of
processing; either way the queue wait is the larger share.

needs: a total built from (queue depth / threads) x 100 ms of waiting plus 100 ms of processing
(200--300 ms) **and** that most of the time is queueing, not processing. The wait alone with no
explanation, or "100 ms" (processing only), is 1.

**Q6. cutting load below the old healthy level does not stop the crashes**

The crashed servers are not serving, so the load falls only on the survivors, each of which is
still getting more than it can handle; servers that restart come up slow with cold caches and
are immediately overloaded again. The capacity you need is a function of how many servers are
up, not of the load that was fine when all of them were.

needs: load concentrates on the fraction of servers that are healthy, so each is still over its
individual capacity. Cold caches / slow restart is acceptable as the second element but not
required. "It needs time to recover" alone is 1.

**Q7. a cascade trigger versus an ordinary failure**

Any concrete trigger: a planned drain of one cluster for maintenance that pushes its traffic onto
the others; a rollout that raises every task's memory footprint at once; a query of death that
crashes tasks one by one; months of organic traffic growth with no capacity added. It differs
from an ordinary failure because the system's own response --- load redistributed onto survivors,
retries, restarts with cold caches --- makes the failure spread and feed on itself, so it does not
stay contained and does not go away when the trigger is removed.

needs: one concrete trigger **and** the distinction that it sets off a self-amplifying/spreading
failure rather than one the system absorbs. A trigger with no distinction, or "it is bigger," is
1. "A server crashed" with nothing more is 0.

**Q8. client circuit breakers and server overload**

When the client's calls to a backend fail past a threshold (say half of them over ten seconds),
the breaker opens and the client fails its requests fast locally without sending them, so the
overloaded server stops receiving that client's load and retries and gets room to recover. After
a timeout the breaker goes half-open and lets a few trial requests through; if they succeed it
closes and traffic resumes, otherwise it opens again.

needs: the client stops sending (fails fast) once failures cross a threshold, which takes load
off the server **and** some mention of probing / half-open so traffic can resume. Either half
alone is 1. "It retries with backoff" is 0 --- that is a different mechanism.

**Q9. retry amplification (calculate)**

Three attempts at each of four layers: 3^4 = **81 database attempts**.

needs: 81 with the work shown. 3 x 4 = 12 is 0. 3^3 = 27 or 4^3 = 64 (wrong layer/attempt
count) with the multiplicative idea is 1.

**Q10. deadline propagation**

B should give C the time left on A's deadline: 20 - 6 - 3 = **11 seconds**. If B hardcodes 20
seconds, C can keep working on the request for up to 9 seconds after A has already given up and
returned an error, so that work --- and the capacity it consumes --- is wasted.

needs: 11 seconds **and** wasted work on a request the caller has already abandoned. Either half
alone is 1.

**Q11. randomized backoff**

Without randomization the retries from many clients that failed at the same moment --- after a
small network blip, say --- all fire again at the same moment and arrive as synchronized waves,
so the retry traffic itself overloads the server; jitter spreads them out.

needs: retries from many clients synchronize into bursts/waves **and** that the bursts overload
the server (or amplify each other). "So they don't retry too fast" is 1 --- that is what the
exponential part does.

## Week 8 --- managing critical state

**Q12. CAP during a partition**

A node that cannot reach the others must either answer the request anyway, possibly with data
that is stale or conflicts with what the other side has (not consistent), or refuse to answer
until it can communicate (not available); it cannot do both.

needs: both branches of the choice: answer and risk inconsistency, or refuse and lose
availability. Only restating "you must pick two of three" is 0.

**Q13. why a majority prevents two committed values**

Any two majorities of the same group overlap in at least one acceptor, and an acceptor that has
already accepted one value for a proposal will not accept a different one, so a second value
can never gather its own majority.

needs: any two majorities share at least one acceptor **and** that acceptor cannot vote for both.
Just "a majority is more than half" is 1.

**Q14. five replicas versus six (calculate)**

Five replicas need a quorum of 3 and survive 2 failures; six replicas need a quorum of 4 and
also survive only 2 failures. The sixth replica buys no additional fault tolerance (it lowers the
fraction that can be down from 40% to 33%) while adding cost and leader load.

needs: 2 and 2 **and** the conclusion that the sixth replica does not add fault tolerance.
Correct numbers without the conclusion is 1.

## Week 9 --- configuration design

**Q15. infrastructure-centric versus user-centric configuration**

Infrastructure-centric: how many threads (or how much memory, or which machines) the job should
use. User-centric: what latency (or how many users, or what workload) it needs to serve --- the
system derives the knob from the goal. Any pair that goes from a knob about the system's
internals to a statement of the user's goal is fine (the tea analogy: "boil water to 90 degrees,
steep 3 minutes" versus "hot green tea").

needs: one setting about an internal mechanism **and** a replacement phrased as the user's goal.
Two infrastructure settings, or a goal with no mechanism it replaces, is 1.

**Q16. dynamic default**

A default the system computes from its environment at run time instead of a fixed constant ---
for example, a thread count equal to the number of cores available to the process, or a Java heap
limit sized from the memory available in the container.

needs: computed from the environment/context rather than fixed **and** a concrete example. The
example alone is 1.

**Q17. configuration: code or data**

The system infrastructure should consume plain static data: a serialized, fully evaluated
configuration with no programming or templating left in it. (Any code or templating lives in
the layer that generates that data, but the question only asks what the infrastructure
consumes.)

needs: static / fully evaluated data. Credit "data" with a reason (it can be validated, diffed,
or checked in) as 2; a bare "data" with nothing else is 1; "code" or "it is both" is 0.

**Q18. semantic validation example**

Any one of: a directory path that parses but does not exist (a typo); a memory size that parses
but is a thousand times larger than the machine has because the units are wrong; a port
already in use; a reference to a server or user that does not exist.

needs: one value that is syntactically fine but wrong against the real world or the system's
constraints. "A missing comma" is 0 --- that is a syntax error.

**Q19. three properties of a safe configuration change**

Deployed gradually rather than all at once; can be rolled back if it proves dangerous; rolls
back automatically (or at least stops progressing) if the change leads to loss of operator
control.

needs: all three. Two is 1. Accept "detect that it is bad" as a stand-in for the automatic
rollback point only if gradual and rollback are both there.

**Q20. hermetic configuration**

Evaluating the same configuration later, or somewhere else, produces the same result: it does not
depend on the time, the machine, or on external data that can change underneath it (versions are
pinned, no "latest"). It matters because only then does a given version mean one definite
behavior --- rolling back to a previous configuration actually restores the previous behavior,
and what you tested is what gets deployed.

needs: same input produces the same result independent of time/environment **and** a reason it
matters: rollback would otherwise not bring back the old behavior, or the deployed behavior would
not match what was tested/reviewed. Either half alone is 1.

## Week 10 --- canarying releases

**Q21. canary and control**

The canary is the part of the service (the servers or the slice of traffic) that receives the
candidate change; the control is the rest of the service, still running the current release,
that the canary's behavior is compared against.

needs: canary gets the change **and** control is the unchanged remainder used for comparison.
Defining the canary alone is 1.

**Q22. canary error rate (calculate)**

The 2% of all requests that fail are all inside the 5% of traffic the canary serves: 2 / 5 =
**40%** of the canary's requests are failing.

needs: 40% with the work shown. 2% x 5% or any answer without the division is 0. Setting up the
ratio with an arithmetic slip is 1.

**Q23. one canary at a time**

With two canaries in flight you cannot tell which change caused a bad signal (or which one is
masking the other), so the result is not attributable to either release.

needs: attribution --- a problem cannot be tied to one change. "It is confusing" is 1. "It uses
too much capacity" is 0.

**Q24. CPU usage as a canary metric**

CPU usage is not attributable to the change: it moves with load, time of day, and whatever else
is colocated on the machine, and higher CPU does not by itself hurt users. A metric that fires
for reasons unrelated to the release makes the canary noisy, and a noisy canary gets ignored,
which defeats its purpose.

needs: it varies for reasons unrelated to the release (not attributable, or not tied to user
impact) **and** the consequence: noise / false positives that get ignored. Either half alone
is 1.

**Q25. metric interval versus canary duration**

A one-hour bucket covers more than the whole canary, so errors from before the canary started
(or from an unrelated event) get counted against it and a good release is judged bad. The
metric's interval must be the same as or shorter than the canary duration.

needs: errors outside the canary window get attributed to the canary **and** the rule that
intervals must be no longer than the canary. Either half alone is 1.

## Week 8 again --- managing critical state

**Q26. locks as leases**

If the holder crashes or is partitioned away while holding an indefinite lock, nobody can ever
take the lock again; a lease expires on its own unless the holder keeps renewing it, so the lock
is released when the holder disappears.

needs: a dead/partitioned holder would hold the lock forever **and** the lease expires unless
renewed. Either half alone is 1.

**Q27. disk-write throughput (calculate)**

Each operation has to wait for its 4 ms write, so about 1,000 / 4 = **250 operations per
second**. Batching many operations into one disk write (or one round of messages) raises the
limit; also accept combining the consensus log with the RSM's transaction log, pipelining
proposals, or caching state writes in memory.

needs: 250 **and** one of the techniques. "Faster disks" is acceptable but weak; give 2 only if
250 is right.

## Bonus

**Q28. four of the eight fallacies (bonus)**

The eight fallacies of distributed computing: the network is reliable; latency is zero;
bandwidth is infinite; the network is secure; topology does not change; there is one
administrator; transport cost is zero; the network is homogeneous.

scoring (from the exam): four correct is 2; two or three correct is 1; subtract 1 for each
incorrect item listed, down to 0 (do not go negative). "The configuration is correct" was the
in-class ninth and counts as neither correct nor incorrect. Accept paraphrases ("the network
never fails," "no delay," "unlimited bandwidth," "nodes never move," "everything runs the same
hardware/OS").
