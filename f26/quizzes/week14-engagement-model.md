Quiz Title: SRE Engagement Model Quiz
Quiz description: This is a graded quiz that must be done on your own. You are allowed to use the book from class, but no online resources, no notes from others, and no answers from others.

shuffle answers: true

GROUP
points per question: 10
pick: 10

1. According to the chapter, what two-fold goal do SRE principles aim to achieve?
a) Reduce infrastructure cost while keeping every service inside its error budget at all times
*b) Maximize the engineering velocity of developer teams while keeping products reliable
c) Eliminate all operational work while ensuring every launch passes a readiness review
d) Keep developers out of on-call rotations while giving SREs full control over releases

2. Why does the chapter say the microservices movement makes the limits of the SRE model more acute?
a) Microservices fail independently, so SREs must write a separate postmortem for each one
b) Microservices need more monitoring, so an SRE team spends all of its time tuning alerts
c) Microservices change frequently, so SREs cannot keep a readiness review up to date
*d) A small company can easily have more microservices than a single SRE team can handle

3. Why does the chapter recommend SRE engagement during the architecture and design phase?
*a) Fixing architectural mistakes gets harder later, so early input avoids costly redesigns
b) Developers cannot begin coding until an SRE has approved the design and signed off on it
c) SRE must set the service's SLO before any code exists so design decisions can be graded
d) Capacity planning must be finished before development so hardware can be ordered in time

4. What does the chapter mean by "productionizing" a service during active development?
a) Rewriting the service in the tech stack that the SRE team already supports and fully understands
b) Moving the service into the production network so that developers can test with real users
*c) Getting it ready for release with capacity planning, redundancy, load balancing, and monitoring
d) Freezing the feature set so that the readiness review can be based on a stable codebase

5. Why does the chapter strongly recommend defining SLOs before general availability?
a) So the SRE team can refuse to take the pager if the developers miss the planned launch date
*b) So the teams have an objective measure of reliability and can still withdraw the product
c) So the error budget can be spent entirely on the launch without penalizing the developers
d) So the capacity model can be validated against real traffic before the first Beta users arrive

6. During limited availability, why should incident response be shared between developers and SRE?
a) Because SREs are not yet on call, so developers must cover the pager until GA is reached
b) Because the readiness review requires developers to demonstrate they can run the service
c) Because sharing halves the operational load, letting SREs return to engineering projects
*d) Because developers gain operational experience while SREs learn how the service works

7. After general availability, why should the developer team keep fielding some operational work?
*a) So they do not lose perspective on the operational and incident response side of the service
b) So the SRE team can be reduced in size once the service has passed its readiness review
c) So the developers can review and approve every production change before SRE is allowed to apply it
d) So the error budget is charged to the developer team rather than to the SRE team's account

8. What does the chapter say about SRE staffing when a service enters the deprecation phase?
*a) SRE is effectively supporting two full systems, so headcount should be adjusted accordingly
b) SRE hands the old system back to developers, so the SRE team can shrink by about half
c) SRE stops all work on the old system, so its entire effort moves over to the replacement service
d) SRE staffing is unchanged, since the old system needs the same attention it always did

9. What did Abuse SREs teach the Ares team about the easiest way to launch a new service when you already run large distributed services?
a) Build the service on a separate stack so that a failure in it cannot spread to existing services
b) Launch it first to internal users only so that the readiness review can be based on real traffic
*c) Minimize the additional cognitive load it imposes by keeping systems as homogeneous as possible
d) Assign it a dedicated SRE from the start so production details never distract the developers

10. How do SRE incentives differ from those of a developer team, according to the chapter?
a) SRE cares about performance and efficiency, while developers care mainly about availability
b) SRE is measured on the number of incidents, while developers are measured on launches shipped
c) SRE is rewarded for reducing headcount, while developers are rewarded for growing their team
*d) SRE mainly favors the long-term viability of the service over launching new features

11. When SRE promises to "support you in releasing as quickly as is safe," what does "safe" generally imply?
a) That a Production Readiness Review has been completed for the release
*b) That the service stays within its agreed error budget for the period
c) That the release goes out during hours when the on-call engineer is awake
d) That a developer is included in the on-call rotation for the release

12. What should developers commit to in return for SRE supporting their release velocity?
a) Attending the SRE team's weekly on-call handoff meeting so they can hear about every single incident
b) Writing the runbook for each new feature before it can be enabled in production
*c) Dedicating a reasonable share of engineering time to fixing and preventing reliability problems
d) Letting SRE veto any feature launch that would introduce a new dependency or data store

13. What does the chapter advise about responsibilities such as test restores in a distributed SRE team?
a) Lock each responsibility to the location that is best at it so execution quality stays high
b) Give every responsibility to the largest location so that smaller sites can focus on on-call
c) Assign responsibilities to whichever site is awake, since time zones decide who is available
*d) Rotate or share them between locations rather than locking one to a single site for years

14. Which principle does the New York Times SRE team emphasize about changing an application?
*a) The application owners, not the SREs, are directly responsible for making changes to it
b) The SREs make all production changes so that the developers can focus on new features
c) Changes are made only by whichever team happens to be on call when they are requested
d) Changes require a written proposal approved by the managers of both teams beforehand

15. What is the point-in-time assessment the New York Times adopted from Google's CRE team?
a) A load test run against the application before kickoff to establish a performance baseline
b) A review of the SRE backlog to decide which engagement will deliver the most value this quarter
*c) A walk through a maturity matrix with the product team's leads, scoring areas of concern to SRE
d) A survey of the developers asking how many hours per week they spend on operational work

16. What is the long-term goal of every SRE team at Google, as stated in the chapter?
a) To take over all of the operational work so that developers never have to carry a pager again
*b) To optimize operations until ongoing human work is unneeded, then move to the next engagement
c) To grow the SRE team until it matches the developer team in both headcount and scope
d) To lower the service's SLO gradually until it matches what users can actually notice

17. Which of the following is one of the principles of cooperation the chapter says teams should agree upon?
a) A shared code review queue so that SREs approve every single change to the service's source tree
b) A single manager for both teams so that priorities can be set by one person alone
c) A promise that SRE will never page a developer outside of normal business hours
*d) An agreed-upon quarterly error budget that determines release velocity and safety parameters

18. In a stable environment, what may the absence of a roadmap for an SRE team signal?
a) That the developer organization is changing too quickly for long-term planning to work
*b) That the team could merge with another, hand work back to developers, expand scope, or dissolve
c) That the SRE team is overloaded with operational work and urgently needs additional headcount
d) That the service has reached its reliability target and the SLO can now be safely relaxed

19. Why should SREs meet periodically with other SRE teams that send traffic to their service or provide its infrastructure?
*a) So they can escalate confidently and quickly during outages because expectations are already set
b) So they can share a single on-call rotation and reduce the number of pages each engineer gets
c) So they can agree on a common tech stack and migrate all of their services onto it together
d) So they can pool their error budgets and spend them jointly on launches that span both teams

20. What is the purpose of the quarterly "state of production" talk SREs give to product development leadership?
a) To report which developers caused incidents so leadership can adjust their performance reviews
b) To request additional SRE headcount by showing how much operational work still remains
*c) To help leadership understand where to invest resources and how SRE is helping the product
d) To announce the next quarter's feature freeze and the dates of the reliability hackathon

21. What does the chapter recommend when a service is well within its SLO and has ample error budget left?
a) Tighten the SLO so that the spare error budget is not wasted on unnecessary risk
*b) Use the spare error budget to increase feature velocity rather than over-invest in the service
c) Bank the unused error budget so that it can cover a larger outage in a later quarter
d) Redirect SRE effort toward overprovisioning so that the current reliability margin can be preserved

22. Which characteristics let limited SRE resources scale to many services, according to the chapter?
a) Services that each have a dedicated on-call developer, an SLO, and a published runbook
b) Services that receive little traffic, change rarely, and have no external dependencies
c) Services that run in the same datacenter, share a database, and sit behind one load balancer
*d) Services in a single product, built on similar tech stacks, by the same or a few related teams

23. Why does the chapter recommend organizing SRE teams by technology rather than by developer reporting structure?
*a) To prevent churn in SRE teams when the developer organization reorganizes
b) To ensure each SRE team reports to the same manager as its developer team
c) To let SRE teams choose which products they will support each quarter
d) To keep every SRE team below the 10% SRE-to-developer staffing ratio

24. When a single SRE team has too many services, what does the chapter prefer over building new teams from scratch?
a) Handing the least important services back to their developer teams right away
b) Merging the team with a neighboring SRE team so that the load is spread across many more people
*c) Sharding the existing team into multiple teams to transfer culture and grow existing leadership
d) Hiring an external operations team to take over the routine work for the extra services

END_GROUP
