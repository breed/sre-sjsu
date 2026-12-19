# Postmortem: CMPE 189 Sec 03, Fall 2026 --- first offering of Site Reliability Engineering

- **Date:** 2026-08-19 (first class) to 2026-12-14 (final exam)
- **Authors:** Ben Reed (instructor). Draft written on 2026-12-18 from the instructor's account and the course repo, the canvas records, the graded exam papers, and the course designers' source folder. Revised the same day with the instructor's answers and the second edition's preface.
- **Status:** draft. Student evaluations (SOTE) are not in. The second edition is known from its preface only; its chapters have not been read or measured. Lines marked **TODO** need the instructor's input.
- **Privacy:** every number here is an aggregate over the enrolled students. No student is named. Canvas shows 24 students because the course designer's account has a student role; it is excluded.

## Summary

The subject worked. The topics the instructor names as the ones worth the semester (warehouse-scale computing, datacenter power, SLOs, incident management, postmortems) were among the best-answered on the exams, and the weeks on incident response were the best of all. The main problem was the reading. Weeks 1 to 3 required 284 book pages, more than half of the 547 required all semester, most of it textbook chapters and research papers. The section was at its cap of 33 after the first day. Eleven students dropped, ten of them before the reading was cut on Sep 1. After the cut the load was 11 to 43 pages a week, from week 7 on it was one or two SRE book chapters a week, and nobody else dropped.

The assignments are the second story. In the instructor's view every assignment that was assigned worked, and the records agree as far as they can: students who submitted nearly always earned full marks. The five programming assignments were four unrelated codebases, and the SLO and incident weeks ended with a simulator and a writeup of another course's outage, not with students running a service of their own. The three worked assignments were well used and the instructor wants more of them. Some assignments were created too late: eight of the fifteen weeks had none on their topic, none was due for 34 days in the middle of the term, and two of the designers' assignments were finished only after their weeks had been taught. The exam topics that went worst (pub/sub, consensus, overload arithmetic, configuration) had no assignment before the exam. The next offering, in fall 2027, will be built on the SRE books. A second edition of *Site Reliability Engineering* came out in October 2026. Its editors call it a supplement to the first edition, not a replacement, and send newcomers to the first edition, so this term's chapters still stand. The syllabus work is to decide week by week where a second-edition chapter joins or replaces what is there, inside a page budget.

## Background and glossary

The course was designed by an SRE education team at Google and taught at SJSU for the first time. The instructor and the course designer met weekly from May 2026. Lecture decks, instructor guides, a reading list and some homework came from the designers' shared folder. The instructor built the canvas modules, study guides, quizzes, exams and autograders, and built or adapted every assignment.

- **Required reading:** what a week's study guide, chapter quiz and exam questions are drawn from. Supplementary reading is linked and not tested.
- **Book page:** the unit for reading load. Printed pages for textbooks, 350 words for web chapters and papers. See "How pages were counted".
- **SRE books:** *Site Reliability Engineering*, first edition (the SRE Book, 2016) and *The Site Reliability Workbook* (2018), both free at sre.google. **Second edition:** the 2026 edition of *Site Reliability Engineering*, 23 new chapters that its editors describe as a supplement to the first edition.
- **Programming assignment:** a take-home lab in Go or OpenTofu, submitted as a git commit and graded by the autograder (codeval).
- **Worked assignment:** a take-home exercise with no code, answered in prose and calculation from a worked example or a real record. This term: Network Topology Back-of-the-Envelope Calculations and the two cs30.app postmortems.
- **In-class quiz:** a 15-minute paper coding quiz tied to a programming assignment.
- **Scored points:** exams and in-class quizzes give the first 50 of 100 points free. Scored points are the other 50.

## Impact

### The subject and the concepts that landed

The instructor's read: the material was new to the students, relevant to software engineering, and the concepts below were invaluable.

| Topic the instructor named | Weeks | Exam result (share of points) | Other evidence |
|---|---|---|---|
| Warehouse-scale computing and datacenter power | 2 and 3 | 70% over 8 items, 62% over 2 | PUE lab: 19 of 19 graded submissions full on every rubric row. PUE by hand: 12 of 21 on midterm 1, 11 of 19 on the final |
| Datacenter networking | 4 | 49% over 2 items | Network Topology: 18 submitted, 18 of 18 full on every calculation row |
| SLOs | 11 | 67% over 5 items | SLO Game: 17 submitted. In-class quiz 5: 15 of 16 papers at 45 or more of 50 scored points |
| Incident management | 13 | 80% over 4 items on the final | no assignment on incident response itself |
| Postmortems | 1 and 13 | 61% on 1 item | Formal Postmortem: 16 submitted, 13 to 16 of 16 full on every rubric row but action items (10 of 16) |

For comparison, all scored items together earned 66% on midterm 1, 62% on midterm 2 and 69% on the final.

- **The named topics scored at or above the exam average, with one exception.** Networking was the second-weakest week on any exam. It rests on two items, and the assignment that practiced it was returned after the exam.
- **Incident response was the best-answered topic of the term.** Seventeen of 19 papers had full credit on incident roles and on the purpose of drills.
- **Whether students found the subject relevant is not in the records.** SOTE results will be the first evidence in their words. **TODO**
- **The section was full.** The cap was 33. Thirty-two were enrolled before the first class and the 33rd added that day. Thirty-nine students held a seat at some point.
- **All four guest sessions happened,** each given by a Google SRE on the week's topic: configuration design (Oct 19), release engineering (Oct 21), SLOs (Nov 4) and the engagement model (Dec 2). The instructor's read: they were great and gave color to the topics, and SREs from other companies would have added to that.

### Reading load and drops

![Required reading per course week, with the number of students who dropped](postmortem-reading-load.svg)

| Week | First lecture | Required reading | Book pages | Dropped |
|---|---|---|---|---|
| 1 | Aug 19 | SRE Book ch. 1 and 7; Workbook ch. 10 | 54 | 1 |
| 2 | Aug 24 | *The Datacenter as a Computer* ch. 2, 3 and 9; SRE Book ch. 2 | 110 | 7 |
| 3 | Aug 31 | Borg, Google File System and Chubby papers | 120 | 3 |
| 4 | Sep 9 | *The Datacenter as a Computer* section 6.4 | 11 | 0 |
| 5 | Sep 16 | *Designing Data-Intensive Applications* ch. 5, two sections | 22 (estimate) | 0 |
| 6 | Sep 23 | *Designing Data-Intensive Applications* ch. 12, one section | 11 (estimate) | 0 |
| 7 | Sep 30 | SRE Book ch. 22 | 27 | 0 |
| 8 | Oct 7 | SRE Book ch. 23 | 29 | 0 |
| 9 | Oct 14 | Workbook ch. 14 | 14 | 0 |
| 10 | Oct 21 | Workbook ch. 16 | 18 | 0 |
| 11 | Nov 2 | Workbook ch. 2 and 3 | 43 | 0 |
| 12 | Nov 9 | SRE Book ch. 6; Workbook ch. 4 | 28 | 0 |
| 13 | Nov 18 | Workbook ch. 9 | 22 | 0 |
| 14 | Nov 30 | Workbook ch. 18 | 19 | 0 |
| 15 | Dec 7 | SRE Book ch. 12 | 19 | 0 |
| | | **Total** | **547** | **11** |

- **Weeks 1 to 3 required 284 pages, 52% of the semester, in the first 12 days.** That is 95 pages a week. Weeks 4 to 15 required 263 pages, 22 a week.
- **The heavy part was not the SRE books.** Of the 284 pages, 220 were textbook chapters (100) and research papers (120). The three papers are 49 printed pages in two columns, about 42,000 words.
- **Thirty-four students were enrolled on or after the first class day and 11 dropped (32%).** Thirty-two were enrolled before the first class, one added that day, and one added and dropped on Aug 26. The section stood at its cap of 33 from the first day until the first drop. Canvas dates the drops Aug 23, Aug 24, Aug 25 (2), Aug 26 (4), Aug 31 (2) and Sep 8.
- **Ten students dropped in the 13 days before the Sep 1 cut and one in the 14 days between the cut and the Sep 15 drop deadline.** Eight had gone by Aug 26, the day the first chapter quiz was due. The last drop was Sep 8.
- The instructor's read is that the reading load drove the drops, and the timing fits: the drops all but stopped at the cut, while dropping stayed open for two more weeks. The dates cannot separate the load from the usual front-loading of drops in the first two weeks or from the rule that drops students who miss either of the first two classes, and there is no earlier offering to compare with. No reason was recorded for any drop, and no student raised the load on a discussion board.
- **The pivot held.** From week 7 every required reading was one or two SRE book chapters: 219 pages over nine weeks, 14 to 43 a week. Over the semester the SRE books supplied 283 of the 547 pages.
- **Four more students stopped before the end.** Nineteen of the 23 who stayed enrolled sat the final, and the other four were reported as unauthorized withdrawals. One stopped submitting in September; three were still submitting in November or December. Of the 34 who started, 19 finished with a final exam.

### Programming assignments: good one at a time, no arc

The instructor's read: every assignment that was assigned worked. The programming assignments were great but lacked cohesion, and there was no culminating piece for SLOs and incident management.

| Assignment | Kind | Topic (week) | Published to due | Submitted of 23 | Late | Full credit |
|---|---|---|---|---|---|---|
| Deploy Apps to Google Cloud | guided lab | setup (1) | Aug 21 to Sep 11 | 11 | 0 | 18 |
| Modeling Workload Runtime Parameters and Cluster PUE | programming, Go | datacenter power (2) | Aug 25 to Sep 8 | 20 | 2 | 19 |
| Network Topology Back-of-the-Envelope Calculations | worked | networking (4) | Sep 9 to Sep 16 | 18 | 0 | 13 |
| Incident Postmortem: cs30.app | worked | a real outage, before postmortems were taught | Sep 13 to Sep 21 | 21 | 1 | 21 |
| Terraforming my MoTD | programming, OpenTofu and Go | infrastructure as code | Sep 9 to Sep 23 | 18 | 3 | 14 |
| My MoTD with gRPC | programming, extends Terraforming | RPC (5) | Sep 15 to Oct 6 | 15 | 10 | 12 |
| Simple Pub/Sub | programming, Go, new codebase | pub/sub (6) | Sep 30 to Oct 13 | 16 | 3 | 13 |
| SLO Game | programming and written, Go, new codebase | SLOs (11) | Oct 31 to Nov 16 | 17 | 9 | 12 |
| Formal Postmortem: cs30.app | worked | postmortems (13) | Nov 17 to Nov 30 | 16 | 9 | 9 |

Deploy Apps shows 11 canvas submissions and 18 full scores; how credit was assigned is not recorded.

- **Those who submitted nearly always got full marks.** Every rubric row of every programming assignment was full for at least 82% of graded submissions; the lowest was 14 of 17. That fits the instructor's read that the assignments worked. It also means the scores show who did the work, not how well.
- **Five programming assignments used four unrelated codebases.** Only My MoTD with gRPC built on an earlier assignment. The PUE simulator, the MoTD service, the pub/sub broker and the SLO evaluator share no code, service or data.
- **The SLO and incident weeks never touched a running service.** SLO Game evaluates supplied per-minute data for a fictional game. Both postmortems are about an outage in a system the students neither built nor operated. No assignment had students choose an SLI for something they deployed, watch it, respond to a failure, and write that up.
- **The proctored check disagrees for one pair.** In-class quiz 3, on the two MoTD assignments, had a median of 8 of 50 scored points over 19 papers, with 11 at 10 or fewer. Quizzes 1, 4 and 5 had medians of 35, 36 and 50. Twelve of 15 gRPC submissions had full credit at home.
- **Effort faded.** Submissions went from 18 to 21 of 23 in September to 15 to 17 from October on, and late submissions from 2 of 20 to 9 of 17 and 9 of 16.

### Worked assignments

The instructor's read: the course could have used more of the worked assignments. They were a great chance to apply theory at a conceptual level.

- **There were three, and two came from one lucky event.** Network Topology came from the designers' week 3 handout. The other two exist because a real outage with a complete raw log happened in the instructor's other course on Sep 10.
- **The September incident writeup had the highest submission of any assignment, 21 of 23.** It was given before postmortems were taught, on purpose, and repeated in November against a rubric as a before-and-after pair.
- **Their rubrics showed a spread where the programming rubrics did not.** On the Formal Postmortem, 10 of 16 had full credit for action items against 13 to 16 of 16 on the other rows. On Network Topology the two rows that asked for an explanation were the only ones anyone lost points on.
- **No worked assignment covered weeks 5 to 12.** The designers' folder has a pub/sub practice sheet with capacity calculations (Sep 22) that was not used.
- **The concepts that stayed weak on the exams are the kind a worked assignment practices.** Overload arithmetic, quorum sizing and pub/sub delivery are calculations and short arguments like the ones Network Topology asked for, and none had one. See "Concepts students missed".
- **Feedback on one arrived after the exam it prepared for.** Network Topology was due Sep 16 and graded Oct 6, eight days after midterm 1.

### Assignments created too late

The instructor's read: some assignments were created too late.

- **Nine assignments covered seven of the fifteen weeks.** Weeks 3, 7 to 10, 12, 14 and 15 had none on their topic: compute, cascading failures, critical state, configuration, release engineering, monitoring, the engagement model and troubleshooting.
- **The schedule bunched and then went silent.** Five assignments were due in the 16 days from Sep 8 to Sep 23. None was due from Oct 13 to Nov 16, 34 days that cover weeks 9 to 11 and midterm 2.
- **The designers' homework was being finished as the term ran.** The files in their folder were last changed on Sep 1 (week 2, a week after the PUE lab was published), Sep 8 (week 3 handout), Sep 30 (week 6), Oct 6 (week 7) and Oct 19 (week 11).
- **Two of those were final only after their week had been taught.** The week 7 cascading-failure lab was last changed the day after week 7's last session and was never assigned. The week 6 homework was last changed a week after pub/sub was taught and two days after the midterm that examined it; Simple Pub/Sub was published that day.
- **One piece was ready all term and not assigned:** a week 13 lab that builds a load balancer (Jul 7), which is not about incident response.

### Concepts students missed

Every item on the three exams was read from the graded papers (21, 21 and 19 papers). The rule for "weak" and the full map are under Supporting information.

| Concept | Taught | Practiced | Assessed | Reading |
|---|---|---|---|---|
| Pub/sub delivery (backpressure, exactly-once, ordering) | Sep 23, one combined session | none before the exam; Simple Pub/Sub was published Sep 30 | midterm 1, Sep 28: full credit on 4, 6 and 9 of 21; top half 3, 4 and 7 of 10. Not examined again | needs more coverage |
| Quorums and consensus | Oct 7 and 12; the designers' second deck is a placeholder | none | midterm 2: 4, 8, 6 and 9 of 21 on four items. Final: 8 of 19, top half 6 of 9 | needs more coverage |
| Overload arithmetic (retry amplification, queue latency, crash loops) | Sep 30 and Oct 5 | none | midterm 2: 8, 7 and 10 of 21. Final, retry amplification again: 9 of 19 | needs more coverage |
| Configuration design | Oct 14 and 19 | none | midterm 2: 8 and 4 of 21 on two items; four other items 60% to 69% | needs more coverage |
| Golden signals | week 1 lecture and study guide; the chapter was assigned in week 12 | none | midterm 1: 11 of 21. Midterm 2: 6 of 21. Not on the final | needs more coverage |
| Error budget policy | Nov 2 and 4 | SLO Game written part, 14 of 16 full, returned Nov 30 | final: 4 of 19, top half 4 of 9 | sound at home, weak in the exam room; one exam item |
| Hand-written code for the MoTD assignments | | both MoTD assignments, 14 of 18 and 12 of 15 full | in-class quiz 3: median 8 of 50 scored points | sound at home, weak in the room |

- **The weak concepts are mostly the unpracticed ones.** The five marked "needs more coverage" had no practice between being taught and being examined. Three are from weeks 7 to 9, which had no assignment, and the pub/sub assignment came after its exam. Only error budget policy was weak after being practiced and returned, and that rests on one exam item.
- **Quorum sizing did not move between the midterm and the final** (8 of 21, then 8 of 19). The midterm 2 key was posted 15 days after the exam, and nothing practiced the idea in between.
- **Pub/sub was taught in one session five days before the exam** and its assignment came after. It was the weakest week of the term, 46% over three scored items.
- **Golden signals were examined twice before their chapter was assigned** and got worse the second time.

### The next offering and the second edition

The next offering is fall 2027. The instructor and the course designer want it and later offerings built on the SRE books.

- **This term already ended up there.** Fifteen required chapters came from the two books: seven from the SRE Book first edition (ch. 1, 2, 6, 7, 12, 22, 23) and eight from the Workbook (ch. 2, 3, 4, 9, 10, 14, 16, 18).
- **The second edition supplements the first; it does not replace it.** Its preface says the chapters "don't map one to one", that evergreen topics covered well in the first edition were left out, and that the book is best thought of "as a supplement to that book, rather than a wholesale replacement". The editors' list for aspiring SREs starts with the first edition and then names second-edition ch. 1, 3 and 10. Google's Oct 12 announcement calls the same book "completely rewritten".
- **So nothing built this term is obsolete.** The six weeks keyed to first-edition chapters (1, 2, 7, 8, 12 and 15) keep their study guides, quiz banks and exam questions.
- **Access is not a constraint.** The second edition is not free on sre.google, but students have access to every O'Reilly book, as they did for the readings of weeks 5 and 6.
- **The constraint is the page budget.** Listings disagree on the book's length (600 and 796 pages). Over 23 chapters that is roughly 26 to 35 pages a chapter, a full week at this term's load after the cut. Adding a second-edition chapter beside an existing one would about double that week. No chapter has been measured.
- **The shift in focus bears on two weeks.** The preface says the edition moves toward the sociotechnical side of SRE and that readers are now "unlikely to build your own load balancer or your own distributed consensus system with Paxos". Week 8, on consensus, was the weakest SRE-book week on the exams, and the designers' unassigned week 13 homework is a load balancer build.
- **It brings other companies into the reading.** The second edition has case studies from Disney, Etsy, Microsoft and Spotify, which speaks to the wish for voices from outside Google.

A first mapping, made from the preface's chapter titles and one-line descriptions only:

| Week and topic | Required this term | Second-edition candidates | Note |
|---|---|---|---|
| 1 introduction | SRE Book ch. 1 and 7; Workbook ch. 10 | ch. 1 Introduction; ch. 2 The Value of Reliability; ch. 4 The Cultural Context of SRE | the three the editors say to start with. Ch. 2 covers sublinear scaling and ch. 4 psychological safety, both in the week 1 study guide |
| 2 datacenters and 3 compute | *The Datacenter as a Computer* ch. 2, 3 and 9; SRE Book ch. 2; three papers | ch. 3 Trends in Production; ch. 15 Capacity Planning; ch. 20 How SRE Supports AI | ch. 20 covers TPU capacity planning, the premise of the PUE lab. No description mentions power or cooling |
| 4 networking | *The Datacenter as a Computer* section 6.4 | none | |
| 5 RPC and 6 pub/sub | *Designing Data-Intensive Applications* sections | none | |
| 7 cascading failures | SRE Book ch. 22 | ch. 17 Designing for Resilience; ch. 15 Capacity Planning | graceful degradation, adaptive throttling, load shedding |
| 8 critical state | SRE Book ch. 23 | ch. 16 Data Management | replication, backup and restore; not consensus |
| 9 configuration | Workbook ch. 14 | ch. 18 Platform Engineering in SRE | adjacent, not the same topic |
| 10 release engineering | Workbook ch. 16 | ch. 14 Testing | testing in production, fault injection |
| 11 SLOs | Workbook ch. 2 and 3 | ch. 8 Service Level Objectives | includes alerting rules, which were supplementary this term |
| 12 monitoring | SRE Book ch. 6; Workbook ch. 4 | ch. 9 Observability and Monitoring | OpenTelemetry |
| 13 incidents and postmortems | Workbook ch. 9, and ch. 10 from week 1 | ch. 10 Incident Management and On-Call; ch. 11 Learning from Incidents; ch. 12 Safety Engineering with STPA and CAST | ch. 10 is on the editors' list for newcomers |
| 14 engagement model | Workbook ch. 18 | ch. 7 SRE Engagement Models | |
| 15 troubleshooting | SRE Book ch. 12 | ch. 19 SRE at the Tipping Point; ch. 21 How AI Supports SRE; ch. 23 Future of SRE | a possible closing week on AI and the outlook |
| the MoTD assignments | no SRE book reading | ch. 13 Automation and Tooling | |

Not placed: ch. 5 (hiring and careers), ch. 6 (organizational structures) and ch. 22 (diverse environments).

### What the records showed that nobody raised

- **Only the proctored measures can tell students apart.** Chapter quizzes (first-attempt median 100 on all fourteen) and assignment rubrics (full marks for nearly everyone who submits) carry 19% of the grade and no information about what was learned.
- **Feedback often came too late to use.** In-class quiz 4 was returned 29 days after it was taken, the midterm 2 key came 15 days after the exam, and SLO Game was graded 14 days after it was due.

## Root causes

1. **Nobody had measured the reading list.** It was a list of titles. Three papers read as a short list and are 120 pages of text.
2. **The heaviest reading sat inside the add/drop period.** The SRE books treat datacenters and compute in 10 pages, so weeks 2 and 3 drew on a textbook and research papers, while every topic from week 7 on has a chapter of its own.
3. **The load was a known risk with no tripwire.** The Aug 12 welcome announcement said the reading was heavy, had been cut once, and that the instructor was reluctant to ask for more cuts. Nothing said what evidence would change that or when it would be checked.
4. **Assignments were written during the term, by the designers and by the instructor, a week at a time.** Each was shaped by that week's topic. No plan existed for what the set would add up to, so nothing was reused and nothing was set aside as the last piece.
5. **Practice was not scheduled against the exams.** Nothing required each examined topic to have an assignment, or that assignment to be returned before the exam. Topics whose homework was ready in time got practice; the rest did not.
6. **There was no slack between an assignment being written and its week.** The instructor's were published 7 to 21 days before they were due, and the designers' week 6 and week 7 homework were final after those weeks had been taught. Whatever slipped could not be assigned, which is how eight weeks ended up with none.
7. **Worked assignments were not a planned category.** Two of the three exist because of an outage nobody arranged, and nothing put one in the weeks that had no programming assignment.
8. **The take-home measures cannot fail anyone who tries.** With three open-book attempts and rubrics that the autograder satisfies, weak concepts first show up on an exam, when the weeks that could have retaught them are over. Although, the chapter quizzes are more to incentivize students to think about the subject before class rather than assessing knowledge.

## Trigger, detection and response

| Problem | Began | First noticed | Noticed by | Response | Days from start to response |
|---|---|---|---|---|---|
| Reading load | Aug 19, first class with the full list posted | Aug 26 to 31, after 8 and then 10 drops | the instructor and the course designer, from enrollment | Sep 1: required reading cut, the rest made supplementary | 13 |
| No assignment for weeks 7 to 10 | Oct 13, last due date before the gap | end of term | the instructor, looking back | none during the term | not addressed |
| No culminating SLO and incident work | Oct 31, SLO Game published as a standalone | end of term | the instructor, looking back | none during the term | not addressed |
| Weak concepts (consensus, overload arithmetic) | Oct 28, midterm 2 | Nov 3, when midterm 2 was graded | the grades | key posted Nov 12; two questions repeated on the final, results unchanged | 15 |

- The course had no detection of its own for load: the first signal was students leaving. A page count beside each reading before the term, or a workload question at the end of week 1, would have shown it sooner.
- The assignment problems had no signal during the term at all, because every assignment scored well.

## Resolution

- **Sep 1:** required reading cut. Week 4 went from a textbook section plus two papers to the 11-page section alone.
- **Sep 13 and 19:** weeks 5 and 6 built on single sections of *Designing Data-Intensive Applications*.
- **Sep 26:** weeks 7 to 15 built from SRE book chapters, one or two a week, with study guides capped at 20 questions.
- **Sep 13 and Nov 17:** the cs30.app outage turned into two worked assignments.

Not resolved: the assignment arc, the missing culminating piece, practice for weeks 7 to 10, and where second-edition chapters enter the syllabus.

## Lessons learned

### What went well

- The topics the instructor wanted students to leave with were examined and mostly answered: datacenters 70%, SLOs 67%, incident response 80%.
- The reading was cut 13 days into the term on a joint decision, and the cut held for twelve weeks.
- The pivot cost students nothing. The SRE books are free online and have a chapter for every topic from week 7 on, each 14 to 29 pages.
- One or two chapters a week gave the study guide, the chapter quiz and the exam questions a single source. The Sep 23 announcement told students to study from the reading and the study guide, not the slides.
- Every assignment that was assigned worked, in the instructor's view. On every programming rubric row at least 82% of graded submissions had full marks.
- A real incident became a before-and-after pair of worked assignments, and the first had the best submission rate of the term.
- The designers' week 2 and week 3 material gave the two assignments on the instructor's named topics (PUE and network topology).
- In-class quiz 5 showed the SLO Game work was the students' own: 15 of 16 papers at 45 or more of 50.
- All four guest sessions with Google SREs happened, and the instructor's read is that they gave color to the topics.

### What went poorly

- More than half the semester's required reading was due in the first 12 days.
- Eleven of 34 students dropped, and the reading was cut after ten had gone.
- Four more stopped before the final. Nineteen of 34 finished.
- Five programming assignments, four codebases, and no assignment in which students ran what they built.
- Nothing was due for 34 days, across the weeks that then scored lowest on an exam.
- Eight of the fifteen weeks had no assignment, and two of the designers' assignments were final only after their weeks had been taught.
- Pub/sub, consensus, overload arithmetic and configuration were examined with no practice first.
- Nothing short of an exam could show a concept was not landing.

### Where we got lucky

- **An outage happened in week 4 with a complete raw log.** Two of the three worked assignments depend on it. The log is in the repo, so the pair can be reused, but the next offering cannot count on a fresh one.
- **The SRE books had a free chapter of 14 to 29 pages for every topic from week 7 on.** The same pivot was not available for weeks 2 to 6, where the books are thin.
- **Weekly calls with the course designer were already running,** so the reading could be reviewed and cut within days.
- **The drops stopped at 23, six above the normal section minimum of 17.** Nineteen of the 23 sat the final.
- **Students already had access to every O'Reilly book,** so a second edition that is not free online costs them nothing. Nobody arranged that for this course.

## Action items

P0 is before final grades are submitted. P1 is before the fall 2027 offering starts. P2 is when convenient. Letter grades were reported on Dec 17, so there is no P0 item.

| # | Action item | Type | Priority | Owner | Done when |
|---|---|---|---|---|---|
| 1 | Read the second-edition chapters named in the mapping table and record each one's page count beside the chapter it would join or replace. | investigate | P1 | instructor | the mapping table in this document has a page count for every candidate chapter |
| 2 | Decide week by week whether the required reading stays, swaps to a second-edition chapter or adds one, including whether week 8 stays on consensus internals. | investigate | P1 | instructor | `canvas/modules` lists the chosen readings and `COURSE_INFO.md` names all three books as the texts |
| 3 | Set a weekly budget for required reading and record a page count beside every reading in `canvas/modules`. This term ran 11 to 43 pages a week after the cut with no drops. | prevent | P1 | instructor | every module shows its page total and none exceeds the budget |
| 4 | Rebuild weeks 2 and 3 inside the budget: sections of *The Datacenter as a Computer* in place of whole chapters, at most one paper, and second-edition ch. 3, 15 or 20 if item 1 shows one fits. | prevent | P1 | instructor | weeks 1 to 3 are each within the budget and their study guides and quizzes are regenerated |
| 5 | Ask the designers which of the week 2 and 3 readings must stay required, and for decks that follow the chosen chapters. | investigate | P1 | course designer | the designers' reading list marks each reading required or supplementary with a page count |
| 6 | Add a two-question workload check to the week 1 and week 3 modules, and record the reason when a student who drops gives one. | detect | P1 | instructor | the checks are in the modules and their answers are in the next postmortem |
| 7 | Plan the programming assignments as one service that grows over the term (deploy with infrastructure as code, add RPC, add messaging, then instrument it), and write the plan before the first one is published. | prevent | P1 | instructor | the assignment list states what each programming assignment reuses from the one before |
| 8 | Add a culminating assignment for weeks 11 to 13 on the students' own service: choose SLIs and an SLO, run it through a fault the instructor injects, respond with assigned roles, and write the postmortem. It takes the place of SLO Game's standalone program and of the second cs30.app writeup. | prevent | P1 | instructor | the schedule shows it due after week 13 and its rubric has rows for the SLO, the response and the postmortem |
| 9 | Add a worked assignment for each topic examined without practice: pub/sub delivery, overload arithmetic, quorum sizing and configuration design. Start from the designers' pub/sub practice sheet and the scenario in their week 7 lab. Fund the points from the 3% left by the study discussions. | prevent | P1 | instructor | each of weeks 6 to 9 has a worked assignment due before the exam that covers it |
| 10 | Finish every assignment for the term, with its rubric and a passing reference solution, before the first class of fall 2027. | prevent | P1 | instructor | each assignment in `canvas/assignments` has its spec, rubric and solution committed before the first class |
| 11 | Have the designers' homework for the term final before the first class of fall 2027. | prevent | P1 | course designer | no homework file in the shared folder changes after the first class |
| 12 | Schedule every assignment and in-class quiz so it is graded and returned before the exam on its topic. | prevent | P1 | instructor | the schedule lists a return date for each, and each is earlier than the exam |
| 13 | Keep the cs30.app incident as the "before" writeup, given before postmortems are taught. | keep | P1 | instructor | it is on the schedule ahead of the postmortem reading, with the log from `canvas/assignments` |
| 14 | Keep a full week each for datacenter power, networking, SLOs, incident management and postmortems, none of them in a combined session. | keep | P1 | instructor | `SCHEDULE.md` shows two sessions for each |
| 15 | Keep one or two SRE book chapters a week as the only source for the study guide, chapter quiz and exam questions. | keep | P1 | instructor | every module from week 1 lists at most two required readings |
| 16 | Give pub/sub two sessions or move it out of the week before an exam. | prevent | P1 | instructor | `SCHEDULE.md` no longer has pub/sub as a single session five days before midterm 1 |
| 17 | Move the golden-signals question to an exam after its chapter, or assign the chapter's section in week 1. | repair | P1 | instructor | the question's exam covers the week its reading is assigned |
| 18 | Keep the guest sessions, each on the topic of its week. | keep | P1 | instructor | at least four guest dates are in `SCHEDULE.md` before the first class |
| 19 | Find an SRE from a company other than Google to give one of the guest sessions. | investigate | P1 | instructor | a confirmed guest from another company is on the schedule |

## Timeline

- **May 2026** --- weekly preparation calls between the instructor and the course designer begin.
- **Aug 12** --- welcome announcement: the reading is heavy and has already been cut once.
- **Aug 19** --- first class. 32 enrolled, 33 by the end of the day, which is the cap. Week 1 reading: 54 pages.
- **Aug 23 to 26** --- eight students drop. Week 2 reading: 110 pages. First chapter quiz due Aug 26.
- **Aug 31** --- week 3 begins with 120 pages. Two more drop.
- **Sep 1** --- required reading cut; the rest becomes supplementary.
- **Sep 8** --- last drop. PUE lab due.
- **Sep 10** --- certificate outage in the instructor's other course; assigned as an incident writeup on Sep 13.
- **Sep 8 to 23** --- five assignments due in 16 days.
- **Sep 15** --- drop deadline. No drops since Sep 8.
- **Sep 23** --- pub/sub taught in one combined session.
- **Sep 26** --- weeks 7 to 15 built from SRE book chapters.
- **Sep 28** --- midterm 1 (weeks 1 to 6).
- **Sep 30** --- Simple Pub/Sub published.
- **Oct 6** --- the designers' week 7 lab is last changed, the day after week 7's last session.
- **Oct 12** --- Google announces the second edition of *Site Reliability Engineering*.
- **Oct 13** --- Simple Pub/Sub due. Nothing else is due until Nov 16.
- **Oct 14** --- study discussions discontinued.
- **Oct 19, Oct 21, Nov 4, Dec 2** --- guest sessions with Google SREs.
- **Oct 28** --- midterm 2 (weeks 7 to 10).
- **Oct 31** --- SLO Game published.
- **Nov 12** --- midterm 2 key and in-class quiz 4 returned.
- **Nov 16** --- SLO Game due.
- **Nov 30** --- Formal Postmortem due.
- **Dec 7** --- last class.
- **Dec 14** --- final exam, 19 papers.
- **Dec 17** --- letter grades reported: 6 in the A range, 9 in the B range, 4 in the C range, 4 unauthorized withdrawals.

## Supporting information

### How pages were counted

- **SRE Book and Workbook:** the online chapters have no page numbers. The word count of each chapter's page on sre.google was divided by 350. The count includes the site's navigation text, under one page per chapter.
- ***The Datacenter as a Computer*, 4th ed.:** printed page ranges (ch. 2 pp. 9 to 18, ch. 3 pp. 19 to 53, ch. 9 pp. 213 to 267, section 6.4 pp. 143 to 153).
- **Research papers:** the word count of each PDF divided by 350. Borg is about 13,900 words, the Google File System 14,400 and Chubby 13,700.
- ***Designing Data-Intensive Applications*, 2nd ed.:** behind a login. Weeks 5 and 6 are estimated from the same sections of the first edition. **TODO:** replace with second-edition counts.
- SRE Book ch. 2 is listed in weeks 2 and 3 and counted once, in week 2.
- Drops are dated by canvas, which can trail the registrar by a day, and are counted from a week's first lecture to the day before the next week's.

### How exam items were read

- Midterm 1 and the final: the per-question marks printed on each graded paper attached in canvas. Midterm 2: the grading tool's per-question export of Nov 1.
- The marks reproduce the canvas totals for all 19 final papers and 19 of 21 midterm 1 papers. Two midterm 1 papers were later regraded by 3 points in all, and one midterm 2 paper on three questions; those changes are not in the item counts.
- An item is **weak** when fewer than half the papers have full credit and it is in the bottom quarter of its exam by share of points, or when it is weak again on a later exam. Each weak item was then checked against the top half of the class by exam total (10 papers, 9 on the final).
- "Share" is points earned over points possible across all papers. Counts in parentheses are papers with full credit.

### Concept map

M1, M2 and F are midterm 1, midterm 2 and the final.

| Week and topic | Items | Mean share | Items (share, full credit) |
|---|---|---|---|
| 1 introduction | 8 | 65% | M1 Q2 toil 90% (18/21); M1 Q3 golden signals 60% (11/21); M1 Q4 graceful degradation 69% (14/21); M1 Q5 sub-linear scaling 88% (17/21); M1 Q18 hidden dependencies 71% (13/21); M1 Q19 what distribution buys and costs 79% (12/21); M2 Q2 golden signals 43% (6/21); M2 Q27 fallacies of distributed computing, bonus 24% (4/21) |
| 2 datacenters | 8 | 70% | M1 Q6 PUE by hand 60% (12/21); M1 Q7 rack as a failure domain 88% (17/21); M1 Q8 cattle, not pets 81% (16/21); M1 Q9 overcommitting resources 67% (11/21); M1 Q10 shared fate 67% (13/21); M1 Q11 overcommitment on a virtual host 64% (13/21); M1 Q20 draining 69% (13/21); F Q2 PUE by hand 68% (11/19) |
| 3 compute | 2 | 62% | M1 Q12 cluster primitives 74% (15/21); M1 Q21 naming service against DNS 50% (5/21) |
| 4 networking | 2 | 49% | M1 Q13 oversubscription above the ToR 31% (5/21); M1 Q14 what SDN adds 67% (13/21) |
| 5 RPC and encoding | 6 | 69% | M1 Q15 protobuf field numbers 55% (10/21); M1 Q16 RPC timeout ambiguity 81% (16/21); M1 Q17 idempotent retry 69% (13/21); M1 Q22 forward compatibility 62% (11/21); M1 Q23 built-in serialization 81% (15/21); F Q3 idempotent retry 68% (9/19) |
| 6 pub/sub | 4 | 35% | M1 Q24 producers outrun consumers 52% (6/21); M1 Q25 exactly-once delivery 33% (4/21); M1 Q26 redelivery and ordering 52% (9/21); M1 Q27 kinds of decoupling, bonus 2% (0/21) |
| 7 cascading failures | 9 | 66% | M2 Q4 N+2 capacity 88% (18/21); M2 Q5 full-queue latency 52% (7/21); M2 Q6 crash-loop hysteresis 57% (10/21); M2 Q7 cascade trigger 71% (11/21); M2 Q8 circuit breakers 62% (11/21); M2 Q9 retry amplification 64% (8/21); M2 Q10 deadline propagation 67% (9/21); M2 Q11 randomized backoff 69% (12/21); F Q4 retry amplification 63% (9/19) |
| 8 critical state | 6 | 52% | M2 Q12 CAP under partition 69% (9/21); M2 Q13 why a majority quorum 40% (4/21); M2 Q14 quorum sizing 48% (8/21); M2 Q25 locks as leases 55% (6/21); M2 Q26 consensus throughput 55% (9/21); F Q5 quorum sizing 47% (8/19) |
| 9 configuration | 6 | 57% | M2 Q15 user-centric configuration 43% (8/21); M2 Q16 dynamic defaults 62% (10/21); M2 Q17 configuration as code or data 60% (12/21); M2 Q18 semantic validation 67% (11/21); M2 Q19 properties of a safe change 43% (4/21); M2 Q20 hermetic configuration 69% (11/21) |
| 10 canarying | 5 | 78% | M2 Q21 canary and control 88% (16/21); M2 Q22 canary error-rate arithmetic 48% (10/21); M2 Q23 one canary at a time 93% (18/21); M2 Q24 choosing canary metrics 79% (12/21); F Q27 canary error-rate arithmetic, bonus 84% (16/19) |
| 11 SLOs | 5 | 67% | F Q6 cost of another nine 92% (17/19); F Q7 error budget arithmetic 66% (11/19); F Q8 where to measure an SLI 76% (14/19); F Q9 error budget policy 34% (4/19); F Q10 independence assumption 66% (8/19) |
| 12 monitoring | 4 | 75% | F Q11 symptom against cause 66% (8/19); F Q12 mean against distribution 66% (7/19); F Q13 actionable pages 74% (11/19); F Q14 metrics against logs 95% (17/19) |
| 13 incidents and postmortems | 6 | 73% | M2 Q3 what triggers most incidents 62% (10/21); F Q15 three Cs 71% (10/19); F Q16 incident roles 92% (17/19); F Q17 mitigate before root cause 63% (8/19); F Q18 drills 92% (17/19); F Q20 blameless fix 61% (10/19) |
| 14 engagement model | 4 | 66% | F Q19 developers keep some operations 55% (9/19); F Q21 spending spare error budget 76% (14/19); F Q22 handing a service back 53% (9/19); F Q26 SLO before launch 82% (14/19) |
| 15 troubleshooting | 3 | 64% | F Q23 problem report 55% (6/19); F Q24 which hypothesis first 76% (12/19); F Q25 bisection 61% (8/19) |

Concepts with no exam item: automation (SRE Book ch. 7, week 1), infrastructure as code, and anything from the supplementary readings.

### Sources

- The instructor's account, given on 2026-12-18, and the instructor's later answers the same day: the drop deadline, the section cap and minimum, the guest sessions, students' O'Reilly access, the assignments, and the term of the next offering.
- `git log` for this repo (89 commits, Aug 17 to Dec 13) and the earlier history in the courses repo, `canvas/modules`, `canvas/assignments`, `SCHEDULE.md`, `COURSE_INFO.md`, the `AGENTS.md` files, the exams and their keys, and the designers' `SJSU_2026` folder with its file dates as last synced on or after Oct 20.
- The canvas API for course 1632479, read on 2026-12-18: enrollments in every state, assignments, submissions with rubric assessments, quiz attempt histories, announcements and discussion threads.
- The instructor's letter-grade file dated 2026-12-17, read for the grade distribution only.
- The graded exam papers attached to canvas submissions, and the midterm 2 per-question export.
- The second edition: its preface, supplied by the instructor; Google Cloud's announcement of Oct 12, 2026 (cloud.google.com/blog/products/devops-sre/sre-book-second-edition), the book list at sre.google/books, and InfoQ's report of Nov 17, 2026. All read on 2026-12-18.

### Not examined

- **Gradebook reconciliation and autograder operations.** A records-only draft of Dec 14 covered them. It was set aside at the instructor's direction as the wrong focus and is kept as `POSTMORTEM-2026-12-14-draft.md`. Nothing in this document was taken from it.
- The second edition's chapters. Only the preface was read, so the mapping rests on titles and one-line descriptions, and no chapter has a page count.
- Per-question marks on the in-class quizzes, which exist only as handwriting on scans.
- Per-question statistics for the chapter quizzes. Each question was seen by about nine students.
- iClicker session data, lecture recordings, and anything students said outside canvas.
- SOTE results.

### Still to add (TODO)

- SOTE response rate and what the comments say about the subject, the reading and the assignments.
- Second-edition page counts for the *Designing Data-Intensive Applications* sections.
- The course designer's review of this document.
