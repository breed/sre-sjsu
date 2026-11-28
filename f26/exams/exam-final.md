---
exam: final
name: Final
---

1. (50 points) 50 points minimum. (You don't need to do anything for this question.)

   \vspace{-0.8in}

2. (2 points) A datacenter has a PUE of 1.25, and its IT equipment --- servers, storage, and network gear --- draws 80 MW. How much power does the facility draw at the utility meter, and how much of that is overhead? Show your work.

   \vspace{0.4in}

3. (2 points) A client sends an RPC that charges a customer's credit card, the RPC times out, and the client sends it again. What can go wrong, and what property could an operation have that would prevent it?

4. (2 points) A request passes through three layers on its way to the database, and each layer makes up to five attempts (one call plus four retries) before giving up. How many database attempts can one user action produce, and how many would it be if only the top layer retried? Show your work.

   \vspace{0.4in}

5. (2 points) A consensus group using majority quorums must keep making progress with three replicas down at the same time. What is the smallest number of replicas it needs, and how large is its quorum?

   \vspace{0.3in}

6. (2 points) A product manager wants to raise a service's SLO from 99.99% to 99.999%. This is a consumer facing web application. Why is it possible the consumer would see very little benefit from the increased SLO?

7. (2 points) A service has a 99.5% availability SLO over a four-week window and receives 2 million requests in that window. How many failed requests does its error budget allow, and what fraction of the budget does an outage that fails 2,500 requests use up? Show your work.

   \vspace{0.4in}

8. (2 points) A latency SLI is computed from the latency column of the application server's request log. Which user-visible failures does this measurement never see, and where could you measure instead to catch them?

9. (2 points) A service has used up its error budget for the current window. Give two things an error budget policy might require until the service is back within its SLO.

10. (2 points) A service that is 99.9% available in one zone is deployed in two zones, and someone claims the math now gives 99.9999% availability. What does that math assume, and why is the assumption almost never true?

11. (2 points) Monitoring shows two things at once: users' page loads are taking ten seconds, and a backend's CPUs are pegged at 100%. Which is the symptom and which is the cause, and which of the two does the chapter say is the better one to page on?

12. (2 points) 90% of a service's requests take 10 ms and the other 10% take 1 second. What is the mean latency, and why is the mean a misleading description of this service? Show your work.

    \vspace{0.4in}

13. (2 points) An on-call engineer is paged several times a week by an alert whose response is always the same: run the script that restarts the stuck task. According to the chapter's philosophy on paging, what is wrong with this page, and what should the team do about it?

14. (2 points) Monitoring data comes mostly as metrics and as logs. Which of the two do alerts typically use, which is typically used to find a root cause, and what property makes each one the right choice?

15. (2 points) Incident response usually goes wrong in one of the "three Cs" of incident management. Name two of them.

16. (2 points) An engineer declares an incident and becomes Incident Commander, and so far nobody has been named Operations Lead or Communications Lead. Who is responsible for those two jobs right now?

17. (2 points) Errors spike twenty minutes after a new release starts rolling out, and nobody knows yet whether the release is the cause. What should the responders do first, and why is it right to do it before the root cause is understood?

18. (2 points) PagerDuty runs Failure Friday, and Google runs DiRT and Wheel of Misfortune. What is the purpose of exercises like these?

19. (2 points) A developer team hands its service to SRE at general availability and stops doing any operational work. What do the developers lose, and what simple arrangement does the chapter suggest to avoid it?

20. (2 points) An on-call engineer gets woken up at 3AM to fix a problem and runs commonly used command to remove a problematic server from the database, unfortunately, he specified the `-x` (remove everything except the specified servers) rather than `-v` (verbose) flag and removed every server except that one. Both flags are commonly used. What do you propose as a practical way to make this mistake less likely in the future?

21. (2 points) A service has met its SLO easily for three quarters and has most of its error budget left, and the SREs propose spending the next quarter on further reliability work. What does the chapter recommend doing with the spare error budget instead?

22. (2 points) Give two situations in which an SRE team should hand a service back to its developers.

23. (2 points) A user's bug report reads, in full, "Search is broken." Name two of the three things an effective problem report would have told you.

24. (2 points) A service starts returning errors. One engineer suspects the configuration change that was pushed an hour ago; another suspects a rare kernel bug that nobody on the team has seen before. Which hypothesis should be tested first, and what principle from the chapter says so?

25. (2 points) A request flows through a pipeline of 64 components in order, and the output of the last one is wrong. Checking the data between components one at a time from the front could take about 64 checks. About how many checks does bisection need, and how does it work?

    \vspace{0.4in}

26. (2 points) A team tests a new web server and finds that it handles only a tenth of the connections they need. Why does the chapter say this "failed" experiment is still worth writing up and publishing?

# Spare questions

27. (2 points) A developer removes a field from a protocol buffers message and later gives its tag number to a new field of a different type. What can go wrong reading previously written files?

28. (2 points) A canary receives 10% of a service's traffic and 30% of the canary's requests fail, while the rest of the service has no errors. What error rate does the service see overall? Show your work.

    \vspace{0.4in}

29. (2 points) A team measures its SLO over a rolling 30-day window. Why would a 28-day window be a better choice?

30. (2 points) A black-box prober reports that every one of its probes succeeds. Give one kind of problem that white-box monitoring could still be showing you.

31. (2 points) An outage has been fixed, but nobody announces that the incident is over. What will people outside the response team assume, and what practice during an incident prevents it?

32. (2 points) A service is about to move from limited availability to general availability and has no SLO yet. Give one reason to define the SLO before the launch rather than after it.

33. (2 points) After a new release, a team notices that the servers with the highest error rates also have the highest memory use. Give two reasons this does not show that the high memory use is causing the errors.
