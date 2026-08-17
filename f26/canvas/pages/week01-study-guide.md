title: Week 1 Study Guide
template: templates/study-guide.html
published: true
kicker: Study Guide • Week 1
heading: Introduction to Site Reliability Engineering
tagline: What SRE is, why it exists, and the vocabulary we will use all semester.

* How would you define Site Reliability Engineering in your own words? What happens when you combine operations with software engineering?
* SRE draws on three engineering disciplines: systems engineering, software engineering, and safety engineering. What does each one contribute to the practice?
* Contrast traditional operations with modern SRE along each of these dimensions: incentives, approach to scaling, core responsibilities, and incident management.
* What does sub-linear scaling mean — supporting more services with fewer people — and why is it essential for a planet-scale system?
* Studies estimate that 40% to 90% of software's total cost is incurred *after* launch. Why does this fact motivate treating operations as a software engineering problem?
* What is toil, and how does the automation flywheel turn time spent on automation into more time for engineering?
* Why is psychological safety a foundation of SRE culture? How does it enable people to contribute ideas, challenge the status quo, and learn from failure?
* What is a blameless postmortem? Why does removing blame produce better postmortems — and more reliable systems?
* Leslie Lamport said: "A distributed system is one in which the failure of a computer you didn't even know existed can render your own computer unusable." What point is he making about distributed systems?
* Beyond having multiple components, what does distributing a system buy you (scalability) and what does it cost you (distinct failure modes)?
* Define each of these terms and use it in a sentence about a real service: cloud, production, service, observability, scalability.
* What are microservices, and why do they keep coming up in discussions of reliability?
* What is CI/CD (continuous integration / continuous delivery), and how does it relate to releasing software reliably?
* What is incident management, and how does the SRE approach differ from reactive "firefighting"?
* What are the four golden signals of monitoring from the SRE book? For each one — latency, traffic, errors, saturation — explain what it measures and why you would alert on it.
* Explain graceful degradation: how can a system remain useful even under duress? Give a concrete example.
* What is defense in depth as a design principle, and how does designing to protect differ from reacting to failure?
* Why do SREs say resiliency must be a first-class design element rather than something bolted on later?
* Site Reliability Engineers anticipate failure modes at every level — hardware, software, even entire datacenters. Why is "everything fails eventually" the starting assumption for system design?
* From the required reading: what were the key problems with the traditional sysadmin model that led Google to invent SRE?
* From the required reading on automation: what is the value hierarchy of automation, and why is a system that needs no manual intervention the ultimate goal?
* From the required reading on postmortem culture: what makes a postmortem effective, and what signals tell you an organization has a healthy postmortem culture?
