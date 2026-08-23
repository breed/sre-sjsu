title: Week 4 Study Guide
template: templates/study-guide.html
published: true
kicker: Study Guide • Week 4
heading: Communication — Networking Topology
tagline: How planet-scale networks work — subsea cables, Clos fabrics, load balancing, and software-defined control.

* What roles do subsea cables and points of presence (PoPs) play in a planet-scale network? Why does geography still matter in a "cloud"?
* Why do classic crossbar switches scale poorly? What happens to cost and complexity as the number of ports grows, and why does that rule them out at datacenter scale?
* What is a Clos network? How does it build a large non-blocking fabric out of many small commodity switches, and what does the extra path diversity buy you when a switch fails?
* Define bisection bandwidth. Why is it the headline number for a datacenter fabric, and why do microservice architectures demand "any-to-any" connectivity at full line rate?
* Distinguish the three networking layers: the public WAN with edge nodes, the private WAN between datacenters, and the Jupiter fabric within a cluster. What traffic runs on each, and why keep them separate?
* Walk the life of a network request end to end: DNS resolves a hostname to a Virtual IP, the packet travels via the ISP to an edge PoP, ECMP routes it to a Maglev L4 load balancer, the GFE terminates TLS and translates the protocol, the request crosses the Jupiter fabric to a backend task, and the response returns by Direct Server Return. Draw the diagram from memory.
* What does DNS load balancing decide, and what is a Virtual IP? Why is the answer different for users in different places?
* What is Equal-Cost Multi-Path (ECMP) routing, and what problem does it solve?
* What does an L4 load balancer like Maglev do? Contrast standard 5-tuple hashing with consistent hashing: when a backend dies, what happens to existing connections under each scheme?
* What happens at the Google Frontend (GFE)? Why terminate SSL/TLS and translate protocols at the edge of the system instead of in every backend?
* Requests and responses are asymmetric — a 1 KB request may fetch a 10 KB image. What problem does this create for a load balancer that proxies both directions of the traffic?
* Explain Direct Server Return (DSR). For 2,000,000 requests/sec with 1 KB requests and 10 KB responses, compute the inbound and outbound bandwidth, and show why DSR is a mathematical mandate rather than an optimization.
* The "SRE Fermi shortcut" uses 10 bits per byte instead of 8. Why deliberately overestimate, and what real overhead does the buffer account for?
* Use Little's law (L = λW) to size a load balancer's connection-tracking table: 2,000,000 requests/sec with 10-second connections. How much RAM do the IPv4 and IPv6 tables need, and is memory actually the bottleneck on a 32 GiB machine?
* Experiment: run `traceroute` to sites hosted on different continents and `ping` each one. How many hops and how much latency separate you from each? Compare the round-trip times against the speed-of-light minimum for the distance.
* What is a software-defined network (SDN)? What is the control plane, what is the data plane, and what does separating them buy you?
* Trace the OpenFlow pipeline from lecture: OpenFlow Agents collect and export metrics, OpenFlow Controllers compute optimal global paths, controllers push flow tables down to the switches, and bare-metal switches forward packets at line rate using the precomputed paths. Why does each stage live where it does?
* Why can a centralized controller with a global view of topology and demand make better traffic-engineering decisions than routers each running a distributed protocol with a local view?
* What latency taxes do edge PoPs and caches remove? Why does serving content close to the user matter even when the backbone is fast?
* What are the failure domains of a network? Give an example failure and mitigation at each level: a cable, a switch, a fabric, a PoP, a metro.
* What is a gray failure — for example, a crimped cable that corrupts some packets? Why is it harder to handle than a machine that is simply dead, and what tooling do you need to localize one?
* What is a cascading failure? Walk through how a single dependency failure — like the 2020 Google authentication outage — propagated "500" errors across Gmail, YouTube, and Drive.
* The CrowdStrike 2024 outage was triggered by a software update pushed everywhere at once. How does a canary deployment limit the blast radius of a bad update?
* What do circuit breakers and rate limiting each protect against? Where in the request path would you put them?
* What does graceful degradation look like for a network? When a subsea cable is cut or a region loses power, what can Anycast, globally aware load balancing, and degraded mode still deliver?
* From the required reading on WSC networking: how does networking inside a warehouse-scale computer differ from the public internet in bandwidth, latency, and cost, and what topology has the industry converged on?
* From the required reading on Google's move to SDN: why did Google conclude that traditional distributed routing protocols could not meet the needs of its private WAN?
* From the required reading on OpenFlow: what does OpenFlow let researchers and operators do with commodity switches that closed, vendor-controlled switches prevented?
