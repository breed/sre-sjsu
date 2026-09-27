---
exam: 1
---

1. (50 points) 50 points minimum. (You don't need to do anything for this question.)

2. (2 points) In one sentence, define toil in the context of SRE?

3. (2 points) List the two of the four golden signals of monitoring.

4. (2 points) Give one concrete example of a service degrading gracefully under overload.

5. (2 points) SRE aims for sub-linear scaling. Explain what that means? (You may use up to 3 sentences, but you will probably need less.)

   \vspace{0.4in}

6. (2 points) A datacenter draws 60 MW at the utility meter, and its IT equipment --- servers, storage, and network gear --- accounts for 40 MW of that. Compute the PUE.

   \vspace{0.4in}

7. (2 points) A rack is a failure domain of about 40 servers. Name one component whose failure takes out every server in the rack.

8. (2 points) "Cattle, not pets." In one sentence, what does that refer to?

9. (2 points) What is something positive and something negative about over committing resources?

10. (2 points) Give an example of two components that look independent but sit in the same failure domain.

11. (2 points) What is overcommitment on a virtualized host, and what risk does it introduce?

12. (2 points) Name two cluster-level primitives and the Google system that provides each.

13. (2 points) Why is oversubscription applied above the top-of-rack switch rather than between the servers and the ToR?

14. (2 points) Software Defined Networking can provide significant performance improvements over classical spanning tree. From an SRE perspective, what is something else that SDNs provide?

15. (2 points) In a protocol buffers schema, which part of a field's definition can you change freely and which can you never change? Why?

16. (2 points) A client's RPC times out. What do you not know?

17. (2 points) What property must the operation have before the client can safely retry?

18. (2 points) Leslie Lamport wrote: "A distributed system is one in which the failure of a computer you didn't even know existed can render your own computer unusable." In one sentence, explain what that means?

19. (2 points) Distributing a system across many machines buys you something and costs you something. Name one of each.

20. (2 points) What does it mean to drain a cluster, and name one situation where draining is the right response?

21. (2 points) Why is DNS a poor way to find service instances? In other words, why did Google build a naming service based on Chubby? (Other large tech companies also have similar naming services.)

22. (2 points) Give an example of forward compatibility in RPCs.

23. (2 points) What is a problem with using built-in serialization in languages like Java, Python, and Ruby?

24. (2 points) Producers are publishing faster than consumers can process. Name the three things a messaging system can do about it, and say which one a TCP connection does.

25. (2 points) How do you get exactly once delivery with pub/sub?

26. (2 points) Explain why combining load balancing with redelivery can cause messages from one producer to be processed out of order, even in a broker that tries to preserve order.

27. (2 bonus points) The lecture gave three kinds of decoupling that motivate pub/sub. Name two.

