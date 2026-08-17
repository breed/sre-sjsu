title: Week 2 Study Guide
template: templates/study-guide.html
published: true
kicker: Study Guide • Week 2
heading: Datacenters and Physical Infrastructure
tagline: The warehouse-scale computer — power, cooling, hardware, and what fails.

* What is a datacenter? Why is "a warehouse full of computers" both an accurate description and an understatement?
* What makes a warehouse-scale computer (WSC) fundamentally different from a rack of servers in a closet? Think about scale, homogeneity, and central management.
* Datacenter physical security is layered: perimeter, entrances, interior, datacenter floor, and exits. Why defense in layers rather than one strong barrier? What threat does each layer address?
* Define and distinguish: cluster, campus, and metro. What does each level share, and what does that sharing imply about failure?
* Trace the electrical path from the utility grid to a server: what roles do the high-voltage ingress and the power distribution center (PMDC) play?
* One megawatt can power about 1,000 US homes; datacenters start around 50 MW and some approach a gigawatt. What consequences does this energy density have for siting, cooling, and sustainability?
* What is Power Usage Effectiveness (PUE)? What does a PUE close to 1.0 tell you, and why do SREs treat it as a key metric?
* Why is cooling a first-class engineering concern in a datacenter rather than an afterthought? What are the main approaches?
* Why did the industry move away from proprietary, on-site servers toward massive clusters of homogeneous commodity hardware?
* Commodity hardware is often unreliable. How can you build a reliable service out of unreliable parts? Whose job does reliability become when the hardware won't provide it?
* Explain "cattle, not pets." How does this mindset change how you provision, name, repair, and retire servers?
* What is resource abstraction? How do hypervisors allow fractional allocation of compute and memory?
* Virtualization brings resource efficiency, isolation, and flexibility — and lets operators overcommit the hardware. What is overcommitment, and what risk does it introduce?
* List the failure domains from smallest to largest: machine, rack, power row (PMDC), datacenter, metro/WAN. For each, give an example failure and the standard mitigation.
* Why is a rack a meaningful failure domain? What single components can take out all ~40 servers in one?
* What does it mean to drain traffic away from a rack, a building, or a region? When is draining the right mitigation?
* For a metro or wide-area network failure (a cut subsea cable, a power-grid outage), why do mitigations shift to Anycast, globally-aware load balancing, and running in degraded mode?
* What is "shared fate"? Give an example of two components that appear independent but actually share a failure domain.
* What is the cluster architecture — the software that organizes the hardware? Why does the datacenter need it at all?
* What does it mean to represent physical infrastructure in software (infrastructure modelling)? Why must the model know about racks, power, and failure domains?
* From the required reading: how does the SRE book describe Google's production environment — machines versus servers, and the layers of software that turn hardware into a platform?
* From the required reading on energy and sustainability: what are the major consumers of power in a datacenter, and where do the big efficiency wins come from?
