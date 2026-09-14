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

## 3. What to Submit

Submit your analysis of what happened, and your suggested plans to avoid problems like this in the future, as a Canvas text entry.
