Quiz Title: Compute: From Single-Processor to Multi-Processor to Cloud Quiz
Quiz description: This is a graded quiz that must be done on your own. You are allowed to use the book from class, but no online resources, no notes from others, and no answers from others.

shuffle answers: true

GROUP
points per question: 10
pick: 10

1. What problem does a cluster scheduler like Borg solve?
a) It compiles each application's source code into a portable format that can run on any machine in the fleet
*b) It decides which machines run each task, packing work onto the fleet and rescheduling around failures
c) It routes network packets between datacenters over the operator's private backbone
d) It backs up application data to storage in a remote region on a nightly schedule

2. In Borg, what is the relationship between a job and its tasks?
a) A job is a single process and its tasks are the threads running inside that process
b) A task is a group of related jobs that must be scheduled onto the same machine
c) Jobs are what run in production cells; tasks are the copies used for load testing
*d) A job is a set of usually identical tasks, each running on some machine in the cell

3. What does Borg do when a machine running your tasks dies?
*a) It automatically reschedules those tasks onto other healthy machines
b) It pages the application team so they can restart the tasks by hand
c) It waits for a technician to repair the machine before resuming the tasks
d) It permanently shrinks the job down to the tasks that survived the failure

4. In Borg, how do priority and quota divide up responsibility?
a) Priority controls how jobs are billed; quota controls which users can see them
b) Quota decides which tasks get preempted; priority decides who may submit jobs at all
*c) Priority settles contention for scarce resources; quota is admission control for jobs
d) They are two names for the same admission mechanism, kept for historical reasons

5. Why does Borg mix production and batch workloads on the same machines?
*a) Batch work soaks up resources that production reserved but is not using, raising utilization
b) Batch jobs shield the production jobs from hardware failures by absorbing the first errors themselves
c) Fewer network switches are needed when both kinds of traffic share the same racks
d) Production jobs run measurably faster when batch jobs keep the machine caches warm

6. Why are Borg jobs described in a declarative configuration language instead of being hand-placed on machines through a UI?
a) The configuration language encrypts job definitions so only the owning team reads them
*b) Operators declare what should be running, and the system continually makes reality match
c) A graphical interface could not display the thousands of machines that make up a cell
d) The compiled configuration makes the jobs themselves start and run measurably faster

7. What two problems does the Borg Naming Service (BNS) solve?
a) Compressing repeated requests and caching the results close to the calling clients
b) Authenticating callers and authorizing which services they are allowed to talk to
c) Balancing load across cells and encrypting the connections that run between them
*d) Service discovery and dynamic addressing for tasks that move between machines

8. In the BNS path /bns/hg/imageserver/imageserver-prod/3, what does the final 3 identify?
a) The third replica of the Chubby cell that stores the pathname's current record
b) The total number of tasks that the imageserver-prod job is currently running
*c) Task number 3 of the imageserver-prod job
d) The version of the imageserver binary that this particular task is serving

9. Why is a distributed lock service a good foundation for implementing a name service?
a) Locks make name lookups faster than a conventional DNS server can answer them
*b) Its consistent, available small-file storage lets clients agree on the mappings
c) It encrypts the stored names so outside observers cannot map the infrastructure
d) It removes the need to replicate the name data across multiple serving machines

10. According to the Chubby paper, why did Google build a lock service instead of shipping a Paxos library for applications to embed?
*a) A service lets applications adopt coordination with few changes to their code
b) Paxos cannot be packaged as a library because it needs its own dedicated machines
c) A consensus library would have been too small a project to justify a maintaining team
d) Licensing restrictions prevented distributing the consensus code to other teams

11. Why is Chubby designed for coarse-grained locks?
a) Coarse-grained locks are simpler to encrypt and audit than fine-grained ones are
b) Fine-grained locks would consume too much disk space in the replicated write log
*c) Its locks are held for hours or days, so the service sees a light request load
d) Coarse-grained locks never need to be released once a client has acquired them

12. What design assumption shapes the entire Google File System architecture?
a) Files are small and read at random, so latency matters far more than bandwidth
b) The network is the least reliable component and must be constantly routed around by the file system
c) Storage hardware is expensive, so every byte of capacity must be used sparingly
*d) Component failures are the norm, so monitoring, replication, and recovery are built in

13. How does GFS keep its single master from becoming a bottleneck?
a) The master is replicated onto hundreds of machines that share the request load evenly
*b) Clients ask the master only for metadata; file data moves directly to chunkservers
c) All reads are absorbed by a cache tier that sits in front of the file system
d) The master compresses every chunk so there is far less data for it to move

14. How does GFS protect data against machine and rack failures?
*a) Each chunk is replicated on multiple chunkservers in different failure domains
b) Each chunkserver writes to RAID arrays whose drives are swapped before they fail
c) Every write is also appended to a tape archive that is shipped off-site nightly
d) Chunks are stored only on machines that have redundant power supplies and NICs

15. In the imageserver example, a task dies when its machine fails. How do clients find the replacement task?
a) Clients keep retrying the old address until the machine is repaired and returns
b) The owning team emails the replacement address to every client team's oncall
c) Clients broadcast a discovery query to every machine in the cluster and wait
*d) Borg restarts the task elsewhere and clients re-resolve its BNS name

16. How do cluster primitives let an application survive rack and datacenter failures?
a) By running every replica in the one rack that has the most reliable power feed
b) By checkpointing each request to tape before acknowledging it to the caller
*c) By spreading tasks and replicas across failure domains so one failure cannot take all
d) By reserving a dedicated warm-spare machine in each rack that never runs any other work

17. In the SRE book's description of the production environment, what layering turns a warehouse of hardware into a platform for services?
a) Hardware, then a hardened firewall and proxy layer, then all the user-facing applications
*b) Hardware, the cluster OS, shared services like storage and naming, then applications
c) Applications, then the hypervisor that isolates them, then the physical network
d) Hardware, then a global DNS layer, then the applications that register in it

18. What are the roles of the Borgmaster and the Borglet?
a) The Borgmaster runs the tasks while the Borglet makes the scheduling decisions
b) They are the primary and hot-standby copies of the same control program
c) The Borgmaster manages the cluster's storage; the Borglet manages the cluster's networking
*d) The Borgmaster holds cell state and schedules; the Borglet is the per-machine agent

19. What is the role of the single master in GFS?
a) It stores the first replica of every chunk and forwards the copies to its peers
b) It proxies all reads and writes between the clients and the physical disks
*c) It keeps metadata such as namespaces and chunk locations, out of the data path
d) It only authenticates clients; the chunkservers handle everything after login

20. Which set of uses is typical for Chubby at Google?
*a) Leader election, storing small configuration files, and name resolution
b) Serving images, videos, and other large static files to browsers at the edge
c) Compiling code and running the unit tests that gate production releases
d) Encrypting the RPC traffic that crosses between datacenter boundaries

21. How does the "cattle, not pets" mindset apply to an application running on Borg?
a) Each task keeps a permanent hostname so its clients never need to re-resolve it
*b) The app runs as replaceable replicas; any one can die and be restarted elsewhere
c) Every task is hand-tuned for the particular machine that it happens to land on
d) Tasks are never restarted once they have begun serving live user traffic

22. What work disappears for application teams because the platform handles it fleet-wide?
a) Writing the application's business logic and keeping its test suite passing
b) Choosing what data the application stores and how that data is laid out
*c) Machine repairs, OS and kernel maintenance, and per-machine setup
d) Designing the service's API and negotiating it with the client teams

23. Why does GFS use a large chunk size (64 MB) compared to typical file system blocks?
a) Chunks smaller than 64 MB cannot be replicated across racks efficiently
b) Large chunks make random small writes faster than a conventional file system
c) The disks of that era could not address storage in units smaller than 64 MB
*d) Fewer chunks mean less master metadata and fewer client-master interactions

END_GROUP
