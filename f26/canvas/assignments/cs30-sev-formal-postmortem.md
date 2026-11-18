title: Formal Postmortem: cs30.app Certificate Expiration
points: 20
assignment_group: Assignments
submission_types: online_text_entry
published: false

**Topic:** Week 13: Managing Incidents --- writing a blameless postmortem

**Weight:** Take-Home Exercise (20 points)

**Incident log:** [CS30 SEV — sjsu.cs30.app certificate expiration, September 10, 2026](https://sjsu.instructure.com/courses/1632479/files/88780595)

**Reading:** [Postmortem Culture: Learning from Failure (SRE Workbook, Ch. 10)](https://sre.google/workbook/postmortem-culture/)

**Due:** Monday, November 30, 2026 at 1:00 PM. Submit your postmortem as a text entry in Canvas.

**Questions and issues:** post to [Discussion: Formal Postmortem: cs30.app Certificate Expiration](https://sjsu.instructure.com/courses/1632479/discussion_topics/5980155)

---

## 1. Read This First

In September you analyzed this incident before we had covered postmortems. That was on purpose: I wanted your thinking before you had the vocabulary and the standard structure. That submission was the "before" picture.

This is the "after" picture. You now write a **formal postmortem** for the same incident, and this time there is a standard you are graded against: the rubric attached to this assignment, which is built from the concepts in the workbook chapter linked above.

Before you start:

- **Reread the workbook chapter.** It walks through a bad postmortem, explains what is wrong with it, and then shows the same incident written up well. The rubric criteria are the differences between those two documents.
- **Reread your September submission.** You may reuse any of your own analysis. Notice what you found then and what the framework would have pushed you to find.
- **Reread the incident log.** It has not changed. It is still a messy record, and working out what mattered is still part of the exercise.

## 2. The Incident

On **September 10, 2026**, `sjsu.cs30.app` — the lab environment used by the CMPE 30 classes — became unreachable eight minutes before a 3:00 PM lab with thirty students in the room.

The incident log is the raw record of what happened: the Discord thread as it unfolded, my own timestamped notes from during the incident, a short analysis written afterward, and the system logs from the machine involved.

Some background the log assumes you already know:

- `sjsu.cs30.app` runs on a server at SJSU, behind the campus firewall. The lab machines run in kiosk mode locked to that domain.
- The site uses an SSL certificate from Let's Encrypt. Let's Encrypt certificates are valid for **90 days**, and are meant to be renewed automatically.
- It is a **wildcard** certificate (`*.cs30.app`), which can only be renewed by proving control of the domain through a **DNS record** — which means talking to the DNS provider's API. The provider here is Namecheap.
- The site sends **HSTS**, which tells browsers to refuse the connection outright on a certificate error instead of offering a "proceed anyway" link.

## 3. What to Submit

Submit one postmortem document as a Canvas text entry, with these sections in this order:

1. **Summary** --- two or three sentences giving the impact and the root cause.
2. **Background and glossary** --- what a reader needs to know about the service, and a definition of every specialized term you use.
3. **Impact** --- who and what was affected, for how long, in numbers.
4. **Root causes and trigger** --- what made the system vulnerable, and separately, the event that set the incident off.
5. **Detection** --- how the problem was noticed, and how it could have been noticed earlier.
6. **Timeline and recovery** --- the key events with times, from the first sign of trouble to the end of the incident, including what restored service.
7. **Lessons learned** --- three lists: what went well, what went poorly, and where we got lucky.
8. **Action items** --- a table with one row per item and the columns *action item*, *type* (prevent, mitigate, detect, repair, or investigate), *priority* (P0, P1, P2), and *owner*.

**Be concise.** Summarize the logs instead of pasting them; quote only the lines your argument depends on. A good submission is about two pages.
**Submit the text of the postmortem --- no links to google docs.**

## 4. How It Is Graded

The rubric attached to this assignment has seven criteria:

|Criterion                              |Points|
|---------------------------------------|------|
|Summary, context, and glossary         |2     |
|Quantified impact                      |3     |
|Root causes and trigger                |4     |
|Detection, timeline, and recovery      |3     |
|Lessons learned                        |2     |
|Action items                           |4     |
|Blamelessness, tone, and conciseness   |2     |

Unlike the September exercise, a plan that only restates generic best practices will lose points here for a specific reason: the rubric rewards root causes that are tied to evidence in the log and action items that would have prevented or shortened *this* incident.
