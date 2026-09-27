# CMPE 189 Midterm 1 key

Q1 (50 points): minimum grade, no response needed.

Q2--Q26 are 2 points each. Grade each one 2 / 1 / 0:

- **2** --- every element under "needs" is there, in any wording
- **1** --- one of two required elements is missing, or the right idea stated so loosely that it could describe something else
- **0** --- wrong, blank, or a restatement of the question

Q27 is a 2-point bonus question graded the same way; it can raise a score above 100.

The key runs in exam order. Weeks are marked where they change; the exam does not stay in
course order after Q17.

## Week 1 --- introduction

**Q2. define toil**

Work that is manual, repetitive, automatable, and produces no lasting value, and that grows in
proportion to the size of the service.

needs: automatable/repetitive manual work **and** no enduring value or scales with the service.
Just "boring work" or "work I don't like" is 0.

**Q3. two of the four golden signals**

Any two of: latency, traffic, errors, saturation.

needs: two of the four. One of the four is 1. Accept "utilization" for saturation,
"load"/"demand"/"QPS" for traffic, "failures" for errors, "response time" for latency. "CPU"
or "memory" alone is 0 --- those are things you measure, not signals.

**Q4. graceful degradation example**

Under overload the search service stops calling the personalization backend and serves generic
cached results: the user still gets a page of results, just not tailored ones. Other acceptable
answers: drop video quality instead of stalling the stream; disable recommendations but keep
checkout working; serve stale cached data when the database is unreachable; shed the lowest
priority traffic first.

needs: a specific service that sheds or downgrades some function **and** what the user still
gets. "It keeps working" with no mechanism is 1. "It returns an error page" is 0 --- that is
failing, not degrading.

**Q5. sub-linear scaling**

The operational work --- the size of the team --- has to grow more slowly than the service does
(machines, users, traffic, number of services).

needs: both sides named: team/ops effort on the slow side, service size on the fast side.

## Week 2 --- datacenters and physical infrastructure

**Q6. PUE (calculate)**

PUE = total facility power / IT power = 60 / 40 = **1.5**. The other 20 MW is the overhead of
running the building: cooling, power conversion and distribution losses, lighting.

needs: 1.5. Showing 60/40 with an arithmetic slip is 1. Answering 0.67 (the ratio inverted) is
0.

**Q7. component that takes out a whole rack**

The top-of-rack switch --- every server in the rack loses its network through it. Also accept the
rack's power distribution unit / busway / breaker, or the rack-level cooling.

needs: one component that is genuinely shared by the whole rack. "A server fails" is 0.

**Q8. cattle, not pets**

Servers are interchangeable, numbered units: when one breaks you take it out of service and
reschedule its work onto another machine, letting the broken one be repaired or retired in bulk,
rather than naming it, caring for it, and nursing it back to health by hand.

needs: machines are interchangeable/replaceable **and** replace or reschedule rather than repair
in place. "Don't get attached to servers" with no mechanism is 1.

**Q9. overcommitting resources: positive and negative**

Positive: the hardware runs at much higher utilization, so the same machines serve more
workloads and you buy fewer of them. Negative: if the tenants all demand their allocation at the
same time the host runs out, and you get contention, swapping, throttling, or killed workloads.

needs: utilization/cost benefit **and** the risk when demand actually arrives. Either half alone
is 1.

**Q10. shared fate**

Two replicas placed in different racks that draw from the same power row (PMDC), so one breaker
takes out both. Also accept: two machines whose racks hang off the same ToR uplink; two fibers
in the same conduit or subsea cable; two services that both depend on the same name service or
the same cluster scheduler; replicas in two datacenters on the same metro power grid.

needs: two things believed to be independent **and** the shared dependency named. Two servers
in the same rack is 1 --- nobody believes those are independent.

**Q11. overcommitment on a virtualized host**

The hypervisor hands out more virtual CPU and memory than the machine physically has, betting
that the VMs will not all demand their full allocation at the same time. The risk is that they
do: the host runs out, and you get contention, swapping, throttling, or killed workloads.

needs: allocating more than physically exists **and** the risk when demand actually arrives.
Either half alone is 1.

## Week 3 --- compute and cluster software

**Q12. two cluster-level primitives**

Any two of: scheduling --- Borg; storage --- GFS, later Colossus; coordination (locking and
naming) --- Chubby.

needs: two primitives, each with the right system. One right pair is 1. Naming Kubernetes for
scheduling is 0 --- the question asks for the Google system.

## Week 4 --- networking

**Q13. why oversubscribe above the ToR**

Inside the rack the links are short and cheap --- copper, one hop --- and a server needs its full
line rate to its own ToR; above the ToR the links are long-haul optics and are the expensive part
of the fabric, and the traffic there is statistically multiplexed, so few racks send at full rate
at the same time. Buying full bisection bandwidth up there would cost far more than it is worth.

needs: the links above the ToR are the expensive ones (optics) **or** traffic above the ToR is
rarely all-at-once, and the rack-local link is cheap enough to leave at full rate.

**Q14. what else SDN provides**

A centralized, programmable control plane: the network is configured and rerouted by software
from one place instead of by per-switch protocols, which gives automation (topology changes and
traffic engineering as code), fleet-wide visibility of what the network is doing, and fast,
predictable failover and rollback. Any one of those is a full answer.

needs: central/programmatic control **and** one operational consequence (automation, traffic
engineering, visibility, controlled failover). "It is faster" restates the question and is 0.

## Week 5 --- encoding and RPCs

**Q15. protobuf field names vs. tag numbers**

You can rename a field whenever you like; you can never change (or reuse) its tag number. The
encoded bytes carry only the tag number, never the name --- the name exists just in the schema
and the generated code --- so the tag is the only thing tying bytes to a field.

needs: name is free, tag is fixed, **and** the reason is that the bytes contain tags, not names.
Both halves without the reason is 1.

**Q16. an RPC that times out**

You do not know whether the request was processed --- the request may have been lost, it may
have run to completion and only the response was lost, or it may still be running.

needs: "whether the server did the work". "The server is down" is 0 --- that is exactly what you
cannot conclude. Listing only one possibility (e.g., "the request was lost") is 1.

**Q17. property needed for a safe retry**

The operation has to be idempotent --- doing it twice has the same effect as doing it once ---
or carry a deduplication / idempotency key the server checks before acting.

needs: idempotence (or an equivalent dedup mechanism). "The server must be up" is 0.

## Week 1 --- introduction (continued)

**Q18. Lamport's definition**

A distributed system makes you depend on machines you never chose and may not know about, so its
real failure modes come from those hidden dependencies, not from the part of the system you
wrote --- you inherit the availability of everything you transitively depend on.

needs: hidden/transitive dependencies can take you down, so you must design expecting failures
you cannot see.

**Q19. what distribution buys and costs**

Buys: scalability --- capacity beyond one machine --- and the ability to survive the loss of a
machine. Costs: new failure modes that a single machine never had: partial failure, network
partitions, lost or delayed messages, inconsistent state between replicas, and much more
complexity.

needs: one benefit (scale or fault tolerance) **and** one distinct failure mode or cost
(partial failure, network, consistency, complexity). "It is harder" with no specific cost is 1.

## Week 2 --- datacenters (continued)

**Q20. draining**

Draining is moving traffic (and usually the jobs) away from a machine, rack, cluster, or region
so it can be taken out of service with no user-visible impact. Do it for planned maintenance or
a software rollout, or as the mitigation when that location is already degraded --- a failing
power row, an overheating building, a bad release in one cluster.

needs: shift traffic away so the location can be removed from service **and** one plausible
situation.

## Weeks 3 and 5 --- naming and RPCs

**Q21. why not DNS for service discovery**

DNS answers are cached for the length of the TTL up and down the resolver chain, so clients go
on using an address after the instance behind it is gone and do not see a new one promptly. In
a cluster, tasks move between machines constantly as Borg reschedules them, so you need a
service that always has the current addresses and tells clients when they change; building it
on Chubby gives it consistent, highly available storage and change notification.

needs: stale answers because of TTL caching (or DNS not tracking tasks that move) **and** that
the naming service is kept current as tasks move. "DNS is slow" is 0. The Chubby properties are
not required.

**Q22. forward compatibility in RPCs**

An old server receives a request from a newer client that has an extra field, ignores the field
it does not know, and handles the request normally. Also accept: an old client receives a
response with a new field and skips it; an old protobuf parser skipping an unrecognized tag
number.

needs: old code reading data written by newer code **and** the unknown part being ignored. The
reverse (new code reading old data) is backward compatibility and is 1 if the mechanism is
otherwise right.

**Q23. built-in language serialization**

Any one of: it ties the data to one language, so another language cannot read it; decoding
arbitrary bytes can instantiate arbitrary classes, so an attacker who controls the input can
run code; versioning and compatibility are an afterthought, so old and new code cannot exchange
data; the encodings are inefficient and slow.

needs: one of the four problems stated specifically. "It is not portable" is acceptable for the
first. "It is bad" is 0.

## Week 6 --- pub/sub

**Q24. producers outrun consumers**

The system can drop messages, buffer them in a queue, or apply backpressure (flow control) by
blocking the producer until the consumer catches up. A TCP connection applies backpressure: the
receive window fills and the sender stops.

needs: all three strategies **and** backpressure for TCP. Three strategies with the wrong TCP
answer, or two strategies with the right TCP answer, is 1.

**Q25. exactly once delivery**

The transport cannot do it alone: any delivery guarantee ends up at-least-once once you allow
retries after a crash or lost acknowledgment. You get the effect of exactly once by delivering
at least once and making processing idempotent --- deduplicate on a unique message ID, or commit
the consumer's offset and the side effect of processing in one atomic transaction so a redo has
no effect.

needs: at-least-once delivery **and** idempotent/deduplicated processing (or an atomic
offset-plus-effect commit). "The broker guarantees it" is 0.

**Q26. load balancing plus redelivery reorders messages**

Consumer 2 takes m3 and crashes without acknowledging it while consumer 1 is processing m4; the
broker redelivers m3 to consumer 1, which now processes it after m4 (and possibly m5), so two
messages from the same producer are handled out of order even though the broker handed them
out in order.

needs: a redelivered message lands on a consumer that has already moved past it **and** the
result is out-of-order processing. "Consumers run at different speeds" alone is 1.

## Bonus

**Q27. three kinds of decoupling (bonus)**

Any two of: spatial (producer and consumer do not know each other's address or identity),
temporal (they do not have to be running at the same time), concurrency/synchronization (the
producer does not block waiting for the consumer to process).

needs: two of the three, named or described. One is 1.
