Quiz Title: Cascading Failures Quiz
Quiz description: This is a graded quiz that must be done on your own. You are allowed to use the book from class, but no online resources, no notes from others, and no answers from others.

shuffle answers: true

GROUP
points per question: 10
pick: 10

1. According to the chapter, what is a cascading failure?
a) A failure that stays contained in one replica because the load balancer routes around it
*b) A failure that grows over time as a result of positive feedback between parts of a system
c) A failure caused by a single bad request that crashes every server that tries to process it
d) A failure that occurs only when a datacenter loses power or network connectivity entirely

2. What does the chapter identify as the most common cause of cascading failures?
a) Bugs shipped in new binary releases
b) Network partitions between clusters
c) Storage device hardware failures
*d) Overload of the servers themselves

3. Why do missed RPC deadlines on an overloaded server make the overload worse?
*a) The work done to answer late is wasted, and clients may retry, adding still more load
b) The server must log every missed deadline, and that logging consumes all the remaining CPU
c) The load balancer marks the server dead, and the restart discards all queued requests
d) The client keeps the connection open forever, and the server never frees its threads

4. What is the "GC death spiral" described in the chapter?
a) A crash loop in which each restart of a Java task triggers a full stop-the-world garbage collection
b) A memory leak in which collected objects are never returned to the operating system
*c) A cycle in which less CPU slows requests, raising RAM use and GC, leaving even less CPU
d) A lock contention in which garbage collection threads starve the request threads

5. A service was healthy at 10,000 QPS and began crash-looping at 11,000 QPS. Why is dropping load to 9,000 QPS unlikely to stop the crashes?
a) The load balancer keeps routing the excess traffic to the crashed cluster until it is fully restarted
b) The retries queued during the outage must drain before any new requests are accepted
*c) Only a small fraction of servers are healthy, so they face high demand with reduced capacity
d) The crashed servers lose their caches, so every request now costs far more to handle

6. What does the chapter say a well-designed component should do when load tests push it past its breaking point?
*a) Reject a few requests and survive without a large drop in its successful rate
b) Crash promptly so the cluster scheduler can restart it with a fresh, clean state
c) Queue all excess requests so that none of them is lost while the load persists
d) Shift its excess load to neighboring replicas to keep its own error rate at zero

7. Which strategy does the chapter call the most important for preventing server overload?
a) Putting a generously sized queue in front of the thread pool
b) Applying rate limits by IP address at the reverse proxies
c) Provisioning enough clusters to run the service at N + 2
*d) Load testing the capacity limits and the overload failure mode

8. What limitation of rate limiting at higher-level systems does the chapter point out?
a) It requires every client to be identified by IP address, which fails behind proxies
*b) It often ignores overall service health, so it may not stop a failure already under way
c) It only works at the load balancer, so individual tasks remain unprotected by it
d) It must be applied at every single layer of the stack, or it leaves the whole service unprotected

9. Why is capacity planning alone not sufficient to protect a service from cascading failures?
*a) Losing major infrastructure or an unexpected traffic shift can create load beyond the plan
b) Capacity plans are computed from the average load and never account for the peak traffic of the day
c) Load balancers ignore planned capacity and route traffic by proximity instead
d) Capacity added on demand takes hours to start serving and cannot warm its caches

10. For a service with fairly steady traffic, what queue length does the chapter recommend?
a) A queue about ten times the thread pool size, so bursts are absorbed without errors
b) An unbounded queue, so the server never rejects a request while it can still recover
c) A queue sized by the current number of busy threads and the request processing time
*d) A small queue relative to the thread pool, so the server rejects requests early

11. Why can changing the queue from FIFO to LIFO, or using CoDel, reduce load?
a) It shortens the queue so fewer requests occupy memory while they wait
*b) It drops requests that have waited so long the user has probably already given up
c) It lets the threads process the cheapest requests first and defer the expensive ones until later
d) It spreads requests across replicas so no single server saturates its queue

12. How does graceful degradation go beyond load shedding?
a) It shifts the excess work to another cluster instead of dropping the request
b) It retries the dropped requests later when the server has capacity to spare
*c) It reduces the amount of work per request by lowering the quality of the response
d) It drops requests before they ever reach the server instead of after they have been queued

13. Why does the chapter suggest regularly running a small subset of servers near overload?
a) To measure the breaking point of each server for the capacity planning process
b) To keep the caches warm so that a restart does not turn into a cold cache event
c) To confirm that the load balancer shifts traffic away from servers that serve errors
*d) To exercise the graceful degradation code path, since unused code paths often break

14. In the chapter's naive retry example, the frontend sends 10,100 QPS to a backend that can handle 10,000 QPS. What happens over time?
*a) Retries add to the load each second, so the fraction of requests doing useful work falls
b) The backend rejects exactly 100 QPS each second, and the system stays in that steady state
c) The backend adapts by raising its limit, and the extra 100 QPS is absorbed after a minute
d) The frontend gives up after ten attempts, so the excess load disappears within ten seconds

15. Why must retries use randomized exponential backoff rather than a fixed delay?
a) A fixed delay lets a client retry too quickly, so every retry arrives before the backend restarts
b) A fixed delay grows the retry count without bound, so a client never stops retrying a request
*c) Without randomization, a small blip can synchronize retries into ripples that amplify themselves
d) Without randomization, the backend cannot tell a retry from a fresh request and counts it twice

16. What is a server-wide retry budget?
a) A limit on how long any single request may keep retrying before it finally fails
*b) A limit on retries per process per minute, beyond which requests fail without retrying
c) A limit on the number of backends that a frontend is allowed to retry against
d) A limit on how many retries the load balancer accepts from any one client IP address per minute

17. If a database is overloaded and the backend, frontend, and JavaScript layers each make 4 attempts, how many attempts can one user action produce on the database?
a) 12 attempts, since the attempts at each layer are added together
b) 16 attempts, since only the two layers nearest the database multiply
c) 4 attempts, since the lowest layer's retries replace the higher ones
*d) 64 attempts, since the attempts at each layer multiply together

18. Why should a server usually not handle a request whose client deadline has already passed?
*a) The client has given up, so the work earns no credit and only consumes resources
b) The response would be delivered twice, once late and once again in reply to the client's retry
c) The RPC library refuses to send a response, so the work cannot even be returned
d) The load balancer has already rerouted the request to another healthy server

19. Server A sets a 30-second deadline and spends 7 seconds processing before calling server B. With deadline propagation, what deadline does the RPC to B carry?
a) 30 seconds, because the deadline is set once and copied unchanged to each hop
*b) 23 seconds, because the time already spent is subtracted from the original deadline
c) 37 seconds, because each hop adds its own processing time to the deadline
d) 7 seconds, because each hop is granted the time the previous hop consumed

21. What distinguishes a latency cache from a capacity cache?
*a) A service can carry its expected load with an empty latency cache, but not an empty capacity cache
b) A latency cache lives in a separate binary like memcache, while a capacity cache lives in the server
c) A latency cache is refilled after a restart, while a capacity cache is persisted to disk across restarts
d) A latency cache holds per-user state in RAM, while a capacity cache holds precomputed query results

22. If a frontend sends a request to the wrong backend, what does the chapter say the backend should do?
a) Proxy the request to the correct backend and return the result to the frontend
b) Reject the request with a permanent error so the frontend stops retrying it
c) Process the request itself by fetching the needed data from the storage layer
*d) Tell the frontend to retry its request on the correct backend instead

23. How does the chapter distinguish process health checking from service health checking?
a) Process checks are run by the load balancer, while service checks are run by the cluster scheduler instead
b) Process checks run once at startup, while service checks run periodically after that
*c) Process checks ask if the binary responds at all, while service checks ask if it can serve now
d) Process checks measure CPU and memory use, while service checks measure request latency

24. When dropping traffic to recover a crash-looping service, what does the chapter recommend?
a) Drop traffic first, then diagnose the trigger once the servers are all stable and serving requests again
*b) Address the trigger, cut load aggressively until crashing stops, then ramp load up gradually
c) Drop a fixed 50% of traffic and hold it there until every server passes its health check
d) Restart all servers at once, then drop traffic only if the restarted servers crash again

END_GROUP
