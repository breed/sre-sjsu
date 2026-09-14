title: Network Topology Back-of-the-Envelope Calculations
points: 20
assignment_group: Assignments
submission_types: online_text_entry
published: true

**Topic:** Week 4: Communication: networking topology

**Weight:** Take-Home Exercise (20 points)

**Due:** Wednesday, September 16, 2026 at 1:00 PM. Submit your answers as a text entry in Canvas.

**Questions and issues:** post to [Discussion: Network Topology Back-of-the-Envelope Calculations](https://sjsu.instructure.com/courses/1632479/discussion_topics/5933624)

---

## 1. Architectural Foundations: Physical and Software-Defined Layers

The evolution of modern infrastructure represents a strategic transition from "static service management"—reliant on manual intervention and localized configurations—to "Cloud Native" architectures. This shift is driven by the requirement for planet-scale systems that are self-healing and scalable by design. The core philosophy of Site Reliability Engineering (SRE) is to treat operations as an engineering problem, ultimately "replacing the work of a human with software" to manage complexity at scale.

### Physical Layer Hierarchy

To maintain global availability, infrastructure is organized into a rigid hierarchy of failure domains. This structure allows SREs to isolate issues and manage resources with granular precision:

- **Metro:** A broad geographic region (e.g., The Dalles in Oregon) containing multiple campuses.
- **Campus:** A specific site within a Metro that houses multiple data centers connected by high-speed, low-latency local networking.
- **Datacenter (DC):** The physical building containing the power, cooling, and compute resources.
- **Cluster:** A logical grouping of machines within a DC.
- **Enclosure/Rack:** The physical cabinets housing server nodes.
- **Machine:** The individual node. A typical high-density server features 2 sockets, 64 cores per package, and multiple DDR4 DIMM slots.

### Comparative Analysis of Networking Layers

A Software-Defined Network (SDN) manages traffic across these physical layers to minimize "latency taxes":

- **Public WAN & Edge Nodes:** These manage customer-facing peering. By deploying Edge nodes and caches closer to the user, the system reduces the distance data must travel, mitigating transit latency.
- **Private WAN:** This internal backbone utilizes SDN and protocols like OpenFlow to prioritize internal traffic between data centers, maximizing the availability of and investment in private fiber.
- **Jupiter Fabric:** Within a cluster, the Jupiter Fabric employs a Clos topology to provide "any-to-any" connectivity. This non-blocking architecture ensures that any machine can communicate with another at full line rate, preventing internal congestion. While specific bandwidths like 1.3 Pbps serve as industry benchmarks for these fabrics, the primary goal is achieving massive bisection bandwidth to support microservice communication.

### Software-Defined Resilience

Physical components are inherently unreliable. SREs accept that hardware will fail—from "crimped cables" to failed disks—and instead focus on "building reliable systems using unreliable components". This software-defined approach allows the system to automatically route around physical failures, ensuring the infrastructure remains self-healing without requiring manual hardware swaps to maintain service.

## 2. The Request Lifecycle: Mapping Steps 1–8

Mapping the "request lifecycle" is a strategic necessity for SREs. By evaluating every hop, engineers can identify points of congestion and quantify the "latency taxes" that degrade user experience.

1. **DNS & VIP Mapping:** The lifecycle begins with the user's intent. DNS directs the request to a Virtual IP (VIP) at the nearest network Edge.
2. **ECMP Routing:** Equal-Cost Multi-Path (ECMP) routing selects the most efficient physical path to the frontend.
3. **Maglev (L4 Load Balancing):** A high-throughput, RAM-based load balancer. It utilizes Consistent Hashing to ensure that traffic is distributed stably across backends even if specific nodes fail, preventing massive connection reshuffling.
4. **Google Frontend (GFE – L7 Proxy):** The GFE terminates SSL/TLS and performs protocol translation (e.g., HTTP/3 to RPC). This serves as the system's external interface.
5. **Jupiter Cluster Fabric:** The request enters the data center and traverses the Jupiter Fabric, benefiting from any-to-any connectivity to reach the service cluster.
6. **Borg Task Scheduling:** A software-defined scheduler (Borg) identifies a healthy "Google SRE imageserver" instance with available capacity.
7. **Backend Processing:** The application logic is executed.
8. **Direct Server Return (DSR):** On the egress path, the response—which is typically much larger than the request—is sent directly from the backend server to the user, bypassing the load balancer.

Standard routing fails at this scale because it cannot handle the sheer connection volume or the dynamic nature of planet-scale traffic.

## 3. Back-of-the-Envelope Math: Fermi Estimations for SREs

SREs utilize mathematical modeling (Fermi estimations) to move architectural decisions from intuition to data-driven justification.

### Inbound/Outbound Asymmetry (The Case for DSR)

**Given:**

- Throughput: 2,000,000 Requests Per Second (RPS).
- Inbound request size: 1 KB.
- Outbound response size: 10 KB.

**Implementation:**

- Inbound Path: 2,000,000 × 1 KB = 2 GB/s.
- Outbound Path: 2,000,000 × 10 KB = 20 GB/s.
- Total Throughput: 22 GB/s.

**Evaluation:** A traditional load balancer processing both paths would require 22 GB/s of capacity, likely exhausting the Network Interface Card (NIC) and creating a bottleneck. By implementing Direct Server Return (DSR), the load balancer only handles the 2 GB/s inbound path, effectively increasing its capacity by 11× and preventing egress NIC exhaustion.

### RAM Connection Tracking Table Calculation

**Given:**

- Traffic: 2,000,000 RPS.
- Connection Duration: 10 seconds.
- IPv4 record size: 64 bytes (standard industry estimate).
- IPv6 record size: 128 bytes (standard industry estimate).

**Implementation:**

- Active Connections: 2,000,000 × 10 = 20,000,000 concurrent records.
- IPv4 Memory Requirement: 20,000,000 × 64 bytes = 1.28 GB.
- IPv6 Memory Requirement: 20,000,000 × 128 bytes = 2.56 GB.

**Conclusion:** These mathematical results dictate physical capacity planning (CPU, Disk, Net). Hardware must be selected with sufficient RAM to track these connections without saturating system resources.

## 4. Failure Domains, Latency Taxes, and SRE Mitigations

SREs accept that failures are inevitable. The objective is to limit the blast radius to maintain high availability.

### Critical Failure Scenarios

- **Gray Failures (e.g., crimped cables):** Components that are neither fully functional nor fully offline. Finding these requires observability and distributed tracing to localize the bottleneck in the chain.
- **Cascading Failures:** A failure in one service that overwhelms its dependencies. The Google 2020 authentication collapse saw a dependency failure lead to "500" errors propagating across Gmail, YouTube, and Drive.
- **Software Update Failures:** Demonstrated by the CrowdStrike 2024 "Big Blackout." The mitigation is canary deployment, pushing updates to a minimal percentage of users to limit the blast radius.
- **Internal Dependency Outages:** If a site loses access to a global lock service, it may go offline to prevent data corruption. Modeling these "network splits" is vital for resilience.

### SRE Mitigation Strategies

- **Hashing Stability:** SREs differentiate between standard 5-tuple hashing and Consistent Hashing. Consistent Hashing (used in Maglev) ensures that if a backend fails, only a fraction of connections are re-mapped, preserving stability.
- **Protective Mechanisms:**
    - *Circuit Breakers:* Stop requests to a failing service to allow for recovery.
    - *Rate Limiting:* Protects against surges, such as the [July 2024 Microsoft Azure DDoS response failure](https://nsfocusglobal.com/breaking-news-microsoft-azure-faces-service-disruption-amidst-ddos-attack/), where an error in the implementation of Azure's DDoS defenses amplified the impact of the attack rather than mitigating it.
    - *"Bad Minute" Approach:* Measuring the percentage of "good minutes" vs. "bad minutes" to create more resilient composite SLOs.
- **Cultural Mitigations:** Blameless post-mortems and psychological safety (Edmondson) are essential tools. They transform errors into learning assets by focusing on system failures rather than human blame.

Reliability is balanced against innovation via error budgets—the mathematically defined margin of instability that a system can tolerate before deployments must stop.

## 5. Questions to Answer and Submit

Submit your answers to all five questions below as a Canvas text entry.

### Conceptual Questions

1. Evaluate the relationship between "toil" and "self-healing" systems. How does the SRE philosophy of "software replacing human work" directly impact the reduction of operational load?
2. Differentiate between the mitigation of a "gray failure" and a "hard failure." Why is distributed tracing required for the former but not necessarily the latter?
3. Synthesize how Infrastructure as Code (IaC) acts as a protective mechanism against the configuration errors observed in the Microsoft Azure DDoS response failure. (Reference: NSFOCUS, "Breaking News: Microsoft Azure Faces Service Disruption Amidst DDoS Attack," *NSFOCUS*, Aug. 1, 2024. [Online]. Available: [nsfocusglobal.com](https://nsfocusglobal.com/breaking-news-microsoft-azure-faces-service-disruption-amidst-ddos-attack/). Microsoft's post-incident review is tracking ID KTY1-HW8 in the Azure status history.)

### Quantitative Questions

Show your work: state your assumptions and units at each step, not just the final number.

1. **Modeling RAM Requirements**
    - *Scenario:* A new cluster expects 5,000,000 RPS with an average connection duration of 15 seconds.
    - *Requirement:* Calculate the number of active connections. If each IPv6 record (with metadata) requires 150 bytes, model the total RAM required for the tracking table.
2. **Evaluating DSR Utility**
    - *Scenario:* A service handles 500,000 streams with 2 KB inbound requests and 2 MB outbound responses.
    - *Model:* Calculate the inbound vs. outbound throughput. Evaluate why a traditional load balancer's NIC would fail to sustain the return path without DSR.

---

*The SRE serves as a bridge between development and operations. By applying software engineering principles to infrastructure and utilizing mathematical models to guide architectural decisions, the SRE ensures that digital services remain resilient in the face of planet-scale complexity.*
