Quiz Title: Communication: Networking Topology Quiz
Quiz description: This is a graded quiz that must be done on your own. You are allowed to use the book from class, but no online resources, no notes from others, and no answers from others.

shuffle answers: true

GROUP
points per question: 10
pick: 10

1. According to the reading, why is the networking subsystem fundamental to the design of a warehouse-scale computer?
a) Servers in a WSC cannot boot until the network has delivered their operating system image to them
b) Regulators require every WSC to interconnect with at least two public carriers
*c) A WSC is a distributed system spanning racks, clusters, data centers, campuses, and regions
d) Network hardware is the single largest line item in the capital budget of a WSC

2. When an application hands data to the network interface card, what does the NIC do before the packet begins its journey?
a) It compresses the payload and encrypts it using the destination machine's public key
b) It writes a copy of the data to local flash so that the packet can be replayed if it is lost in transit
c) It asks the cluster scheduler which destination machine currently has spare capacity
*d) It encapsulates the data into a frame, adding headers and a checksum for error detection

3. The reading describes two complementary approaches to meeting host networking requirements. What are they?
a) Copper, for links inside a rack, and optics, for links that leave the rack
*b) Onload, using host CPU software, and offload, using compute on the NIC card
c) Unicast, sending to one destination, and multicast, sending to many destinations at once
d) Polling, where the host spins on the NIC, and interrupts, where the NIC signals

4. What is the key tenet of Google's Infrastructure Processing Unit (IPU) approach?
a) Run all customer workloads on the IPU's ARM cores and leave the x86 CPUs for storage
b) Route every packet through a central controller that inspects it before forwarding
*c) Separate the server control plane from the server data plane instead of sharing CPU cores
d) Replace the operating system's network stack with a proprietary stack written in hardware

5. According to the reading, what security risk arises from running the server control plane on the same CPU as customer workloads?
a) Firmware updates for the control plane must be individually signed by every customer on the host
b) Customer traffic leaves the host unencrypted because the control plane owns the keys
*c) A malicious guest that exploits a virtualization bug could become root on the host CPU
d) The control plane can read the contents of every packet the customer workloads send

6. Which pair of benefits does the reading attribute to running the control plane on an offload compute complex physically separated from the server data plane?
*a) Stronger security for both customers and the provider, and bare-metal performance for workloads
b) Cheaper DRAM per server, and the ability to run workloads without any host CPU at all
c) Faster boot times for virtual machines, and a smaller kernel image on each host CPU
d) Lower power consumption for the NIC, and much simpler cabling between the rack and the ToR switch

7. Why can't WSC designers simply buy or build one arbitrarily large switch to interconnect thousands of servers?
a) Ethernet standards forbid a single switch from having more than a few hundred ports
*b) Switch chips are power- and pin-limited, which caps the capacity any single chip can offer
c) A single large switch would need its own dedicated building for cooling and power
d) Servers can only be addressed by switches in the same rack, so one switch cannot reach them

8. In a fully connected Clos (fat tree) built from k-port switches, how are the ports of each leaf switch used?
a) One port connects to a single central spine switch and k-1 ports connect to servers
b) All k ports connect to servers, and a separate management port reaches the spine
c) k/4 ports connect to servers and the remaining 3k/4 ports connect to other leaf switches
*d) k/2 ports connect down to servers and k/2 connect up to k/2 different spine switches

9. Why does the cost per connected server rise as a Clos network grows?
a) Every added server requires its own dedicated cable to every other server already in the cluster
*b) Each path traverses more switch ports, so every server port needs more matching fabric ports
c) The spine switches must be replaced with routers that support wide-area protocols
d) Larger networks must use proprietary switch chips instead of cheaper merchant silicon

10. According to the reading, what is the largest single cost item in a modern data center network?
a) Switches
*b) Optics
c) NICs
d) Cabling

11. A 64-port rack switch with 200 Gbps ports connects 48 servers and uses 16 ports as uplinks. What oversubscription ratio does this produce?
a) 1:1
b) 4:1
*c) 3:1
d) 2:1

12. What does an operator give up by oversubscribing the network above the top-of-rack switch?
a) Each server's NIC must be reconfigured to a permanently lower link speed
b) The ToR switch must be replaced with two separate switches to carry the extra uplinks
c) Servers in the rack can no longer reach machines outside their own cluster
*d) Average bandwidth per server drops when all servers transmit at the same time

13. How did Google's Jupiter fabric reach a bisection bandwidth of 1.3 petabits per second?
a) By connecting every rack directly to every other rack with dedicated optical fibers
*b) By building a multistage Clos fabric out of low-radix merchant silicon switch chips
c) By using a single custom switch chip with enough ports for every server in the cluster
d) By replacing Ethernet inside the cluster with a proprietary supercomputer interconnect

14. Why have HPC supercomputers traditionally used proprietary interconnects rather than WSC-style networks?
a) HPC vendors are contractually prohibited from using Ethernet in their systems
*b) HPC applications have a far lower ratio of computation to network bandwidth than WSCs
c) HPC clusters are too small for Clos topologies to provide any bandwidth benefit
d) HPC nodes lack NICs, so the interconnect must be built into the processor package

15. Why does a traditional Clos topology make it hard to incrementally introduce faster network devices?
*a) The spine layer must be uniformly upgraded to a faster speed before any part of the cluster can use it
b) Each new device must be registered with every switch in the cluster before it can send traffic
c) Faster devices need longer copper cables than the Clos topology's rack layout allows
d) Clos networks only support one link speed per building, fixed at the time of construction

16. How does an optical circuit switch (OCS) connect an input fiber to an output fiber?
*a) Two arrays of tiny MEMS mirrors tilt to steer the light beam from the input to the chosen output
b) It uses a spinning prism that sweeps the beam past each output port in a fixed order
c) It converts the light to electrical signals, looks up the destination, and re-transmits it
d) It splits the input light across all outputs and blocks the outputs that are not selected

17. Why does an OCS not need to be upgraded when newer, faster optics are introduced?
a) Its mirrors are replaced with faster ones as part of every optics refresh cycle
b) Its firmware automatically downloads decoders for each new optical standard
c) It buffers packets in on-board memory, so port speed only affects how quickly the buffer drains
*d) It merely steers light, so it is oblivious to the protocol, wavelength, and speed in use

18. Without an OCS layer, what does adding a new aggregation block to a Clos fabric require?
a) Reprogramming every top-of-rack switch with the addresses of the new block
b) Purchasing an entirely new set of spine switches sized for the larger number of aggregation blocks
*c) Unplugging and re-plugging hundreds or thousands of fiber ports to re-stripe the mesh
d) Shutting down the entire cluster so that the spine switches can be reassigned

19. Which example does the reading give of topology engineering enabled by an OCS?
a) Turning off spine switches at night to save power when cluster traffic is low
b) Assigning each customer a private set of fibers so their traffic never shares a link
c) Moving latency-sensitive services to the racks physically closest to the border routers
*d) Reallocating OCS ports so two aggregation blocks running an ML training job get more bandwidth

20. Why are copper links now used only inside a rack?
*a) As link speeds increase, the maximum usable copper cable length decreases
b) Copper is more expensive than fiber, so it is reserved only for the very shortest links
c) Copper cannot carry Ethernet frames larger than the rack switch's buffer size
d) Fire codes prohibit copper cables from crossing between adjacent racks

21. When does the reading say wavelength division multiplexing (WDM) is used inside the data center?
*a) For longer reaches and links through an OCS, to cut fiber bulk and use switch ports efficiently
b) For every link, since parallel-fiber optics are no longer manufactured
c) For NIC-to-ToR links, where many servers share a single fiber to reduce the cost and bulk of cabling
d) Only on WAN links that leave the campus, and never on links inside a single building

22. How has storage networking changed from the traditional Storage Area Network (SAN) to today's WSCs?
*a) Converged Ethernet with FCoE, iSCSI, and NVMe replaced FibreChannel, and Google uses Colossus RPCs
b) Each server now keeps all data on local disks, so no storage network is required at all
c) Storage moved onto the accelerator interconnect so disks sit alongside GPUs and TPUs
d) FibreChannel became the standard for WSCs because Ethernet cannot carry storage traffic

23. Why is accelerator-to-accelerator (ML) traffic carried on its own special-purpose network rather than the general data center fabric?
a) Accelerators are located in a separate building that the cluster fabric does not reach
b) The general fabric only supports IPv4, while accelerators communicate using IPv6 addresses
*c) Each chip moves hundreds of Gbps in small transfers, resembling a shared-memory interconnect
d) Accelerator traffic is unencrypted, so it must be isolated from customer application traffic

24. How are cloud providers' private WANs designed to handle massive bandwidth and elastic traffic demand?
a) By reserving a fixed circuit for each application so demand never exceeds capacity
b) By routing all traffic between data centers over the public Internet through ISPs
c) By limiting each data center to a single link so traffic engineering is unnecessary
*d) With software-defined networking and traffic engineering to optimize performance

END_GROUP
