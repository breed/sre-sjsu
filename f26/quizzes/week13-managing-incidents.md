Quiz Title: Managing Incidents Quiz
Quiz description: This is a graded quiz that must be done on your own. You are allowed to use the book from class, but no online resources, no notes from others, and no answers from others.

shuffle answers: true

GROUP
points per question: 10
pick: 10

1. What is the difference, according to the chapter, between resolving an incident and managing one?
a) Resolving means finding the root cause of the fault, while managing means writing the postmortem afterward
b) Resolving means paging the right on-call, while managing means tracking the bug until it closes
*c) Resolving means mitigating impact or restoring service, while managing means coordinating responders
d) Resolving means rolling back the release, while managing means approving the customer statements

2. What is the basic premise of incident management as the chapter describes it?
*a) Respond to an incident in a structured way agreed on before disaster strikes, so the team can focus on resolving it
b) Respond to an incident with the most senior engineer available, so the team can defer to a single expert's judgment
c) Respond to an incident by first writing a bug and a postmortem outline, so the team has a record from the start
d) Respond to an incident only after impact is confirmed by customers, so the team avoids wasting effort on false alarms

3. Which list gives the basic principles of incident response named in the chapter?
a) Page every dependent team, freeze all releases, assign blame promptly, and escalate to leadership at once
b) Find the root cause first, keep the responder count small, avoid customer statements, and close the bug quickly
c) Rotate the on-call hourly, use a single tracking bug, wait for business hours, and rely on automated recovery
*d) Maintain a clear line of command, define roles, keep a working record as you go, and declare incidents early

4. Where did the Incident Command System that Google's and PagerDuty's frameworks build on originate?
a) With hospital emergency rooms in the 1980s as a way to triage patients during mass casualty events
*b) With firefighters in 1968 as a way to manage wildfires, later adapted by companies for system failures
c) With telephone network operators in the 1970s as a way to restore service after switching outages
d) With NASA mission control in the 1960s as a way to coordinate specialists during problems in spaceflight

5. What are the "three Cs" that incident response frameworks share as goals?
a) Cause, correction, and closure of the incident
*b) Coordinate, communicate, and maintain control
c) Capacity, canarying, and containment of faults
d) Collect, classify, and correlate the alerts

6. How does IMAG arrange the Incident Commander, Communications Lead, and Operations Lead?
a) All three are peers who vote on each decision, with the IC breaking ties when the other two disagree
b) The OL leads the response and the IC and CL report to the OL, since operations does the actual fixing
c) The CL leads the response since communication is the goal, with the IC and OL reporting to it
*d) The IC leads the response and the CL and OL report to the IC, forming a hierarchy of the roles

7. When disaster strikes, who typically steps into the Incident Commander role, and what roles does the IC hold by default?
*a) The person who declares the incident, and the IC assumes every role that has not yet been delegated
b) The most senior SRE on the team, and the IC holds only the command role while others take all the rest
c) The developer on-call for the service, and the IC holds the Ops Lead role until a manager arrives
d) The manager of the affected service, and the IC holds the Communications Lead role permanently

8. What is the main job of the Communications Lead during an incident?
a) Applying operational tools to mitigate or resolve the incident while the IC coordinates the responders
b) Deciding which mitigation to attempt next and assigning owners to each option under consideration
*c) Serving as the public face of the response team, giving periodic updates and managing inquiries
d) Recording every command run during the incident so the postmortem timeline can be rebuilt

9. In the Google Home case study, why does the chapter say that the developers rallying over the weekend was both good and bad?
a) Their input was valuable, but weekend work is unpaid and Google's policy forbids it outright
b) Their input was valuable, but by working outside the bug tracker they lost the record the postmortem needed
c) Their input was valuable, but the developers were less familiar with the system than the on-call SREs were
*d) Their input was valuable, but incident management should not rely on the heroic efforts of individuals

10. What order does Google aim for when handling an incident, according to the review of the Google Home case?
*a) First stop the impact of the incident, then find the root cause, unless the cause happens to surface early
b) First find the root cause of the incident, then stop the impact, so that the fix is permanent from the start
c) First write the postmortem outline, then stop the impact, so that no detail is lost during mitigation
d) First notify customers of the incident, then find the root cause, so that support tickets stop arriving

11. According to the chapter, what does declaring an incident early ensure?
a) That the release is automatically rolled back, that the bug is filed, and that leadership is paged immediately
b) That the on-call is relieved of duty, that a manager takes over, and that the postmortem is started early
*c) That miscommunication is prevented, that resolution comes sooner, and that the relevant teams are looped in earlier
d) That customers receive refunds, that the quota is raised, and that the rollout is paused for the weekend

12. What is the point of the "war room" the chapter describes as part of IMAG's centralized communication?
a) To isolate the Incident Commander from interruptions so that decisions can be made without distraction
*b) To gather all the responders in one place, physical or virtual, and communicate in real time
c) To give customer support a room where they can draft statements without hearing raw debugging
d) To keep the debugging record in a single tracking bug so that nothing is lost after the incident

13. How does PagerDuty run its Failure Friday exercises?
*a) A nominated IC, usually someone training for the role, acts as a real IC while failures are injected
b) A permanent company-wide IC leads every time, and engineers try unfamiliar tools to broaden their skills
c) A randomly chosen customer support engineer leads, and participants avoid the usual incident jargon
d) A senior SRE leads and picks the failure in secret, and participants must guess which system broke

14. In the GKE CreateCluster case study, what turned out to be the actual root cause?
a) A corrupt image on DockerHub that the certificate signer pulled directly from the public registry
b) A network partition in the Europe-West region that blocked certificate signing requests to the cluster master
c) A bad release that morning that changed the fetch path for the certificate signer's container image
*d) A corrupt image in the GCR mirror's European storage, which clusters were pulling from instead of DockerHub

15. What does the chapter mean by a generic mitigation?
a) A permanent fix that a team applies after the postmortem identifies the underlying root cause
*b) An action first responders take to alleviate pain before the root cause is fully understood
c) A change to monitoring that makes the same failure visible earlier the next time it occurs
d) A request for more quota that stops the immediate errors while the team debugs the client

16. What caveat does the chapter attach to generic mitigations such as rollback or draining a region?
a) They only work when the root cause is fully understood, so they cannot be used early in an incident
b) They require rebuilding binaries, so they usually take longer than a precise fix for the problem
*c) They are blunt instruments that may cause other disruptions, but they can be put in place quickly
d) They are safe enough to automate completely, so responders never need to decide when to apply them

17. According to the chapter, what do you need to know in order to mitigate an incident?
*a) Only the location of the root cause, not a full understanding of its details
b) The complete root cause, verified by reproducing the failure in a test environment
c) Which release introduced the fault, confirmed by comparing timestamps against alerts
d) The exact set of customers affected, so that the mitigation can be scoped to them alone

18. When does the chapter say the right time is to create general-purpose mitigation tools, and where can ideas for them come from?
a) During the incident, from the responders who see firsthand which tools are missing
b) During the postmortem meeting, from the action items that the team agrees to complete
c) Right after the incident, from the IRC logs and working documents the responders kept
*d) Before an incident occurs, from browsing postmortems for tools that would have helped

19. With mitigation as the top priority, in what order should an active incident be addressed?
a) Find the root cause, assess the impact, mitigate the impact, then fix the cause and write a postmortem
b) Mitigate the impact, assess the impact, find the root cause, then fix the cause and write a postmortem
*c) Assess the impact, mitigate the impact, find the root cause, then fix the cause and write a postmortem
d) Assess the impact, find the root cause, mitigate the impact, then fix the cause and write a postmortem

20. In the lightning strike case study, why did the Persistent Disk SRE on-call keep the Incident Commander role?
a) Because the datacenter team lacked an on-call rotation that could take command of the response
*b) Because that team had the best visibility into customer impact among the teams involved
c) Because IMAG requires the IC to be from the team that owns the hardware that failed
d) Because GCE SRE was fully occupied with migrating VMs and had no one free to command

21. What is Disaster Recovery Testing (DiRT) at Google?
a) A review of every postmortem from the previous quarter to rank the most likely future outages
b) A yearly audit of backup generators and batteries to confirm they survive power grid events
c) A rotation in which SREs spend a week shadowing datacenter technicians to learn recovery steps
*d) A company-wide controlled emergency, not impacting customers, that teams respond to as if real

22. Why did PagerDuty rotate on-call engineers and the Incident Commander every four hours during its NTP incident?
*a) To let engineers rest and to bring new ideas into the response team
b) To satisfy a policy that limits on-call shifts to four hours at most
c) To give every engineering team a turn at commanding a real production incident
d) To keep any single engineer from making a config change without review

23. How do PagerDuty's conference calls and Slack channel divide the work during a major incident?
a) Debugging happens on the call, and Slack is used only to page additional responders into the incident
*b) Decisions are made on the call, and outcomes are recorded in Slack, which serves as the scribe's ledger
c) Customers are updated on the call, and Slack carries the private discussion among the subject-matter experts
d) Leadership is briefed on the call, and Slack is where the IC assigns roles and tracks each mitigation option

24. What does the chapter say happens if you fail to acknowledge an incident, or forget to call off the response after it is resolved?
a) People will file duplicate bugs, or they will keep paging the on-call for an issue that is already fixed
b) People will escalate to leadership directly, or they will start their own uncoordinated investigations
*c) People will assume nothing is being done, or they will assume the incident is still ongoing
d) People will lose trust in the status page, or they will ignore the next announcement that is sent

END_GROUP
