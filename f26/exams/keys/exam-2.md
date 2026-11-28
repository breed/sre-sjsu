# CMPE 189 Midterm 2 key

## Openers

**Q2. two of the four golden signals**

Any two of: latency, traffic, errors, saturation.

**Q3. what triggers most incidents**

A push to production: a binary release or a configuration change.

## Week 7 --- addressing cascading failures

**Q4. N + 2 (calculate)**

14,000 / 4,000 = 3.5, so 4 clusters are needed to carry the peak; N + 2 = **6 clusters**.


**Q5. full queue latency (calculate)**

a total built from (queue depth / threads) x 100 ms of waiting plus 100 ms of processing
~200 ms **and** that about equal time in queuing and processing (a little more in queuing).

**Q6. cutting load below the old healthy level does not stop the crashes**

The crashed servers are not serving, so the load falls only on the survivors, each of which is
still getting more than it can handle; servers that restart come up slow with cold caches and
are immediately overloaded again. The capacity you need is a function of how many servers are
up, not of the load that was fine when all of them were.

**Q7. a cascade trigger versus an ordinary failure**

Any concrete trigger: a planned drain of one cluster for maintenance that pushes its traffic onto
the others; a rollout that raises every task's memory footprint at once; a query of death that
crashes tasks one by one; months of organic traffic growth with no capacity added. It differs
from an ordinary failure because the system's own response --- load redistributed onto survivors,
retries, restarts with cold caches --- makes the failure spread and feed on itself, so it does not
stay contained and does not go away when the trigger is removed.

needs: one concrete trigger **and** the distinction that it sets off a self-amplifying/spreading
failure rather than one the system absorbs.

**Q8. client circuit breakers and server overload**

When the client's calls to a backend fail past a threshold (say half of them over ten seconds),
the breaker opens and the client fails its requests fast locally without sending them, so the
overloaded server stops receiving that client's load and retries and gets room to recover. After
a timeout the breaker goes half-open and lets a few trial requests through; if they succeed it
closes and traffic resumes, otherwise it opens again.

**Q9. retry amplification (calculate)**

Three attempts at each of four layers: 3^4 = **81 database attempts**.

**Q10. deadline propagation**

B should give C the time left on A's deadline: 20 - 6 - 3 = **11 seconds**. If B hardcodes 20
seconds, C can keep working on the request for up to 9 seconds after A has already given up and
returned an error, so that work --- and the capacity it consumes --- is wasted.

**Q11. randomized backoff**

Without randomization the retries from many clients that failed at the same moment --- after a
small network blip, say --- all fire again at the same moment and arrive as synchronized waves,
so the retry traffic itself overloads the server; jitter spreads them out.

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

**Q14. five replicas versus six (calculate)**

Five replicas need a quorum of 3 and survive 2 failures; six replicas need a quorum of 4 and
also survive only 2 failures. The sixth replica buys no additional fault tolerance (it lowers the
fraction that can be down from 40% to 33%) while adding cost and leader load.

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

**Q17. configuration: code or data**

The system infrastructure should consume plain static data: a serialized, fully evaluated
configuration with no programming or templating left in it. (Any code or templating lives in
the layer that generates that data, but the question only asks what the infrastructure
consumes.)

**Q18. semantic validation example**

Any one of: a directory path that parses but does not exist (a typo); a memory size that parses
but is a thousand times larger than the machine has because the units are wrong; a port
already in use; a reference to a server or user that does not exist.

**Q19. three properties of a safe configuration change**

Deployed gradually rather than all at once; can be rolled back if it proves dangerous; rolls
back automatically (or at least stops progressing) if the change leads to loss of operator
control.

**Q20. hermetic configuration**

Evaluating the same configuration later, or somewhere else, produces the same result: it does not
depend on the time, the machine, or on external data that can change underneath it (versions are
pinned, no "latest"). It matters because only then does a given version mean one definite
behavior --- rolling back to a previous configuration actually restores the previous behavior,
and what you tested is what gets deployed.

## Week 10 --- canarying releases

**Q21. canary and control**

The canary is the part of the service (the servers or the slice of traffic) that receives the
candidate change; the control is the rest of the service, still running the current release,
that the canary's behavior is compared against.

**Q22. canary error rate (calculate)**

The 2% of all requests that fail are all inside the 5% of traffic the canary serves: 2 / 5 =
**40%** of the canary's requests are failing.

**Q23. one canary at a time**

With two canaries in flight you cannot tell which change caused a bad signal (or which one is
masking the other), so the result is not attributable to either release.

**Q24. CPU usage as a canary metric**

CPU usage is not attributable to the change: it moves with load, time of day, and whatever else
is colocated on the machine, and higher CPU does not by itself hurt users. A metric that fires
for reasons unrelated to the release makes the canary noisy, and a noisy canary gets ignored,
which defeats its purpose.

## Week 8 again --- managing critical state

**Q25. locks as leases**

If the holder crashes or is partitioned away while holding an indefinite lock, nobody can ever
take the lock again; a lease expires on its own unless the holder keeps renewing it, so the lock
is released when the holder disappears.

**Q26. disk-write throughput (calculate)**

Each operation has to wait for its 4 ms write, so about 1,000 / 4 = **250 operations per
second**. Batching many operations into one disk write (or one round of messages) raises the
limit; also accept combining the consensus log with the RSM's transaction log, pipelining
proposals, or caching state writes in memory.

## Bonus

**Q27. four of the eight fallacies (bonus)**

The eight fallacies of distributed computing: the network is reliable; latency is zero;
bandwidth is infinite; the network is secure; topology does not change; there is one
administrator; transport cost is zero; the network is homogeneous.
