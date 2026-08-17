title: Week 3 Study Guide
template: templates/study-guide.html
published: true
kicker: Study Guide • Week 3
heading: Compute — from Single Processor to Cloud
tagline: Cluster software — scheduling, storage, and coordination — turns thousands of machines into one computer.

* What does it mean to move "beyond a single machine"? How does the cattle-versus-pets mindset apply when your application runs as hundreds of replaceable tasks?
* Cluster software is what makes warehouse-scale compute possible. Name the three cluster-level primitives and the Google system that provides each: scheduling (Borg), storage (GFS and Colossus), and coordination (Chubby).
* What problem does a cluster scheduler solve? What does Borg decide when you submit a job, and what does it do when a machine dies?
* Why does Borg use a domain-specific language for job configuration instead of clicking through a UI or hand-placing tasks on machines?
* What two problems does the Borg Naming Service (BNS) solve? Why are service discovery and dynamic addressing hard in a cluster where tasks move between machines?
* Parse this BNS path and explain each component: /bns/hg/imageserver/imageserver-prod/3. What does it resolve to, and who performs the resolution?
* Why is a distributed lock service a good foundation for implementing a name service? What properties does Chubby give BNS?
* Walk through the imageserver worked example end to end: a browser sends a search for tags="cat" — trace the request through the UI frontend, the BNS lookup, the search frontend, the RPC to the search backend, the Bigtable tablet lookup, and Colossus storage. Draw the diagram from memory.
* In the imageserver example, what happens if the server running imageserver-task-0 abruptly burns a RAM chip and crashes? Step through how the platform detects the failure, reschedules the task, and how clients find it again.
* What is a failure domain for compute? How do cluster primitives let you design applications that survive machine, rack, and datacenter failures?
* Where is the SRE in all of this? What does platform-wide server management mean, and what work disappears for application teams because the platform does it?
* What are the three benefits of running on a shared platform discussed in lecture — efficiency, reliability, and security — and how does the platform deliver each one?
* From the Borg paper: what is the relationship between jobs, tasks, and allocs? How do priority and quota decide what runs when the cluster is full?
* From the Borg paper: why does mixing production and batch workloads on the same machines improve utilization, and what mechanism protects production tasks when resources get tight?
* From the GFS paper: the design starts from the assumption that component failures are the norm, not the exception. How does that assumption shape the architecture — chunk size, replication, and the single master?
* From the GFS paper: how does GFS keep the master from becoming a bottleneck for reads and writes?
* From the Chubby paper: why did Google build a lock *service* rather than shipping a Paxos library for applications to embed? Why coarse-grained locks?
* From the required reading on the production environment: how do the layers — hardware, cluster operating system, and services — combine so that a developer never has to think about an individual machine?
