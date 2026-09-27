Quiz Title: Debugging and Troubleshooting Quiz
Quiz description: This is a graded quiz that must be done on your own. You are allowed to use the book from class, but no online resources, no notes from others, and no answers from others.

shuffle answers: true

GROUP
points per question: 10
pick: 10

1. According to the chapter, which two factors does effective troubleshooting depend on?
a) A large collection of past incident reports and a fast way to search through them
b) A team of experienced engineers and an escalation path for reaching them quickly
*c) A generic understanding of how to troubleshoot and a solid knowledge of the system
d) A complete set of monitoring dashboards and a playbook entry for every known alert

2. How does the chapter formally describe the troubleshooting process?
*a) As iteratively hypothesizing causes for a failure and testing those hypotheses
b) As replaying recent production changes one at a time until the failure disappears
c) As collecting every metric the system exports and ranking them by how much they changed
d) As matching the current symptoms against a catalog of failures seen in the past

3. What are the two ways the chapter says you can test a hypothesis about a failure?
a) Ask the reporter for more detail, or search the bug tracker for a similar past report
b) Restart the affected component, or roll it back to the previously deployed version
c) Read the code path involved, or ask the developers who wrote it what they expect
*d) Compare the observed state against your theory, or change the system in a controlled way

4. What does the saying "when you hear hoofbeats, think of horses not zebras" remind a troubleshooter of?
a) The failure most recently seen in the system is the most likely one to be happening again
*b) Not all failures are equally probable, so prefer the common explanation over the exotic one
c) The loudest symptom is usually the one that points most directly at the underlying cause
d) A system with many components is more likely to have a single rare fault than many small ones

5. In the chapter's example, packet loss in a cluster correlates with failed hard drives in that cluster. What explains the correlation?
*a) Both are caused by a shared event, a power outage, and neither causes the other
b) The network failure causes drives to fail, since lost writes leave them corrupted
c) The drive failures cause packet loss, since retries from failing disks flood the network
d) It is pure coincidence, since the two metrics are unrelated and merely happened to align

6. What should an effective problem report tell the troubleshooter?
a) The name of the on-call engineer, the alert that fired, and the time it was first noticed
b) The severity of the issue, the users affected, and the last change made to the system
*c) The expected behavior, the actual behavior, and if possible how to reproduce the behavior
d) The component believed to be at fault, its recent logs, and the proposed fix for the issue

7. Why is it common practice at Google to open a bug for every issue, even one reported by email or chat?
a) So the reporter is automatically notified when a fix is deployed to production
*b) So there is a log of the investigation and remediation that can be referenced later
c) So the issue is routed to the engineer who has the most experience with that component
d) So the alerting system can suppress duplicate alerts while the bug remains open

8. Why does the chapter recommend using a unique request identifier throughout the span of RPCs a request generates?
a) It lets the load balancer route retries of a request to the same backend that served it
b) It lets a server reject a duplicate request without having to reprocess the payload
c) It lets the monitoring system count each request once even when it crosses components
*d) It removes the need to figure out which upstream log entry matches a downstream one

9. What does the chapter say your first course of action should be in a major outage?
a) Find the root cause as quickly as possible so the fix addresses the real problem
b) Preserve all evidence by freezing the system before any mitigation is attempted
*c) Make the system work as well as it can under the circumstances and stop the bleeding
d) Declare an incident and assemble every engineer with knowledge of the affected system

10. What lesson does the chapter draw from the rule that a pilot's first responsibility in an emergency is to fly the airplane?
*a) Getting the system to a safe state comes before troubleshooting, even if that means freezing it
b) Troubleshooting should always be handed off to a second engineer so the on-call can focus on the users
c) A written checklist should be followed step by step in every emergency rather than relying on judgment
d) An engineer should never make changes to a system while it is actively failing

11. Why does the chapter recommend multiple logging verbosity levels that can be changed on the fly?
a) So logs can be compressed more effectively when the service is operating normally
b) So each team member can configure the amount of detail they personally prefer to see
c) So the log volume stays constant as traffic grows, keeping storage costs predictable
*d) So you can examine operations in detail without restarting the process, then dial back

12. How does the chapter contrast text logs with logs stored in a structured binary format?
a) Text logs are for security auditing, while binary logs are for computing latency percentiles over time
*b) Text logs help with reactive real-time debugging, while binary logs enable retrospective analysis tools
c) Text logs are for development environments, while binary logs are for production only
d) Text logs record only errors and warnings, while binary logs record every operation the process performs

13. What do the status endpoints on Google servers described in the chapter expose?
a) The full architecture diagram of the service and the contact information for the owners of each component
*b) A sample of recent RPCs sent or received and histograms of error rates and latency per RPC type
c) The complete text of every log line the server has written to disk since the process last restarted
d) A list of recent configuration pushes and the engineers who approved each of them

14. In the Shakespeare example, what does the X-Request-Trace header in the failed 502 response let the on-call engineer conclude?
a) The prober itself is misconfigured, since it sent a malformed search request that no backend could parse
b) The load balancer is dropping requests before they reach any frontend server, so the backends are idle
c) The problem is in the API frontend, since it built the response without a backend
*d) The request reached the search backends, so the frontend and load balancers are unlikely at fault

15. How does bisection differ from examining a multilayer system linearly from one end to the other?
*a) It splits the system in half and checks the communication paths between the halves, then repeats
b) It examines each component twice, once from the client side and once from the server side
c) It starts at the component that changed most recently and works outward in both directions
d) It runs the same test against every component at once and compares the results side by side

16. Why does the chapter value having a solid reproducible test case?
a) It lets the postmortem include exact steps, which is required before an incident can be closed
b) It proves the bug was not introduced by the troubleshooter's own changes during the investigation
*c) It makes debugging faster and may allow riskier techniques in a non-production environment
d) It allows the alerting system to detect the same failure automatically the next time it occurs

17. In the Spanner example of asking "what," "where," and "why," where did the CPU time turn out to be spent?
a) Compacting on-disk log checkpoints after a large burst of client writes filled the disk
b) Retrying RPCs to other servers that were timing out under the same high load
c) Serializing responses for clients, because the client library requested verbose output
*d) Evaluating a backtracking regular expression against paths to log files while sorting

18. What does the chapter mean when it says that systems have inertia?
*a) A working system tends to keep working until acted on by an external force such as a change
b) A failing system tends to recover on its own once the load that triggered the failure passes
c) A large system takes longer to fail than a small one because faults propagate slowly
d) A system's error rate tends to drift upward gradually rather than change all at once

19. In what order does the chapter say to perform tests of competing hypotheses?
a) In order of how cheaply each test can be automated, so that results arrive as quickly as possible
b) In order of how recently each suspected component was changed, testing the most recent change first
*c) In decreasing order of likelihood, while considering the risk each test poses to the system
d) In order of how many hypotheses each test can rule out at once, largest first

20. What side effect does the chapter warn that turning on verbose logging can have during an investigation?
a) It can hide the original error, since the extra log lines push it out of the window of retained log data
*b) It can make a latency problem worse, leaving you unsure whether the problem or the logging caused it
c) It can trigger the alerting system, since the log volume itself is monitored as a metric with a threshold
d) It can change the code path taken, since debug builds are compiled with different options

21. In the chapter's example, why might pinging a database from your workstation give a misleading result?
*a) A firewall rule may allow access only from the application server's IP, so your ping fails anyway
b) The workstation may cache an old DNS entry, so the ping reaches a decommissioned server
c) The database may rate-limit pings from unknown hosts, so the test times out under load
d) The workstation may be on a faster network path, so the ping succeeds when the app's would not

22. In the App Engine case study, what convinced the investigators that the merge_join indexing theory was wrong?
a) Adding a composite index on the suspected datastore properties did not change the latency at all
b) The datastore team confirmed that the number of merge_join calls had not increased for the application
c) Dapper traces showed that the datastore RPCs were completing in a few milliseconds
*d) Requests for static content not served from the datastore were also much slower than before

23. Why does the chapter say experiments with negative results are conclusive?
a) They show that a hypothesis was poorly formed, so the team can discard the whole approach and start over
*b) They tell us something certain about production, the design space, or a system's performance limits
c) They eliminate the need for a postmortem, since nothing changed in the production system
d) They prove that a proposed design cannot work under any workload the system might ever be asked to face

24. Why does the chapter say that in production systems we can often find only probable causal factors rather than definitive proof?
a) Monitoring data is sampled and aged out, so the metrics needed to prove a cause definitively are rarely retained
b) Engineers rotate through on-call shifts, so no one person observes enough of the failure to prove its cause
*c) Multiple factors may only cause failure jointly, and reproducing the problem in production may not be an option
d) The postmortem process requires a fix before analysis, so the evidence is gone by the time it starts

END_GROUP
