title: Incident Postmortem: cs30.app Certificate Expiration
points: 20
assignment_group: Assignments
submission_types: online_text_entry
published: true

**Topic:** Reading a real incident

**Weight:** Take-Home Exercise (20 points)

**Incident log:** [CS30 SEV — sjsu.cs30.app certificate expiration, September 10, 2026](https://sjsu.instructure.com/courses/1632479/files/88780595)

**Due:** Monday, September 21, 2026 at 1:00 PM. Submit your answers as a text entry in Canvas.

**Questions and issues:** post to [Discussion: Incident Postmortem: cs30.app Certificate Expiration](https://sjsu.instructure.com/courses/1632479/discussion_topics/5936087)

---

## 1. Read This First

**We have not covered postmortems yet. That is on purpose.**

I want your thinking on this incident *before* I teach you the vocabulary and the standard structure for writing these up. Once you have the framework, it is very hard to remember what you would have come up with on your own — and what you come up with on your own is the thing I actually want to see. There is no chapter to look up, no template to fill in, and no set of terms I am expecting you to use.

So: **do not go read ahead about postmortems, incident response, or SRE incident management to do this assignment.** Do not look up "how to write a postmortem." You are not being graded against a correct answer, because for this assignment I have not given you one.

What I am grading is whether you read the log carefully and thought hard about it. A well-reasoned plan that misses something gets full credit. A plan that repeats industry best practices you found online, without showing that you understood *this* incident, does not.

When we cover postmortems later in the semester, we will come back to this incident and compare it to what you wrote. Your submission is the "before" picture.

## 2. The Incident

On **September 10, 2026**, `sjsu.cs30.app` — the lab environment used by the CMPE 30 classes — became unreachable eight minutes before a 3:00 PM lab with thirty students in the room.

Attached is the raw record of what happened: the Discord thread as it unfolded, my own timestamped notes from during the incident, a short analysis written afterward, and the system logs from the machine involved. It has not been cleaned up or organized for you. Reading a messy record and working out what mattered is part of the exercise.

Some background the log assumes you already know:

- `sjsu.cs30.app` runs on a server at SJSU, behind the campus firewall. The lab machines run in kiosk mode locked to that domain.
- The site uses an SSL certificate from Let's Encrypt. Let's Encrypt certificates are valid for **90 days**, and are meant to be renewed automatically.
- It is a **wildcard** certificate (`*.cs30.app`), which can only be renewed by proving control of the domain through a **DNS record** — which means talking to the DNS provider's API. The provider here is Namecheap.
- The site sends **HSTS**, which tells browsers to refuse the connection outright on a certificate error instead of offering a "proceed anyway" link.

Look at the system logs at the end carefully. There are **two** runs in them. They did not do the same thing.

One ground rule: the log has real people in it, including me. Write about what the *setup* allowed to happen, not about who should have been paying more attention. Any of us would have had the same afternoon.

## 3. What to Submit

Submit as a Canvas text entry. Answer in your own words and at whatever length the question deserves.

### Part A: What Happened

Walk me through the incident. A timeline is a reasonable way to do this, but the format is up to you.

Then tell me:

1. How long were students unable to work, and when did the problem *actually* begin? The moment someone noticed is in the log. So is evidence that it started earlier than that. Find both.
2. How did we find out? What do you make of that?
3. What did this cost, beyond the time the site was down? The log mentions at least one thing that outlasted the outage.

### Part B: Why It Happened

Explain what went wrong and why. Some things worth sitting with:

- The renewal *was* automated, and the automation *was* running — on the morning of the incident, in fact. Work out from the logs why no certificate came out of it, and why nobody knew that.
- Once we knew the problem, fixing it still took almost an hour. Where did that time go? Some of it could not have been avoided by anyone; some of it could. Sort them.
- Read the last twenty minutes of the incident, after the site was already back up. A second, unrelated problem shows up there. What was it?

Do not stop at one cause. Outages this long usually need several things to be wrong at the same time, and the interesting question is which ones.

### Part C: Your Plan

**This is the main part of the assignment.** Write the plan that keeps this from happening again.

Be concrete. "Monitor the certificates" is not a plan; what would you monitor, and what happens when it trips? For each thing you would change, tell me:

- What you would actually do.
- Which part of Part B it fixes.
- How you would know it worked. If your fix is something that is supposed to warn you, how would you find out whether the warning actually arrives — without waiting for the next outage?

Think about more than just preventing this exact failure. Prevention fails eventually. What should happen *then*?

### Part D: If You Could Only Do One

You will not get to do all of it. Which single item from your plan would you do first, and why that one? What are you still exposed to if that is all you ever get done?

## 4. Notes

- Point at the log. When you claim something happened, say what in the record tells you so — a timestamp, a message, a log line.
- Use numbers where the log gives you numbers.
- Say when you are guessing. Working things out from incomplete evidence is most of the job, and I would rather read a labeled guess than a confident one.
- Length is not what I am after. I would rather read two pages that clearly come from reading the log than six pages of general advice.
