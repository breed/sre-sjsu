---
exam: 2
---

1. (50 points) 50 points minimum. (You don't need to do anything for this question.)

3. (2 points) Every cluster of a service breaks at 4,000 QPS and the peak load is 14,000 QPS, spread evenly across clusters. How many clusters are needed for N + 2 redundancy? Show your work.

   \vspace{0.4in}

4. (2 points) A thread-per-request server has a queue in front of its thread pool that holds 8 times as many requests as there are threads, and each request takes 50 ms on a thread. When the queue is full, how long does a newly arriving request take to complete, and where is most of that time spent?

   \vspace{0.4in}

5. (2 points) A service handled 6,000 QPS without trouble and started crash-looping at 7,000 QPS. Why will cutting the load back to 5,000 QPS almost certainly not stop the crash loop?

6. (2 points) A request passes through four layers on its way to the database, and each layer makes up to three attempts (one call plus two retries) before giving up. How many database attempts can one user action produce? Show your work.

   \vspace{0.4in}

7. (2 points) Server A starts a request with a 20-second deadline and spends 6 seconds before calling server B. B spends 3 seconds and then calls server C. What deadline should B give C, and what goes wrong if B hardcodes 20 seconds instead?

8. (2 points) Retry backoff should be exponential *and* randomized. What does the randomization prevent?

9. (2 points) In one sentence, why can a system not be both consistent and available while the network is partitioned?

10. (2 points) Paxos requires a majority of acceptors to agree before a value is committed. Why does requiring a majority guarantee that two different values can never both be committed for the same proposal?

11. (2 points) A consensus group must keep working while 3 replicas are down at the same time. How many replicas does it need if failures are crash failures, and how many if Byzantine failures must also be tolerated?

    \vspace{0.3in}

12. (2 points) Each consensus operation requires a durable disk write that takes 4 ms. Roughly what is the maximum number of consensus operations per second, and name one technique that raises that limit.

    \vspace{0.3in}

13. (2 points) A five-replica consensus group is grown to six replicas. How many simultaneous replica failures can each configuration survive and still make progress? What does that say about the sixth replica?

    \vspace{0.3in}

14. (2 points) You are monitoring a consensus group and see the view number (leader term) climbing rapidly. What is happening?

15. (2 points) Give an example of an infrastructure-centric configuration question and the user-centric question it could be replaced by.

16. (2 points) What is a dynamic default? Give one example.

17. (2 points) The chapter asks whether configuration is code or data. What should the system infrastructure itself consume, and where does any programming or templating belong?

18. (2 points) Give an example of a configuration value that passes syntax validation but fails semantic validation.

19. (2 points) List the three properties the chapter says a configuration change must have to be safe.

20. (2 points) What does it mean for a configuration to be hermetic, and why does that matter for rolling back?

21. (2 points) According to Google's postmortem data, what triggers the majority of incidents?

22. (2 points) In a canary deployment, what is the canary and what is the control?

23. (2 points) A release candidate is deployed as a canary that receives 4% of a service's traffic, and the service's overall error rate rises from 0% to 1%. What fraction of the canary's requests are failing? Show your work.

    \vspace{0.4in}

24. (2 points) Why does the chapter strongly advise running only one canary deployment at a time?

25. (2 points) Why is CPU usage a poor metric for deciding whether a canary is bad?

26. (2 points) A canary runs for 30 minutes and is judged by an error metric that is computed once per hour. What is wrong with that, and what is the rule about metric intervals?

27. (2 bonus points) A screen-resolution dialog that counts down and reverts unless you confirm, and an administrator who firewalls themselves out of a machine, illustrate the same problem. What is the problem, and what should a configuration system do about such changes?

# Spare questions

28. (2 points) The chapter distinguishes a process health check from a service health check. Which component uses each, and why does keeping them separate matter during an overload?

29. (2 points) Why does the chapter insist that a distributed lock be a renewable lease with a timeout rather than a lock held until released?

30. (2 points) What are the two failure domains a consensus system can never escape, and what does that imply you must do?

31. (2 points) Why should the application of a configuration change be logged separately from its commit?

32. (2 points) What is traffic teeing, and how can a cache shared between the canary and the control spoil the performance numbers it gives you?
