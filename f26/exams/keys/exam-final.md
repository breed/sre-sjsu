# CMPE 189 Final key

Q1 (50 points): minimum grade, no response needed.

Q2--Q26 are 2 points each. Grade each one 2 / 1 / 0:

- **2** --- every element under "needs" is there, in any wording
- **1** --- one of two required elements is missing, or the right idea stated so loosely that it could describe something else
- **0** --- wrong, blank, or a restatement of the question

The key runs in exam order: two questions derived from midterm 1 (Q2--Q3), two derived from
midterm 2 (Q4--Q5), then week 11 (Q6--Q10), week 12 (Q11--Q14), week 13 (Q15--Q18), week 14
(Q19--Q22), and week 15 (Q23--Q26). The spares (Q27--Q33) follow in the same order.

## From midterm 1

**Q2. PUE, worked backward (calculate)** --- from midterm 1 Q6

PUE = total facility power / IT power, so total = 1.25 x 80 = **100 MW** at the meter, and
100 - 80 = **20 MW** of it is overhead (cooling, power conversion and distribution losses,
lighting).

needs: 100 MW **and** 20 MW. The right setup (total = PUE x IT) with an arithmetic slip, or only
one of the two numbers, is 1. Dividing instead (80 / 1.25 = 64 MW) has the ratio inverted and
is 0.

**Q3. retrying an RPC that timed out** --- from midterm 1 Q16 and Q17

A timeout does not tell the client whether the server did the work: the first request may have
run to completion with only the response lost, so the retry charges the card a second time. The
operation has to be idempotent --- doing it twice has the same effect as doing it once --- for
example by sending a unique request ID (idempotency key) that the server checks before charging.

needs: the first attempt may already have been executed, so the retry repeats it (double charge)
**and** idempotence or an equivalent deduplication key. Either half alone is 1. "The server is
down" or "the retry also times out" is 0.

## From midterm 2

**Q4. retry amplification (calculate)** --- from midterm 2 Q9

Five attempts at each of three layers multiply: 5 x 5 x 5 = 5^3 = **125 database attempts**. If
only the top layer retried, the lower layers would each make one attempt per call, so the
database would see **5**.

needs: 125 **and** 5. One of the two is 1, and so is 5^3 set up correctly with an arithmetic
slip. Adding instead of multiplying (15) is 0 for the first half. 3^5 = 243 has the layers and
attempts swapped and is 0 for the first half.

**Q5. sizing a consensus group (calculate)** --- from midterm 2 Q14

Tolerating f failures takes 2f + 1 replicas, so f = 3 needs **7 replicas**, and a majority of 7
is a quorum of **4** --- exactly the number still running when three are down.

needs: 7 **and** 4. One of the two is 1 (for example 7 replicas with a quorum of 3, or 6
replicas with a quorum of 4). 6 replicas with a quorum of 3 is 0, as is 4 replicas.

## Week 11 --- implementing SLOs

**Q6. the cost and benefit of an extra nine**

Each extra nine costs more than the one before it, while the benefit to users shrinks toward
zero: the chain of systems between the user and the service (their ISP, Wi-Fi, device) is already
less reliable than that, so they cannot tell the difference.

needs: the cost keeps rising **and** the user-visible benefit approaches zero. Either half alone
is 1. "More reliable is always better" is 0. The reason users do not notice is not required.

**Q7. error budget (calculate)**

The budget is 100% - 99.5% = 0.5% of the requests: 0.005 x 2,000,000 = **10,000 failed
requests**. The outage used 2,500 / 10,000 = **25%** of it.

needs: 10,000 **and** 25%. The budget right with the fraction wrong or missing is 1, and so is
the right method with a slip of a factor of ten (1,000 or 100,000, with the fraction that
follows from it). Treating 99.5% of the requests as the budget (1,990,000) is 0.

**Q8. what a server-log SLI misses**

Requests that never reach the server --- lost in DNS, the network, or the load balancer, or
sent while the server was down --- leave no line in its log, so the SLI counts neither their
failure nor their latency. Measure closer to the user: a black-box prober outside the service,
instrumentation in the client (JavaScript in the page reporting to a telemetry service), or the
load balancer's metrics.

needs: requests that fail before reaching the server **and** one measurement point nearer the
user (prober, client-side instrumentation, load balancer). Either half alone is 1. "Slow
requests" is 0 --- those are in the log.

**Q9. error budget policy**

Any two of: freeze feature launches or production changes other than reliability and security
fixes until there is budget again; the development team gives top priority to reliability bugs
(or works only on reliability) until the service is within SLO; postmortem action items from the
outages that spent the budget are done before feature work; the disagreement is escalated to
leadership if the teams cannot agree to enact the policy.

needs: two actions that trade feature velocity for reliability. One is 1. "Page the on-call" or
"lower the SLO" is 0 --- the policy is about what the teams do with their engineering time, not
about moving the target.

**Q10. two zones do not multiply out**

The math assumes the two zones fail independently. They almost never do: the two copies share
dependencies, failure domains, and global control planes --- and run the same software and
configuration --- so one cause can take out both at once (shared fate).

needs: the independence assumption **and** a reason it fails (a shared dependency, a common
failure domain, a global control plane, the same bad release). Naming independence with no
reason, or a shared cause with no mention of the assumption, is 1.

## Week 12 --- monitoring distributed systems

**Q11. symptom versus cause**

The slow page loads are the symptom (what is broken); the saturated CPUs are the cause (why).
Page on the symptom: it is what users are actually experiencing, whereas a cause such as high CPU
often has no user impact at all, and a single symptom alert covers every cause that can produce
it.

needs: the labels the right way round **and** paging on the symptom. One of the two is 1.
The reason for paging on symptoms is not required.

**Q12. mean latency (calculate)**

0.9 x 10 ms + 0.1 x 1,000 ms = 9 + 100 = **109 ms**. Almost no request takes anything like
109 ms: nine in ten are ten times faster and one in ten is ten times slower, so the mean hides
a one-second tail that a tenth of the requests hit. Percentiles or a latency histogram show it.

needs: 109 ms (accept "about 110") **and** that the mean hides the slow tail or describes no
request anyone actually sees. Either half alone is 1. Averaging the two numbers (505 ms) is 0
for the first half.

**Q13. a page with a rote response**

Every page should need a human's intelligence; a page whose response is the same scripted steps
every time should not be a page at all. The team should automate the response (or fix what makes
the task get stuck) and take the alert off the pager.

needs: a page must require judgment, so a robotic response is a sign it should not page **and**
automate it or fix the underlying cause. Either half alone is 1, as is "too many pages cause
fatigue" with no remedy. "Ignore the page" is 0.

**Q14. metrics versus logs**

Alerts use metrics because they arrive in near real time, so engineers hear about a problem
quickly. Root causes are found in logs because logs are highly granular --- a record of
individual events, with detail that is not available as a metric --- even though they arrive
with some delay.

needs: metrics for alerts because they are timely **and** logs for root cause because they are
detailed. The right assignment with no properties, or one complete pair, is 1. The assignment
reversed is 0.

## Week 13 --- incident response

**Q15. undelegated roles and the Communications Lead**

The Incident Commander holds every role that has not been delegated, so the IC is doing both
jobs. The Communications Lead is the public face of the response: they send periodic updates to
the responders and stakeholders (and customers) and handle inquiries about the incident.

needs: the IC holds the roles nobody else has been given **and** the CL keeps people informed
with regular updates. Either half alone is 1. Describing the Operations Lead's job (applying
tools to mitigate) for the CL is 0 for the second half.

**Q16. mitigate before root cause**

Roll the release back. It is a generic mitigation: an action that stops the impact without
anyone having to understand the cause first. Users do not care whether you know what went
wrong; they want the errors to stop, and the root cause can be worked out once they have.

needs: roll back (or otherwise mitigate, for example drain the affected traffic) **and** that
ending the user impact comes first while root-causing can wait. "Mitigate" with no action and no
reason, or a rollback with no reason, is 1. "Find the root cause" or "debug the release" is 0.

**Q17. declaring an incident early**

Any one of: miscommunication between the teams involved (the client and server developers) is
prevented; the root cause is identified and the incident resolved sooner; the relevant teams are
looped in earlier, which makes external communication faster and smoother. Also accept that
someone is clearly in command with defined roles, since that is what declaring an incident sets
up.

needs: one of those outcomes. "It would be more organized" or "it would be taken seriously"
with nothing specific is 1.

**Q18. why run drills**

They let responders practice incident response --- the roles, the process and vocabulary, the
tools --- on a controlled emergency with low stakes, so the habits are in place and the gaps are
found before a real incident.

needs: practicing the response itself (roles, process, communication, tools) **and** doing it
under controlled, low-stakes conditions or before a real emergency. "To find weaknesses in the
system" alone is 1: it is where Failure Friday started but leaves out the people. "To test the
backups" is 0.

## Week 14 --- SRE engagement model

**Q19. engage at design time**

Architectural mistakes get harder and more expensive to fix the later they are found: at design
time removing a single point of failure is a change to a document, while after launch it means a
costly redesign of a system that is already serving real users and growing.

needs: the cost of fixing an architectural flaw rises as the service moves through its life, so
early involvement avoids a redesign. "SREs know about reliability" with no argument about cost
over time is 1.

**Q20. developers keep a share of operations**

They lose perspective on how the service behaves in production and how much operational load it
creates, so fixing what makes it hard to run stops being a priority. The chapter suggests the
developers keep a small part of the operational and incident response work, for example by
permanently keeping one developer in the on-call rotation.

needs: losing touch with the service's operational behavior or load **and** a developer in the
on-call rotation (or the developers keeping a small share of the operational work). Either half
alone is 1.

**Q21. spare error budget**

Spend it on feature velocity: release faster and take more risk, rather than putting
disproportionate effort into making the service more reliable than its SLO asks for.

needs: use the spare budget to ship features faster (or take more release risk). "Do less
reliability work" with no mention of features or release speed is 1. "Save it for emergencies"
or "tighten the SLO" is 0.

**Q22. handing a service back**

Any two of: the service has been optimized to the point where ongoing SRE engagement is no
longer needed; the service's importance or relevance has diminished; the service is reaching end
of life. Also accept the general forms the chapter gives: SRE no longer provides enough business
value to merit its cost, or the work has become mostly operations rather than engineering.

needs: two of those. One is 1. "The developers are hard to work with" is 0.

## Week 15 --- effective troubleshooting

**Q23. an effective problem report**

Any two of: the expected behavior, the actual behavior, and how to reproduce it.

needs: two of the three. One is 1. "Who reported it" or "when it happened" is not one of the
three and does not count.

**Q24. which hypothesis first**

The configuration change. Test hypotheses in decreasing order of likelihood --- "when you hear
hoofbeats, think of horses, not zebras" --- and prefer the simpler explanation; a working system
also tends to keep working until something acts on it, so a recent change is the most productive
place to start.

needs: the configuration change **and** a principle (most likely first, horses not zebras,
Occam's razor, or recent changes are the usual cause). The configuration change with no
principle is 1.

**Q25. bisection (calculate)**

About **6** checks, since 2^6 = 64. Look at the data in the middle of the pipeline: if it is
correct the fault is in the second half, otherwise it is in the first half; repeat on that half
until one component is left.

needs: 6 (accept 5--7) **and** the halving step. Either half alone is 1. "32" is 0 for the
first half --- that is one halving, not the search.

**Q26. negative results**

A negative result is conclusive: it says something certain about the design space or about a
system's limits. Written down, it saves the next team from running the same experiment --- they
can decide quickly whether the limit matters to them or whether the problem has since been
fixed --- and the tools built for the experiment carry over.

needs: the result is real, conclusive information **and** it saves others from repeating the
work or informs their decisions. Either half alone is 1, as is "so we learn from our mistakes"
with nothing more specific.

## Spare questions

**Q27. reusing a protobuf tag number** --- from midterm 1 Q15

The encoded bytes identify a field only by its tag number, so old data (or a message from a
client that has not been updated) still carrying the removed field is decoded as the new field,
and its bytes are misread as a value of the wrong type and meaning. That is why a retired tag
number is never used again.

needs: old data with that tag is interpreted as the new field **and** the reason: the bytes carry
tag numbers, not names. Either half alone is 1.

**Q28. canary error rate, worked backward (calculate)** --- from midterm 2 Q22

The canary's failures are 30% of 10% of the traffic: 0.10 x 0.30 = **3%** of all requests.

needs: 3% with the work shown. The right setup with an arithmetic slip is 1. Answering 30%
(the canary's own rate) or 33% (30 / 90) is 0.

**Q29. Evernote and maintenance windows** --- week 11

Evernote could not assume that its hundreds of millions of users knew about the published
maintenance windows; a user who does not know experiences the window as unexplained downtime, and
the SLO is supposed to measure what users experience.

needs: users experience maintenance as downtime, whether or not it was announced. "To be
conservative" or "to make the SLO harder" with no mention of the user is 1.

**Q30. what white-box monitoring adds** --- week 12

Any one of: an imminent problem that has not hurt anyone yet (a disk that will be full in four
hours, a service close to saturation, redundancy down to N + 0); failures that are being masked
by retries; a problem on a path or for a set of users that the prober does not exercise.

needs: one of those. "More detail" with no kind of problem named is 1.

**Q31. the three Cs** --- week 13

Any two of: coordinate the response effort; communicate among the responders, within the
organization, and to the outside world; maintain control over the incident response.

needs: two of the three. One is 1.

**Q32. staffing during deprecation** --- week 14

SRE is in effect supporting two full systems at once: it runs the old one mostly without help
from the developers while also supporting the migration to, and the operation of, its
replacement.

needs: two systems to support at the same time (the old one plus the transition or the new one).
"Migrations are a lot of work" with no mention of running both is 1.

**Q33. correlation is not causation** --- week 15

Any two of: both could be effects of a shared cause (the release itself, or a shift in traffic
toward those servers); the correlation could be a coincidence, which becomes inevitable as the
number of metrics grows; the causation could run the other way, with the errors driving the
memory use.

needs: two of the three. One is 1.
