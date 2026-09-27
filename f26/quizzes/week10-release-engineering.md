Quiz Title: Release Engineering Quiz
Quiz description: This is a graded quiz that must be done on your own. You are allowed to use the book from class, but no online resources, no notes from others, and no answers from others.

shuffle answers: true

GROUP
points per question: 10
pick: 10

1. How does the chapter define canarying?
a) A full deployment of a change to every replica at once, followed by a review of the release notes
b) A rehearsal of a change in a staging environment that mirrors production before any rollout
*c) A partial, time-limited deployment of a change to a service, together with an evaluation of it
d) A scheduled deployment window in which a change is applied while users are notified of downtime

2. What does the reproducible builds principle require of the build system?
*a) Building from the same inputs last week and this week must produce the same output artifacts
b) Building must run on a dedicated machine whose configuration is checked into version control
c) Building must start automatically whenever code is checked in and upload the result to storage
d) Building must produce artifacts that a test suite verifies before they are marked as releasable

3. According to the chapter, why does releasing more often make rollbacks cheaper and easier?
a) Frequent releases keep the deployment tooling warm, so a rollback reuses the most recent cached build
b) Frequent releases give operators more practice, so they can carry out a manual rollback more quickly
c) Frequent releases spread defects across many artifacts, so any single rollback removes only a few
*d) Frequent releases bundle fewer changes in each artifact, so rolling back one artifact undoes less

4. What does the chapter identify as the main downside of a blue/green deployment?
a) It forces a cutover that requires downtime, since traffic must drain before the router switches
*b) It uses twice as many resources as a traditional deployment, since two full instances are kept
c) It makes rollback slow, since the previous release has to be rebuilt before traffic can return
d) It prevents any A/B comparison, since only one of the two environments can ever serve traffic

5. What does Google's experience say about the cause of most incidents?
*a) A majority of incidents are triggered by binary or configuration pushes
b) A majority of incidents are triggered by hardware failures in the datacenter
c) A majority of incidents are triggered by unexpected surges in user traffic
d) A majority of incidents are triggered by expired credentials or certificates

6. How do feature flag or experiment frameworks help when a binary release contains several new features?
a) They compile each feature into its own binary, so every feature ships as an independent release
b) They run each feature against synthetic load before release, so defects are caught before deployment
*c) They let features be enabled one at a time and selectively disabled without a new binary release
d) They record which feature handled each request, so a canary can attribute errors to one feature

7. Why does the chapter say canarying is still needed when a release pipeline is fully automated?
a) Automated pipelines skip the peer review step, so a canary provides the missing human check
*b) Test environments are not identical to production and tests do not cover every possible scenario
c) Automated pipelines deploy too slowly, so a canary is needed to get bug fixes to users faster
d) Test suites only run against the release candidate, so a canary is needed to test the live version

8. Which set of capabilities does the chapter say a canary process requires?
a) A staging environment, a manual approval step, and a rollback script kept under version control
b) A load generator, a way to compare responses with production, and a dashboard for the operators
c) A feature flag framework, a per-feature error budget, and an alert for each metric that is watched
*d) A way to deploy to a subset of the service, an evaluation of good or bad, and release integration

9. How does traffic teeing differ from a canary that receives live traffic?
a) The canary receives synthetic requests generated from stored logs, so no real user traffic ever touches it
b) The canary answers every other request, and its responses are compared against the control's
c) The canary receives live traffic only during off-peak hours, when the risk to users is smallest
*d) The canary receives a copy of production traffic and discards its responses instead of serving users

10. What limitation does the chapter give for testing with artificial load generation?
*a) It maximizes code coverage but provides poor state coverage, especially in mutable systems
b) It exercises only the error paths of a service, so it cannot show that normal requests succeed
c) It requires a copy of production data, so it cannot be used before a release reaches production
d) It doubles the resources needed for a release, since load generators must match production size

11. In the example, why were the canary's errors barely visible in the overall error rate?
a) The canary's errors were logged at a lower severity, so the monitoring system filtered them out
*b) The canary was a small subset of production, so its errors were diluted in the overall traffic
c) The canary served only cached responses, so most of its requests never reached the failing code
d) The canary was deployed at an off-peak time, so it received too little traffic to produce errors

12. If a release candidate fails 20% of requests and is deployed as a canary to 5% of traffic, what overall error rate results?
a) About 4%
b) About 25%
*c) About 1%
d) About 5%

13. What does the chapter say about the aggregation interval of metrics used to evaluate a canary?
*a) The metric interval should be the same as or shorter than the canary's duration
b) The metric interval should be at least twice the canary's duration to smooth noise
c) The metric interval should always be one hour, regardless of the canary's duration
d) The metric interval should match the interval used for the control's SLO reporting

14. How does release cadence affect the duration of a canary?
a) Continuous deployment lets each canary run for a week, since the next release can wait
b) Daily releases require canaries to span a full week to capture weekday and weekend traffic
c) Weekly releases require the shortest canaries, since a week's changes must be verified quickly
*d) Continuous deployment requires significantly shorter canaries than weekly releases allow

15. Why does the chapter strongly advise running only one canary deployment at a time?
a) Running several canaries splits the error budget between them, so each gets too little budget
b) Running several canaries requires separate control populations, which doubles the cost of each one
*c) Running several canaries adds mental effort to track system state and risks signal contamination
d) Running several canaries makes rollback impossible, since the deploy tool tracks one at a time

16. Why does the time of day matter when choosing when to run a canary?
a) Off-peak canaries receive mostly automated traffic, which is not representative of real users
*b) Performance defects typically manifest only under heavy load, so an off-peak canary may miss them
c) Off-peak canaries compete with nightly batch jobs for resources, which contaminates the canary's metrics
d) Monitoring aggregation runs at night, so an off-peak canary cannot be compared to the control

17. Where does the chapter recommend starting when choosing metrics for canary evaluation?
a) With the resource usage metrics, since CPU and memory usage are the cheapest signals to collect reliably
b) With the metrics that vary the most between machines, since those reveal hidden defects
c) With the metrics of the noisiest dependency, since it is the most likely source of errors
*d) With the SLIs, since good SLIs have strong attribution to service health and are already measured

18. What happens if the definition of acceptable behavior for a canary metric is overly strict?
*a) Many false positives, where a canary deployment is judged bad even though it is not
b) Many false negatives, where a bad canary deployment is allowed to proceed undetected
c) The canary duration grows, since more traffic is needed to reach the stricter threshold
d) The error budget is consumed faster, since strict metrics cause more traffic to be exposed

19. How many metrics does the chapter suggest using in a canary evaluation?
a) Every metric the monitoring system exports, since more metrics catch more defects
b) Exactly one metric, the request success ratio, since it is the clearest signal of a problem
*c) The top few from a stack ranking by how well they indicate user-perceivable problems, no more than about a dozen
d) One metric per component in the service, so each dependency is covered by its own signal

20. Why is CPU usage a poor canary metric for the example frontend service?
a) CPU usage cannot be measured per App Engine version, so it cannot be split between the canary and the control
*b) An increase in resource usage does not necessarily impact users, so it makes the canary flaky or noisy
c) CPU usage changes only under synthetic load, so a canary serving real traffic never observes it
d) An increase in resource usage is always caused by other processes, so it is never attributable

21. How does the chapter suggest handling HTTP 404 responses, which may be caused by users sharing a broken URL?
*a) Exclude 400-level codes from the canary evaluation and add black-box monitoring for the presence of a URL
b) Count 400-level codes as failures, since a server that stops serving a resource is a real defect
c) Treat 400-level codes as successes, since the server correctly answered the request it received
d) Weight 400-level codes by the number of distinct clients, so a shared bad URL counts only once

22. Why does the chapter consider before/after evaluation risky?
a) It requires a second copy of the system, which doubles the cost of every release
b) It exposes the canary to only a handful of queries, so the sample is not representative
c) It cannot detect a completely broken release, since there is no control population to compare
*d) Time is one of the biggest sources of change in metrics, so a degradation may not be due to the change

23. In a gradual, multistage canary, how does the first stage differ from later stages?
a) The first stage uses the largest population, so that confidence is highest before later stages shrink it
*b) The first stage is small and uses the clearest metrics such as crashes and request failures, later stages grow
c) The first stage runs against synthetic load, and later stages switch over to live production traffic
d) The first stage measures only resource usage, and later stages add latency and error rates

24. What does the chapter say about canary duration for a noninteractive system such as a video encoding pipeline?
a) The canary duration can be much shorter, since pipeline work units are processed in large batches
b) The canary duration must be at least one hour, since pipeline metrics are aggregated hourly
*c) The canary duration must at minimum span the time needed to process a single work unit
d) The canary duration should equal the interactive canary duration, since the principles are the same

END_GROUP
