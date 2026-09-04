# section

CMPE 189 Section 3: Site Reliability Engineering for Cloud

Fall 2026 | In Person | 3 Unit(s) | Mon/Wed 1:30-2:45

# Description

Hands-on introduction to site reliability engineering (SRE). Topics include datacenter infrastructure, virtualization, storage, and scalability. Application lifecycle management from build to deployment to observability. Capacity management. Cross-application security. Hands-on projects using industry best practices, RPC frameworks, and observability tools.

Prerequisite: Instructor consent

Letter Graded

# CLOs

1. Deploy and manage applications in datacenters.
2. Identify essential metrics to *measure* service performance
3. Create and deploy automation to maintain system performance.
4. *Develop* Service Level Objectives based on program-level metrics.
5. Use post-mortems to improve systems after failures.

# contact information

Instructor: Ben Reed (course designed by Salim Virji at Google)
Email: ben.reed@sjsu.edu
Preferred contact method: Canvas inbox
Office: ENG 277
Phone: 408 924-5174
Website: https://ben.homeofcode.com
Office hours: ENG 277 Mon 3-4:30PM, Wed 9-10AM, Thurs 10-12AM --- add this note about office hours: Office hours end early if there is no one waiting 10 minutes before the end of the office hour. You do not need an appointment for office hours. They are first come/first serve.

# classroom protocols

This is your class. Please ask questions. Please come prepared. Do not engage in activity that may distract other students.

I do not take attendance except for the first two classes. Students not attending either of the first two classes will be dropped to make room for students on the waiting list. Attempting to get marked as present (by having someone else attend in your place or using technological deceptions) will be considered academic dishonesty and at a minimum will result in you getting dropped from the course.

There is a participation component of the grade in this class. **Attempting to participate remotely or using another student to substitute for your participate will be handled as an academic integrity violation.**

# course materials

## Textbook

1. B. Beyer, N. R. Murphy, D. K. Rensin, K. Kawahara, and S. Thorne, *The Site Reliability Workbook: Practical Ways to Implement SRE*. Sebastopol, CA: O'Reilly Media, 2018. [Online]. Available: https://sre.google/workbook/table-of-contents/

## Supplemental Texts

2. B. Beyer, C. Jones, J. Petoff, and N. R. Murphy, *Site Reliability Engineering: How Google Runs Production Systems*. Sebastopol, CA: O'Reilly Media, 2016. [Online]. Available: https://sre.google/sre-book/table-of-contents/
3. H. Adkins, B. Beyer, P. Blankinship, P. Lewandowski, A. Oprea, and A. Stubblefield, *Building Secure and Reliable Systems*. Sebastopol, CA: O'Reilly Media, 2020. [Online]. Available: https://google.github.io/building-secure-and-reliable-systems/raw/toc.html
4. C. Majors, L. Fong-Jones, and G. Miranda, *Observability Engineering: Achieving Production Excellence*. Sebastopol, CA: O'Reilly Media, 2022. [Online]. Available: https://learning.oreilly.com/library/view/observability-engineering/9781492076438/
5. M. Kleppmann and C. Riccomini, *Designing Data-Intensive Applications*, 2nd ed. Sebastopol, CA: O'Reilly Media, 2026. [Online]. Available: https://learning.oreilly.com/library/view/designing-data-intensive-applications/9781098119058/
6. L. A. Barroso, U. Hölzle, and P. Ranganathan, *The Datacenter as a Computer: Designing Warehouse-Scale Machines*, 3rd ed. San Rafael, CA: Morgan & Claypool, 2018.

## Articles

7. A. Verma, L. Pedrosa, M. R. Korupolu, D. Oppenheimer, E. Tune, and J. Wilkes, "Large-scale cluster management at Google with Borg," in *Proc. European Conf. Computer Systems (EuroSys)*, 2015. [Online]. Available: https://research.google/pubs/pub43438/
8. D. K. Rensin, "Kubernetes - Scheduling the Future at Cloud Scale," O'Reilly Media, 2015. [Online]. Available: https://research.google/pubs/pub43826/
9. R. Ananthanarayanan et al., "Photon: Fault-tolerant and Scalable Joining of Continuous Data Streams," in *Proc. ACM SIGMOD Int. Conf. Management of Data*, 2013. [Online]. Available: https://research.google.com/pubs/pub41318.html
10. M. Pandey, "Building Netflix's Distributed Tracing Infrastructure," *Netflix Technology Blog*, Oct. 2020. [Online]. Available: https://netflixtechblog.com/building-netflixs-distributed-tracing-infrastructure-bb856c319304
11. Twitter Engineering, "Deterministic Aperture: A distributed, load balancing algorithm," *Twitter Engineering Blog*, 2019. [Online]. Available: https://blog.twitter.com/engineering/en_us/topics/infrastructure/2019/daperture-load-balancer.html
12. D. McNutt, "Distributing Software in a Massively Parallel Environment," presented at *USENIX LISA '14*, Nov. 2014. [Online]. Available: https://www.usenix.org/sites/default/files/conference/protected-files/lisa_2014_talk.pdf

## Other technology requirements / equipment / material

Programming assignments will be a significant part of this course, so access to a computer is required. Students will become familiar with the Go programming language, which we will use for the code and development in this course.

# course requirements and assignments

## Unauthorized help and AI Assistants

Individual programming assignments are not group projects. If students get help on assignments, even to resolve a stupid problem, it must be documented in the code with the name of the person rendering the help and a brief description of the help provided. Extensive help on a project will result in a reduced grade. Failure to document help, or any other forms of cheating will result in a failing grade on the assignment at a minimum and may result in failure of the course. All incidents will be reported to the Office of Student Conduct & Ethical Development. Even in open source, you cannot copy code from one open source project to another without attribution. Sharing solutions with other students, even if it is indirectly through public source repositories, falls under "aiding and abetting".

You represent the assignments you submit as your own work, so using code from other people or AI generated code constitutes fraud and will be treated as an academic integrity violation.

To be extremely clear: **AI assistants such as ChatGPT, Claude, CoPilot, or any other assistant are not allowed in this class.** We are learning simple, conceptual skills that you need to develop on your own so that when you do use AI, you will have a foundation to productively use AI assistants. The solutions you will come up with are simple enough that if you need to use AI, there is something you need to learn. "Forgetting to turn off" an assistant, or "just checking to see if I am correct" are not valid excuses to have used an AI assistant. Violations of this policy will result in a zero on the assignment and an academic integrity report.

**During quizzes and exams no electronics are allowed on or near your person. If you violate this policy (examples include wearing a smart watch, having earbuds, a phone in your pocket or on your desk, wearing smart glasses) you will automatically receive a 0 for the quiz or exam and have an academic integrity report filed.**

## Programming Assignments

Students will begin with the source code to microblogging software, and will expand and extend this over the course of the semester.

- Course meets twice each week for 75 minutes, of which 45-50 minutes direct instruction plus engagement through iClicker.
- Exercises represent hands-on, take-home / lab assignments.
- There will be a quiz related to each assignment. Some quizzes will be for more than one assignment. The quiz will be simple coding questions related to the assignment. If your assignment score is more than 20% of the related quiz score, the assignment score will be adjusted so that it is not.

## Class Preparation

To encourage preparation for class, an online chapter quiz will review the concepts for the upcoming class covered in the reading material. Students can use the reading material as references and can take the quiz multiple times, but the quiz must be done individually and using only the reading material.

iClicker is also used to stimulate discussions in class. It cannot be done remotely. Since students may occasionally need to miss class due to unforeseen circumstances or other commitments, 70% participation score will be logged as 100% in the gradebook. In other words, you can miss 30% of iClicker and still get 100%. Scores below 70% are prorated and you cannot get more than 100% for the iClicker component of your grade.

# grading information

I do not grade on a curve. The exams and assignments measure what you are expected to have learned. We design exams so that everyone who masters the material in the study guides can get 100%.

There aren't many opportunities for extra credit. We have three exams (including the final); missing an exam will result in an assigned grade of 50% for the exam.

The grade for the class is based on:

| component | weight |
|-----------|--------|
| midterm 1 | 20% |
| midterm 2 | 20% |
| final | 20% |
| assignments | 15% |
| quiz | 15% |
| chapter quizzes | 4% |
| in-class iClicker | 3% |
| study discussion | 3% |

I do not curve grades. I do round the reported grade up. I don't feel that it is fair that only students who beg for their grade to be rounded up get it, so I automatically round-up for everyone. So if you get an 89.1 at the end of the semester, that will be rounded to an A-. However, do not expect a 68.9 to be rounded to a C-, even if you can retroactively find some points to get it to a 69.1. The whole point of rounding is to get people that got close enough the grade they deserve without having to beg for points. Getting a 68.9 is not close to a C-.

**This class uses minimum grading: you cannot get below a 50% on any submission or exam.** For example, if you do not submit a solution or your submission falls far short and only scores 35%, you will be assigned a 50% in the grade book. **The minimum grading does not apply to cases of academic integrity.**
