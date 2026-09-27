Quiz Title: Service Level Objectives Quiz
Quiz description: This is a graded quiz that must be done on your own. You are allowed to use the book from class, but no online resources, no notes from others, and no answers from others.

shuffle answers: true

GROUP
points per question: 10
pick: 10

1. Why does the book say a 100% reliability target is the wrong goal?
a) Because monitoring systems cannot measure availability precisely enough to prove that 100% was met
b) Because customers do not notice reliability above 99%, so any effort beyond that point is wasted
*c) Because change is the top source of outages, so keeping 100% means never updating the service
d) Because a 100% target requires an SLA, and SLAs are business contracts that engineers cannot own

2. Once an SLO target is below 100%, who does the book say should own it?
a) The SRE team lead, since SREs are the ones who defend the SLO day to day and carry the pager
*b) Someone empowered to trade off feature velocity against reliability, typically the product owner
c) The development team manager, since their releases are the number one source of outages
d) The customer support lead, since support tickets are the closest proxy for user unhappiness

3. What form does the book recommend for an SLI?
*a) The number of good events divided by the total number of events, giving a value from 0% to 100%
b) The average response time of all requests over the window, reported in milliseconds per request
c) The count of user complaints received divided by the count of support tickets closed in the period
d) The peak requests per second the service handled over the window, compared with its rated capacity

4. How does the book distinguish an SLI specification from an SLI implementation?
a) A specification is written and approved by the product manager, while an implementation is approved by SREs
b) A specification applies to request-driven services, while an implementation applies to pipelines
c) A specification names the SLO target percentage, while an implementation names the time window
*d) A specification says what outcome matters to users, while an implementation adds how to measure it

5. With a 99.9% SLO and 3 million requests in four weeks, what does a single outage causing 1,500 errors cost?
a) About 0.05% of the error budget, since 1,500 errors is a tiny fraction of 3 million requests
*b) Half of the error budget, since the budget for the window is 0.1% of requests, or 3,000 errors
c) The whole error budget, since any outage that exceeds 1,000 errors exhausts a 99.9% budget
d) About 5% of the error budget, since the budget for the window is 1% of requests, or 30,000 errors

6. Which SLI types does the book suggest for a pipeline component?
a) Availability, latency, and quality, measured on the requests that feed records into the pipeline
b) Durability, throughput, and utilization, measured on the storage that the pipeline writes into
c) Uptime, error rate, and ticket count, measured on the jobs that run each of the pipeline stages
*d) Freshness, correctness, and coverage, measured on the data that the pipeline produces

7. Why does the book recommend multiple grades of SLO for a latency SLI, such as 90% under 100 ms and 99% under 400 ms?
a) So the error budget can be split evenly between the fast tier and the slow tier of requests
*b) To capture both the typical user experience and the long tail that a single threshold would miss
c) So the monitoring system can use a separate histogram bucket for each threshold instead of a single counter
d) To give premium customers a tighter objective than free customers on the same request type

8. What does the book advise when choosing your first SLI implementation?
a) Instrument the client-side JavaScript first, since it captures the user experience most accurately
b) Set up external probers first, since they exercise the whole stack including the load balancers
*c) Pick the option that requires the least engineering work, such as server logs that already exist
d) Build a dedicated telemetry recording service first, so that all later SLIs can share one data path

9. Why does the book suggest defining a rolling SLO window as an integral number of weeks?
a) So the window lines up with the weekly summaries the team uses to prioritize its bug fixing for the next week
b) So the error budget can be recomputed exactly once per week rather than continuously
c) So the window matches the seven-day range used by the Prometheus rate queries in the SLI
*d) So every window holds the same number of weekends, keeping weekend traffic from skewing the SLI

10. Why does the book call getting the error budget policy approved by all key stakeholders a good test of the SLOs?
*a) Each party can object for its own reason: too much toil, too little feature velocity, or unhappy users
b) Each party must sign the SLO document, which makes the objectives contractually binding on all three teams
c) Each party runs the SLI queries independently, which catches measurement errors before the launch
d) Each party estimates the error budget separately, and any disagreement reveals an ambiguous SLI

11. What is an aspirational SLO?
a) A stricter target that the SLA already promises to customers but the SLO document does not yet record
b) A target chosen from current performance so that, by design, the service meets it from day one
*c) A tighter target tracked alongside the current SLO but explicitly exempt from error budget actions
d) A looser target adopted temporarily while a service is being moved to a less hands-on support tier

12. In the SLO decision matrix, what does the book suggest when the SLO is met, toil is low, but customer satisfaction is low?
a) Loosen the SLO, since the current target is stricter than what customers actually need
b) Increase alerting sensitivity, since problems are reaching customers without paging anyone
c) Step back from the engagement and move engineering time to services that need reliability
*d) Tighten the SLO, since meeting the current target is not enough to keep the users happy

13. What does the book mean by bucketing when grading interaction importance?
*a) Adding labels to SLIs and applying different SLOs to the different labels, such as customer tier
b) Sorting requests into latency histogram buckets so that the slow tail can be counted separately
c) Grouping incidents by the fraction of error budget they consumed to rank them for investigation
d) Splitting the SLO window into equal buckets of time so that weekend traffic can be excluded

14. Why does the book warn against calculating that two 99.9% zones give 99.9999% availability?
*a) The two deployments share dependencies, failure domains, and control planes, so they are not independent
b) Availability figures cannot be multiplied, since an SLO is a target and not a measured probability
c) Users are routed to only one zone at a time, so the second zone never contributes to availability
d) Each added zone doubles the rate of change, and change is the number one source of outages

15. When another team's dependency causes your SLO miss, which error budget policy response does the book say makes users happier?
a) Continue releasing as normal, since your system did not cause the outage and a freeze would be unfair
*b) Enact a change freeze anyway, to minimize the chance of further outages regardless of the cause
c) Transfer the consumed error budget to the dependency's team, so that their policy takes effect instead
d) Raise your SLO temporarily so that the dependency's outage no longer counts against your budget

16. How did Evernote decide that a node was down for SLO purposes?
a) An internal health check running inside their own environment failed on three consecutive attempts
b) A load balancer reported that the node had stopped responding to its health probes
*c) An external prober's check failed and a second, geographically separate prober also failed
d) The support team received tickets from users in two different geographic regions

17. How did Evernote's SLO calculation treat published maintenance windows?
a) As excluded time, since the windows were announced in advance on the company status page
*b) As downtime, since uninformed users would experience the windows as unexplained outages
c) As partial credit, counting half of each window against the monthly error budget
d) As a separate SLO, tracked apart from unplanned outages so the two could be compared

18. What did Evernote mean by making "perfect is the enemy of good" its guiding principle for SLOs?
a) A perfect SLO should exist before launch, so they delayed SLOs until every edge case was covered
b) A perfect SLO is one users never notice, so they chose the loosest target that support would accept
c) A perfect SLO must match the cloud provider's, so they copied GCP's Compute Engine target of 99.95%
*d) A perfect SLO would take months to build, so they chose one covering most but not all interactions

19. Why did Evernote share its SLO dashboards with the Google CRE team?
*a) Outages limited to Evernote's region could be lost in GCP's global availability rollup
b) Google required customers to publish an SLO before providing P1 ticket support
c) Evernote lacked its own monitoring tools and relied entirely on Google's to compute its SLO
d) GCP's Compute Engine availability was below Evernote's target and needed tracking

20. Why did The Home Depot decide not to set SLOs on infrastructure utilization?
a) Utilization could not be collected automatically by the TPS Reports framework in BigQuery
*b) Users do not care about utilization as long as the service handles its traffic and stays responsive
c) Utilization was already covered by the Volume category, which tracks peak requests per second at the frontend
d) The metric was measured at one-minute granularity, which was too coarse to trend meaningfully

21. How did The Home Depot decide latency SLOs should be measured?
*a) As percentiles rather than averages, with a 90th percentile target at minimum for every service
b) As arithmetic averages over one-minute windows, since averages are cheaper to compute in BigQuery
c) As the slowest request observed in each hour, since worst-case latency is what users remember most
d) As the median request time, since percentiles were too unfamiliar to most of the development teams

22. How did The Home Depot handle HTTP 4xx and 5xx responses in its error SLOs?
a) It set SLOs on both, since a malformed request still means a user did not get what they wanted
b) It set SLOs only on 4xx errors, since those are visible to the client that sent the request
*c) It tracked both, but set SLOs only on 5xx errors, since those indicate a problem in the service
d) It ignored both and set error SLOs on the number of support tickets a service generated

23. What do the letters in The Home Depot's VALET acronym stand for?
a) Velocity, Accuracy, Load, Efficiency, and Throughput
b) Volume, Alerts, Logs, Events, and Traces
c) Validation, Availability, Liveness, Exceptions, and Timeouts
*d) Volume, Availability, Latency, Errors, and Tickets

24. How do The Home Depot's SLOs relate to its monitoring and alerting systems?
a) The VALET service raises pages directly whenever a service breaches its daily SLO aggregate
b) Each monitoring platform was replaced by VALET so that alerting and SLOs share a single system
*c) Monitoring systems publish daily SLO aggregates to VALET for trending, but alerting stays separate
d) VALET pushes SLO thresholds into every monitoring platform so that alerts match the SLO exactly

END_GROUP
