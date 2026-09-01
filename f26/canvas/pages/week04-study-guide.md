title: Week 4 Study Guide
template: templates/study-guide.html
published: true
kicker: Study Guide • Week 4
heading: Networking
tagline: How a warehouse-scale computer moves packets — from the host NIC through Clos fabrics and optical circuit switches to the WAN.

**Required reading:** *The Datacenter as a Computer: Designing Warehouse-Scale Machines*, 4th ed., Chapter 6 "WSC Hardware: Computing Building Blocks", [Section 6.4 "Networking"](https://link.springer.com/content/pdf/10.1007/978-3-031-99489-0_6), pp. 143–153.

* The section opens by calling the networking subsystem "fundamental" to WSC design. At which levels — rack, cluster, data center, campus, region — does a WSC behave as a distributed system, and what does the network have to do at each level?
* Trace the journey of a packet from an application running in a VM to the wire. What does the host networking stack do, what does the NIC or smartNIC add to the data before it leaves, and what are the three kinds of destination the reading describes?
* List the requirements the reading places on host networking (throughput, low tail latency, traffic shaping, OS bypass, line-rate encryption, QoS, congestion control, debuggability) and the extra requirements public clouds add. Contrast the onload and offload approaches to meeting them: what does each use, and why are they complementary?
* What is the key tenet of Google's IPU approach? What work does the "server control plane" do, and why does the reading say that list keeps growing?
* Server control and virtualization overhead can burst to more than half of a machine's compute. Why is provisioning for the peak untenable, why is throttling near the average also unacceptable, and what security risk comes from running the control plane on the same cores as customer workloads?
* In the IPU-based server architecture, what does the DC-SCM provide, what does "root of trust" mean, and how does the IPU's PCIe switch let Google deploy off-the-shelf CPUs and I/O devices without compromising isolation? What two benefits does the reading attribute to running the control plane on the Titanium IPU's physically separate offload compute complex?
* Why can't we buy or build an arbitrarily large switch? What physical limits cap per-chip capacity, and roughly where did those limits stand in 2024?
* Explain how a Clos (fat-tree) network is built from k-port switches. How are a leaf switch's ports split, how many spine switches are there, how many distinct paths connect any two leaf switches, and how is the idea applied recursively — chips into a chassis, chassis into a block — to build a fabric like the one in Figure 6.24?
* With k-port switches, how many servers can a three-stage fat tree support at full throughput, and how many switches does it take? Count the ports on a path through a single-stage network versus a three-stage network, and explain why the cost per connected server grows with the size of the cluster.
* Experiment: write a short program that takes the switch radix k and an oversubscription ratio and prints the number of servers supported, the number of switches, the switch ports per server, and the per-server bandwidth when every server transmits at once. Run it for k = 16, 32, 64, and 128 at 1:1, 2:1, and 3:1.
* Why do optics represent the largest single cost item in a modern data center network? How do designers cut that cost with reach-specific optics, and what did Google's first Saturn interconnect do differently?
* What is oversubscription, and why is it applied "north" of the top-of-rack switch rather than inside the rack? Work through the reading's example — a 64-port switch with 200 Gbps ports, 48 servers, and 16 uplinks. What ratio results, what can each server still burst to, and what can it average when all servers send at once?
* Describe the structure of Google's Jupiter fabric: what kind of switch chips it used, what the Centauri chassis was, how a ToR was configured, and what bisection bandwidth the fabric delivered.
* What is a Middle Block, and how do aggregation blocks and spine blocks scale the fabric beyond a single ToR? How does Jupiter provide external connectivity, what rule of thumb sets the bandwidth reserved for it, and what do Fabric Border Routers connect?
* Why do HPC supercomputers traditionally use proprietary interconnects with very low latency and a global address space, and why are Ethernet variants and Infiniband now displacing them?
* Why must a WSC network evolve from 40 Gbps to 400 Gbps without turning down the services it hosts, and why does the uniform spine layer of a Clos topology make that hard?
* Explain how an optical circuit switch works: what the two MEMS mirror arrays do, how a beam reaches output port (x, y), and why collimation must be so precise. Why is an OCS oblivious to protocol, wavelength, and speed, and what does that mean for upgrades and for mixing port speeds?
* How does an OCS layer let the spine be removed from the data center network? Compare adding an aggregation block with and without an OCS — what does "re-striping" the Clos mesh involve?
* What is topology engineering? Walk through the reading's example of an ML training run whose "elephant flows" span two aggregation blocks.
* Why is copper used wherever possible, and why is it now confined to links inside a rack? What is an active optical cable, why is it cheaper than an optical transceiver, and where is it used?
* Why are optic modules pluggable, and how does the choice between short-reach parallel-fiber optics and wavelength division multiplexing depend on distance and on whether the link passes through an OCS?
* Experiment: find a vendor data sheet for 400 Gbps QSFP-DD modules and compare the reach and price of direct-attach copper, an active optical cable, short-reach parallel-fiber optics, and a WDM module. Which would you choose for each hop in Figure 6.24, and why?
* What is a Storage Area Network, and why might a smaller special-purpose network be cheaper than carrying storage traffic on the main fabric? How did FibreChannel give way to converged Ethernet (FCoE, iSCSI, NVMe), and how do Google's Colossus RPCs and AWS's SRD differ from both?
* Why has traffic between ML accelerators become a major source of network load? Compare the bandwidth per chip of TPUv5 ICI and H100 NVLink with their compute, and explain why these interconnects resemble a shared-memory interconnect more than an Ethernet network.
* What limits the size of an accelerator pod, and why do large training runs need a separate inter-pod network? Why is the servers' own NIC traffic kept off that network?
* Why is Google's WAN an order of magnitude bigger than those of other cloud providers? What must a private WAN handle, which techniques does it use to do so, and what is an SDN-based peering edge designed to enable?
* Experiment: run `traceroute` (or `mtr`) to a Google service and to a site on another continent. Identify where your packets enter a provider's private network and count the hops that follow. How does what you see match the "tray to planet" journey in Section 6.4.1?
