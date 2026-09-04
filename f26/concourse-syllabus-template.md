# concourse syllabus

> instructions for claude: fill the concourse syllabus web form using the values below. match each `##` heading to the corresponding syllabus section/item in concourse. put the body text into the item's rich-text field. anything under a `notes:` subheading goes in that item's "notes" field (student-visible). leave any institutional/locked items untouched. do not edit fields that show a lock icon.

## course information

- **course:** CMPE 189 - Site Reliability Engineering for Cloud
- **section:** 03
- **class number:** 49976
- **term:** Fall 2026
- **credit hours:** 3
- **meeting times:** MW 1:30-2:45 PM
- **location:** SH 212
- **modality:** in-person
- **prerequisites:** Instructor consent

## contact information

- **instructor:** Ben Reed (course designed by Salim Virji at Google)
- **email:** ben.reed@sjsu.edu
- **office:** ENG 277
- **office hours:** ENG 277 Mon 3-4:30PM, Wed 9-10AM, Thurs 10-12AM
- **preferred contact method:** Canvas inbox
- **phone:** 408 924-5174
- **website:** https://ben.homeofcode.com

notes:
Office hours end early if there is no one waiting 10 minutes before the end of the office hour. You do not need an appointment for office hours. They are first come/first serve.

## description

Hands-on introduction to site reliability engineering (SRE). Topics include datacenter infrastructure, virtualization, storage, and scalability. Application lifecycle management from build to deployment to observability. Capacity management. Cross-application security. Hands-on projects using industry best practices, RPC frameworks, and observability tools.

Letter Graded

## objectives / outcomes

course learning outcomes (CLOs):

1. Deploy and manage applications in datacenters.
2. Identify essential metrics to *measure* service performance
3. Create and deploy automation to maintain system performance.
4. *Develop* Service Level Objectives based on program-level metrics.
5. Use post-mortems to improve systems after failures.

notes:
## materials

- **required text:**
  - B. Beyer, N. R. Murphy, D. K. Rensin, K. Kawahara, and S. Thorne, *The Site Reliability Workbook: Practical Ways to Implement SRE*. Sebastopol, CA: O'Reilly Media, 2018. [Online]. Available: https://sre.google/workbook/table-of-contents/
- **supplementary:**
  - B. Beyer, C. Jones, J. Petoff, and N. R. Murphy, *Site Reliability Engineering: How Google Runs Production Systems*. Sebastopol, CA: O'Reilly Media, 2016. [Online]. Available: https://sre.google/sre-book/table-of-contents/
  - H. Adkins, B. Beyer, P. Blankinship, P. Lewandowski, A. Oprea, and A. Stubblefield, *Building Secure and Reliable Systems*. Sebastopol, CA: O'Reilly Media, 2020. [Online]. Available: https://google.github.io/building-secure-and-reliable-systems/raw/toc.html
  - C. Majors, L. Fong-Jones, and G. Miranda, *Observability Engineering: Achieving Production Excellence*. Sebastopol, CA: O'Reilly Media, 2022. [Online]. Available: https://learning.oreilly.com/library/view/observability-engineering/9781492076438/
  - M. Kleppmann and C. Riccomini, *Designing Data-Intensive Applications*, 2nd ed. Sebastopol, CA: O'Reilly Media, 2026. [Online]. Available: https://learning.oreilly.com/library/view/designing-data-intensive-applications/9781098119058/
  - L. A. Barroso, U. Hölzle, and P. Ranganathan, *The Datacenter as a Computer: Designing Warehouse-Scale Machines*, 3rd ed. San Rafael, CA: Morgan & Claypool, 2018.
- **articles:**
  - A. Verma, L. Pedrosa, M. R. Korupolu, D. Oppenheimer, E. Tune, and J. Wilkes, "Large-scale cluster management at Google with Borg," in *Proc. European Conf. Computer Systems (EuroSys)*, 2015. [Online]. Available: https://research.google/pubs/pub43438/
  - D. K. Rensin, "Kubernetes - Scheduling the Future at Cloud Scale," O'Reilly Media, 2015. [Online]. Available: https://research.google/pubs/pub43826/
  - R. Ananthanarayanan et al., "Photon: Fault-tolerant and Scalable Joining of Continuous Data Streams," in *Proc. ACM SIGMOD Int. Conf. Management of Data*, 2013. [Online]. Available: https://research.google.com/pubs/pub41318.html
  - M. Pandey, "Building Netflix's Distributed Tracing Infrastructure," *Netflix Technology Blog*, Oct. 2020. [Online]. Available: https://netflixtechblog.com/building-netflixs-distributed-tracing-infrastructure-bb856c319304
  - Twitter Engineering, "Deterministic Aperture: A distributed, load balancing algorithm," *Twitter Engineering Blog*, 2019. [Online]. Available: https://blog.twitter.com/engineering/en_us/topics/infrastructure/2019/daperture-load-balancer.html
  - D. McNutt, "Distributing Software in a Massively Parallel Environment," presented at *USENIX LISA '14*, Nov. 2014. [Online]. Available: https://www.usenix.org/sites/default/files/conference/protected-files/lisa_2014_talk.pdf
- **software / tools:** Programming assignments will be a significant part of this course, so access to a computer is required. Students will become familiar with the Go programming language, which we will use for the code and development in this course.

## deliverables

- **assignments:**

  Students will begin with the source code to microblogging software, and will expand and extend this over the course of the semester.

  - Course meets twice each week for 75 minutes, of which 45-50 minutes direct instruction plus engagement through iClicker.
  - Exercises represent hands-on, take-home / lab assignments.
  - There will be a quiz related to each assignment. Some quizzes will be for more than one assignment. The quiz will be simple coding questions related to the assignment. If your assignment score is more than 20% of the related quiz score, the assignment score will be adjusted so that it is not.

- **projects:** <!-- none -->
- **exams:** We have three exams (including the final); missing an exam will result in an assigned grade of 50% for the exam. Midterms are taken during class time; see the schedule.
- **participation:**

  iClicker is also used to stimulate discussions in class. It cannot be done remotely. Since students may occasionally need to miss class due to unforeseen circumstances or other commitments, 70% participation score will be logged as 100% in the gradebook. In other words, you can miss 30% of iClicker and still get 100%. Scores below 70% are prorated and you cannot get more than 100% for the iClicker component of your grade.

## evaluation

### criteria (weights)

| item | weight |
|------|--------|
| midterm 1 | 20% |
| midterm 2 | 20% |
| final | 20% |
| assignments | 15% |
| quiz | 15% |
| chapter quizzes | 4% |
| in-class iClicker | 3% |
| study discussion | 3% |

notes:
I do not grade on a curve. The exams and assignments measure what you are expected to have learned. We design exams so that everyone who masters the material in the study guides can get 100%.

I do not curve grades. I do round the reported grade up. I don't feel that it is fair that only students who beg for their grade to be rounded up get it, so I automatically round-up for everyone. So if you get an 89.1 at the end of the semester, that will be rounded to an A-. However, do not expect a 68.9 to be rounded to a C-, even if you can retroactively find some points to get it to a 69.1. The whole point of rounding is to get people that got close enough the grade they deserve without having to beg for points. Getting a 68.9 is not close to a C-.

**This class uses minimum grading: you cannot get below a 50% on any submission or exam.** For example, if you do not submit a solution or your submission falls far short and only scores 35%, you will be assigned a 50% in the grade book. **The minimum grading does not apply to cases of academic integrity.**

### grading scale

| grade | range |
|-------|-------|
| A+ | 96-100 |
| A  | 93-95 |
| A- | 90-92 |
| B+ | 86-89 |
| B  | 83-85 |
| B- | 80-82 |
| C+ | 76-79 |
| C  | 73-75 |
| C- | 70-72 |
| D+ | 66-69 |
| D  | 63-65 |
| D- | 60-62 |
| F  | below 60 |

## course policies

- **attendance:**

  I do not take attendance except for the first two classes. Students not attending either of the first two classes will be dropped to make room for students on the waiting list. Attempting to get marked as present (by having someone else attend in your place or using technological deceptions) will be considered academic dishonesty and at a minimum will result in you getting dropped from the course.

  There is a participation component of the grade in this class. **Attempting to participate remotely or using another student to substitute for your participate will be handled as an academic integrity violation.**

- **late work:** <!-- not specified in COURSE_INFO -->
- **academic integrity:**

  Individual programming assignments are not group projects. If students get help on assignments, even to resolve a stupid problem, it must be documented in the code with the name of the person rendering the help and a brief description of the help provided. Extensive help on a project will result in a reduced grade. Failure to document help, or any other forms of cheating will result in a failing grade on the assignment at a minimum and may result in failure of the course. All incidents will be reported to the Office of Student Conduct & Ethical Development. Even in open source, you cannot copy code from one open source project to another without attribution. Sharing solutions with other students, even if it is indirectly through public source repositories, falls under "aiding and abetting".

  You represent the assignments you submit as your own work, so using code from other people or AI generated code constitutes fraud and will be treated as an academic integrity violation.

- **regrade requests:** <!-- not specified in COURSE_INFO -->
- **communication / response time:** <!-- not specified in COURSE_INFO -->
- **ai / tool use:**

  To be extremely clear: **AI assistants such as ChatGPT, Claude, CoPilot, or any other assistant are not allowed in this class.** We are learning simple, conceptual skills that you need to develop on your own so that when you do use AI, you will have a foundation to productively use AI assistants. The solutions you will come up with are simple enough that if you need to use AI, there is something you need to learn. "Forgetting to turn off" an assistant, or "just checking to see if I am correct" are not valid excuses to have used an AI assistant. Violations of this policy will result in a zero on the assignment and an academic integrity report.

  **During quizzes and exams no electronics are allowed on or near your person. If you violate this policy (examples include wearing a smart watch, having earbuds, a phone in your pocket or on your desk, wearing smart glasses) you will automatically receive a 0 for the quiz or exam and have an academic integrity report filed.**

## additional items

### classroom protocols

This is your class. Please ask questions. Please come prepared. Do not engage in activity that may distract other students.

### class preparation (chapter quizzes)

To encourage preparation for class, an online chapter quiz will review the concepts for the upcoming class covered in the reading material. Students can use the reading material as references and can take the quiz multiple times, but the quiz must be done individually and using only the reading material.

## schedule

> keep each cell short. long unbroken URLs can break the printed/PDF table.

| Date | Topic |
|------|-------|
| Wed, Aug 19 | Introduction: Course Purpose, Objectives, Structure |
| Mon, Aug 24 | Datacenters and Physical Infrastructure (1) |
| Wed, Aug 26 | Datacenters and Physical Infrastructure (2) |
| Mon, Aug 31 | Compute: from single-processor to multi-processor to Cloud (1) |
| Wed, Sep 2 | Compute: from single-processor to multi-processor to Cloud (2) |
| Mon, Sep 7 | No class — Labor Day |
| Wed, Sep 9 | Communication: networking topology (1) |
| Mon, Sep 14 | Communication: networking topology (2) |
| Wed, Sep 16 | Network Protocols and RPCs (1) |
| Mon, Sep 21 | Network Protocols and RPCs (2) |
| Wed, Sep 23 | Messages: Pub Sub |
| Mon, Sep 28 | **Midterm 1** (in class; covers weeks 1–6) |
| Wed, Sep 30 | Storage and Storage Patterns (1) |
| Mon, Oct 5 | Storage and Storage Patterns (2) |
| Wed, Oct 7 | Data, consistency, and consensus (1) |
| Mon, Oct 12 | Data, consistency, and consensus (2) |
| Wed, Oct 14 | Failure Modes (1) |
| Mon, Oct 19 | Failure Modes (2) |
| Wed, Oct 21 | Deployments: Builds, Canary, Rollouts, Rollbacks (1) |
| Mon, Oct 26 | Deployments: Builds, Canary, Rollouts, Rollbacks (2) |
| Wed, Oct 28 | **Midterm 2** (in class; covers weeks 7–10) |
| Mon, Nov 2 | Identifying and Setting Service Level Objectives (1) |
| Wed, Nov 4 | Identifying and Setting Service Level Objectives (2) |
| Mon, Nov 9 | Measuring Reliability: Instrumentation, SLOs, Observability (1) |
| Wed, Nov 11 | No class — Veterans Day |
| Mon, Nov 16 | Measuring Reliability: Instrumentation, SLOs, Observability (2) |
| Wed, Nov 18 | Serving Live Traffic (1) |
| Mon, Nov 23 | Serving Live Traffic (2) |
| Wed, Nov 25 | No class — Thanksgiving |
| Mon, Nov 30 | Troubleshooting (1) |
| Wed, Dec 2 | Troubleshooting (2) |
| Mon, Dec 7 | Debugging a distributed system; course wrap-up |

**Final exam:** Monday, December 14, 2026, 1:00–3:00 PM. Covers weeks 11–15 plus cumulative material. (Per the SJSU final exam schedule: MW classes are Group I; a 1:30 PM start maps to the Monday, December 14, 1:00–3:00 PM slot.)
