Quiz Title: Communication: Networking Topology Quiz
Quiz description: This is a graded quiz that must be done on your own. You are allowed to use the book from class, but no online resources, no notes from others, and no answers from others.

shuffle answers: true

GROUP
points per question: 10
pick: 10

1. Why don't classic crossbar switches work for connecting the servers of a datacenter?
a) Crossbar switches cannot forward packets at the line rate that servers now demand
b) Crossbar switches only support optical links, and datacenters cable with copper
c) Crossbar switches cannot be monitored or managed by the operator's software
*d) Their cost grows roughly with the square of the port count, prohibitive at scale

2. What is the key idea of a Clos network?
a) Every server connects directly to every other server over a dedicated cable
*b) A large non-blocking fabric is built from stages of small commodity switches
c) One giant central switch carries all of the traffic between the cluster's racks
d) Servers are chained into a ring so each machine only cables to two neighbors

3. What is bisection bandwidth?
*a) The bandwidth available between the two halves of a network
b) The bandwidth of the single slowest link anywhere on the network's paths
c) The share of bandwidth that is reserved for the network's control traffic
d) Half of the bandwidth of the fastest link that the network contains

4. What is the goal of a cluster fabric like Google's Jupiter?
a) To connect the datacenter's servers directly to the ISPs that serve home users
b) To keep neighboring clusters isolated so failures cannot spread between them
*c) Any-to-any connectivity so every machine can reach every other at full line rate
d) To eliminate switches inside the cluster by cabling the racks to one another

5. Which sequence correctly orders the life of a request from user to backend?
a) The GFE terminates TLS first, then DNS picks a VIP for the connection, then Maglev forwards the request to an edge PoP that selects the final backend
*b) DNS resolves to a VIP, the packet reaches an edge PoP, Maglev forwards it, the GFE terminates TLS, and the request crosses the fabric to a backend
c) The user's ISP delivers the packet to a backend, which forwards it to the GFE for TLS and then to Maglev for balancing
d) The user connects straight to a backend task, and the backend then registers the new connection with DNS and the load balancer

6. What does DNS load balancing do?
*a) It resolves the hostname to a virtual IP at a healthy location near the user
b) It spreads the packets of a single connection across several physical paths
c) It terminates TLS on behalf of the backends so they can serve plaintext
d) It caches the service's most popular responses at the network's edge

7. Why does Maglev use consistent hashing to pick backends?
a) Consistent hashing doubles as encryption for the connection tracking state
b) It is the only hashing scheme fast enough to keep up with line-rate traffic
c) It guarantees each backend receives an exactly equal share of the traffic
*d) A backend failure re-maps only a small fraction of the existing connections

8. What does the Google Frontend (GFE) do as the L7 entry point to the serving system?
a) It schedules the backend tasks onto machines that have available capacity
b) It selects the physical path that each packet takes through the cluster fabric
*c) It terminates SSL/TLS and translates external protocols into internal RPCs
d) It stores and serves the image payloads on behalf of the imageserver backends

9. What is Direct Server Return (DSR)?
*a) The backend sends its response directly to the user, bypassing the load balancer
b) The load balancer answers each request from its cache without any backend work
c) The user's ISP delivers requests straight to a backend without consulting DNS
d) The response travels back over a dedicated fiber that is reserved for egress

10. A service handles 2,000,000 requests/sec with 1 KB requests and 10 KB responses. Why does DSR dramatically reduce the load balancer capacity needed?
a) DSR compresses every response down to roughly one tenth of its original size
*b) Outbound is ten times inbound, and with DSR the balancer handles only inbound
c) DSR halves the number of requests that ever reach the load balancing tier
d) DSR moves the balancing work into the DNS servers, which have spare capacity

11. Using Little's law, how many concurrent connections must a load balancer track for 2,000,000 requests/sec with an average connection lifetime of 10 seconds?
a) 200,000
b) 2,000,000
*c) 20,000,000
d) 200,000,000

12. The "SRE Fermi shortcut" converts bytes to bits by multiplying by 10 instead of 8. Why?
a) Computer memory actually stores ten bits per byte, so the conversion is exact
b) The extra factor corrects for clock drift between the sending and receiving ends
c) Standards bodies require capacity estimates to be stated in round powers of ten
*d) The overestimate buffers for protocol overhead while keeping mental math simple

13. What does Equal-Cost Multi-Path (ECMP) routing provide?
*a) Traffic spreads across several equally good paths for capacity and fault tolerance
b) A guarantee that every packet of a connection takes exactly the same path
c) Encryption for any packets that cross links that are shared with other network operators
d) Deliberately longer routes that steer traffic away from the expensive links

14. Why do operators deploy edge points of presence and caches close to users?
a) To reduce the amount of serving hardware that must be housed in datacenters
b) To keep user traffic from ever having to touch the public internet at all
*c) To cut the distance data travels, reducing the latency users experience
d) To satisfy the routing regulations that apply in each user's home country

15. Why does Google run its inter-datacenter traffic on a separate private WAN rather than the public internet?
a) Public internet providers refuse to carry bulk traffic between datacenters
*b) An SDN-managed backbone prioritizes traffic and drives its fiber utilization high
c) Traffic between the datacenters is too sensitive to be encrypted and sent over public links
d) Private WAN links are engineered so well that they effectively never fail

16. What is the core idea of software-defined networking?
a) Replacing every hardware switch with software switches running on servers
b) Letting each switch independently learn the global network topology from its neighbors
c) Encrypting the control messages that pass between the network's switches
*d) Separating the control plane from the data plane, with centralized route computation

17. According to the OpenFlow paper, what does OpenFlow provide?
*a) An open interface for programming the flow tables of commodity switches
b) A new physical cabling standard for wiring up campus networks cheaply
c) A clean-slate replacement for TCP/IP developed for research networks
d) A wireless protocol for connecting campus buildings without trenching fiber

18. Why can a centralized SDN controller do better traffic engineering than routers each running a distributed protocol?
a) Centralized controllers run on server-class CPUs that are faster than router CPUs
b) Distributed protocols are unable to compute shortest paths across large graphs
c) A centralized controller removes the need to handle link failures at all
*d) The controller sees global topology and demand, so it can optimize network-wide

19. What is a gray failure?
a) A failure in a component that has aged out of its manufacturer's warranty
b) A failure that takes an entire region offline all at once in a single, easily visible event
*c) A component neither fully working nor fully dead, like a cable corrupting some packets
d) A failure that was scheduled in advance as part of planned maintenance

20. In the 2020 Google authentication outage, errors appeared in Gmail, YouTube, and Drive at the same time. What kind of failure is this?
a) A gray failure, with a damaged network cable silently corrupting the authentication traffic
*b) A cascading failure: a shared dependency's failure propagated into services above it
c) An overcommitment failure, with virtual machines exhausting their host's memory
d) A DNS failure, with expired cache entries steering users to the wrong region

21. The CrowdStrike 2024 outage was caused by an update pushed everywhere at once. What practice mitigates this class of failure?
a) Buying higher-grade hardware that is less likely to corrupt an update in transit
b) Encrypting and signing the update files so they cannot be tampered with en route
c) Restarting every machine weekly so bad state cannot accumulate between updates
*d) Canary deployment: releasing to a small fraction first to limit the blast radius

22. A subsea cable serving a region is cut. Which responses keep users served?
*a) Anycast and global load balancing steer users to other regions, degrading gracefully
b) Pausing the service in the affected region until the cable ship completes repairs
c) Restarting the region's frontends so that they re-establish routes over the damaged path
d) Raising the TTL on DNS records so clients hold their cached answers for longer

23. A service needs 20 load balancer nodes to carry its traffic. Why provision N+2, or 22 nodes?
a) The vendor sells these machines in pairs, so capacity comes in even numbers
b) The two extra nodes are reserved for safely testing new software releases
*c) Full traffic still fits even with one node in maintenance and one failed
d) Twenty-two nodes are the minimum that can form a stable routing quorum

END_GROUP
