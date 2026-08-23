Quiz Title: Datacenters and Physical Infrastructure Quiz
Quiz description: This is a graded quiz that must be done on your own. You are allowed to use the book from class, but no online resources, no notes from others, and no answers from others.

shuffle answers: true

GROUP
points per question: 10
pick: 10

1. What distinguishes a warehouse-scale computer (WSC) from a traditional datacenter that hosts many small servers?
a) A WSC is built from more expensive, higher-quality server hardware than a hosting facility can afford
b) A WSC rents isolated machines to many unrelated companies, each running its own application stack
*c) A WSC is designed and operated as one massive computer running a few very large services
d) A WSC is any facility that houses more than ten thousand machines, however they are managed

2. Why do WSC operators build clusters from large numbers of commodity servers instead of a few high-end machines?
*a) Commodity hardware gives far better price/performance at scale, and software supplies the reliability
b) Commodity servers fail less often than high-end servers because their parts are simpler and cheaper to replace
c) High-end servers cannot run the customized kernels and cluster software the operators depend on
d) Commodity servers draw so little power that the building's ordinary ventilation can cool them

3. When individual machines are unreliable, whose job is it to make the overall service reliable?
a) The hardware vendor, which covers failures through warranties and higher-grade replacement parts
b) The facilities team, which must detect failed machines and swap them before users notice errors
c) The network, which must route traffic around failed machines so the service never sees them
*d) The software, which must tolerate machine failures and keep the service running

4. Which failure can take out every server in a rack at once?
a) A failed disk in one server spreading corrupt data to the machines that share its enclosure
*b) A failure of the top-of-rack switch or the rack's power feed
c) A single failed memory DIMM triggering kernel panics across the neighboring servers
d) One server overheating and forcing the cooling system to shut down the entire floor

5. Which list orders failure domains from smallest to largest?
a) Rack, machine, datacenter, power row, metro
b) Machine, power row, rack, metro, datacenter
c) Datacenter, rack, machine, metro, power row
*d) Machine, rack, power row, datacenter, metro

6. What is Power Usage Effectiveness (PUE)?
*a) Total facility energy divided by the energy delivered to the computing equipment
b) The fraction of time in a year that a datacenter has full utility power available
c) The energy used for computation divided by the energy used for cooling and lighting
d) The number of watts each server draws at peak load relative to its rated capacity

7. A datacenter has a PUE of 2.0. What does that tell you?
a) The facility is twice as energy-efficient as the average datacenter in industry surveys
b) Half of the servers are idle at any moment, so the facility wastes half its capacity
*c) Every watt used by computing equipment is matched by a watt of overhead like cooling
d) The datacenter draws twice the power its utility connection was provisioned to supply

8. Beyond the IT equipment itself, where does most of a datacenter's remaining energy go?
a) Lighting, offices, and workspace for the staff who operate the building around the clock
*b) Cooling and losses in power distribution
c) The network switches, which run at full line rate even when the servers are idle
d) Security systems, cameras, and the badge readers at each layer of the perimeter

9. What is energy proportionality?
*a) A server's power draw should scale with its load, so an idle server uses almost no power
b) Every rack is allocated a share of the building's power proportional to the heat it produces
c) Tenants are billed for electricity in proportion to the floor space their racks occupy
d) Battery backup capacity must grow in proportion to the megawatts the building draws

10. Which factors dominate the choice of where to site a datacenter?
a) Proximity to corporate headquarters so engineers can reach the machines quickly
b) Cheap land close to the large cities where most of the datacenter's users live
c) Minimizing the number of on-site employees needed to staff the facility around the clock
*d) Cheap reliable power, a climate favorable for cooling, and good network connectivity

11. Why is datacenter physical security built in layers — perimeter, entrance, interior, floor, exits — rather than as one strong barrier?
a) Visitors can be given tours without ever being exposed to a sensitive area
b) Each layer acts as a spare so the site stays secure when guards elsewhere are absent
*c) Each layer addresses a different threat, so an intruder must defeat several controls
d) Insurance and building codes require checkpoints between the street and the floor

12. What role does the power distribution center (PMDC) play in the electrical path from the utility grid to a server?
*a) It steps the incoming utility voltage down and distributes power to the rows of racks
b) It generates the site's primary power so the building can run independent of the grid
c) It converts the DC used by the servers back into AC so unused power returns to the grid
d) It stores enough backup power to carry the building through a week-long utility outage

13. What does a hypervisor make possible?
a) One application can treat many physical machines as if they were a single computer
*b) Multiple isolated virtual machines can share one physical machine, each a fraction of it
c) The operating system can be removed because the hypervisor talks to the hardware
d) Hardware failures can no longer interrupt the programs running above the virtualization layer

14. Virtualization lets operators overcommit hardware. What risk does overcommitment introduce?
a) Disk images keep growing until they fill the physical drives even when the virtual machines are idle
b) Software licensing costs rise because each virtual machine counts as an installation
c) The hypervisor itself becomes unstable when more than a handful of guests are defined
*d) If many virtual machines demand their promised resources at once, the machine cannot satisfy them

15. What does it mean to drain a rack, building, or region?
a) Venting the hot exhaust air out of its enclosures before technicians go in to work
b) Deleting accumulated logs and temporary files to bring its disk usage back down under control
*c) Redirecting traffic and workloads away from it before or during maintenance or a failure
d) Powering down its idle machines during off-peak hours to reduce the energy bill

16. What is "shared fate"?
a) Two services maintained by the same team and released on the same weekly schedule
*b) Components that appear independent but fail together because they share a resource
c) Replicas that serve identical copies of data and therefore return the same answers
d) Two datacenters built from the same blueprints with the same hardware generation

17. Which mitigations become relevant for a metro- or wide-area failure such as a cut subsea cable or a regional power-grid outage?
*a) Anycast, globally aware load balancing, and running in degraded mode
b) Rebooting the affected routers in sequence until the routes reconverge
c) Adding more servers to the racks that remain reachable inside the region
d) Waiting for the utility or cable operator to restore the failed equipment

18. In the SRE book's description of Google's production environment, what is the difference between a machine and a server?
a) Machines are the hosts that run in production; servers are the hosts used for testing
b) The two terms are interchangeable and the book uses whichever reads better
*c) A machine is a piece of hardware or a VM; a server is software that implements a service
d) A server is the physical hardware; a machine is the virtualized abstraction running above it

19. Why must datacenter software keep an explicit model of the physical infrastructure — racks, power feeds, failure domains?
a) The model feeds the accounting system that bills each product for the machines it uses
*b) Schedulers and storage use it to place replicas in different failure domains
c) Regulators require a current inventory of every rack, feed, and switch in the building
d) Technicians use it to locate machines on the floor faster when hardware needs repair

20. Why does a single web search request end up touching many servers in a WSC?
*a) The index is sharded across many machines, so the query fans out and results merge
b) Each server can process only one query at a time, so requests queue across the fleet
c) DNS forwards each query to every datacenter and the fastest response wins the race
d) The browser opens a separate connection for every word that appears in the query

21. What mix of workloads runs in a warehouse-scale computer?
a) User-facing web services only; batch analytics runs on separate dedicated clusters
b) Batch analytics jobs only; interactive services are served from the network edge
c) Mostly software builds and tests for the company's own engineering organization
*d) Latency-sensitive online services alongside throughput-oriented batch processing

22. Why does a datacenter need cluster-level software at all?
a) It makes each individual machine compute faster by tuning its kernel parameters
b) It removes the need for a physical network by moving traffic into shared memory
*c) It organizes thousands of machines into a coherent pool that services are scheduled onto
d) It replaces hardware health monitoring with statistical models that predict expected failure rates

END_GROUP
