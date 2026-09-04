# project description

canvas course content for SRE

# tools

- `canvas-sak` from pypi. commands default to dryrun; add --no-dryrun to apply. use --inactive where supported because the FA26 term has not started
    - upload study guides: `canvas-sak upload-course-content --pages --no-dryrun COURSE_NAME
    - upload modules: `canvas-sak upload-course-content --modules --no-dryrun COURSE_NAME
    - upload a quiz: `canvas-sak upload-qti-quiz COURSE_NAME quizzes/NAME.zip` (needs the fix from canvas_sak PR #7 to find future-term courses)
    - set due dates: `canvas-sak set-due-dates --inactive --no-dryrun COURSE_NAME dates.txt`
    - set visible navigation items: `canvas-sak settings-navigation update COURSE_NAME --inactive --no-dryrun < NAVIGATION_ITEMS.lst`
- use `text2qti` from pypi to generate canvas QTI quizzes to upload: `text2qti quizzes/NAME.md` produces the .zip

# directories

* `SJSU_2026` has the source files with content for the course which is cloned from google drive https://drive.google.com/drive/u/0/folders/1ZaDQUOTRpDz1RGSWi_pS3jXYoFKmhrEw?resourcekey=0-slf_QjAGBDsk_a4miHP9CQ - this directory is not checked into git
* `canvas` the directory with the generated markdown files for canvas
- `COURSE_INFO.md` : course info for concourse syllabus.

# current week

- the material is still being worked on, so only use create canvas material up to week 4
- note that week 4 and 3 are switched in canvas from what is in the SJSU_2026 directory

# special overrides

- there is no quiz for the first week of class.
- the quiz for the second week is due before the second lecture of the subject rather than the first.

# concourse

build @concourse-syllabus-template.md that can be used with a webpage with AI integration to setup concourse using information from:

- text for the course info from @COURSE_INFO.md --- use text verbatim. do not change or add to text except to append the schedule and grade mapping 
- schedule from @SCHEDULE.md
- generate a grade mapping by assigning A+ >= 96, A >=93, A- >= 90. Use the scores descending for B, C, and D. F is anything below 60

update the concourse syllabus at https://sjsu.campusconcourse.com/ using playwright

to log into concourse: log into sjsu.instructure.com and open the concourse syllabus from a course --- direct login at sjsu.campusconcourse.com does not work

# f26 class schedules

- meets mondays and wednesdays
- first day of class 19 aug 2026
- last day of class 7 dec 2026
- holidays: 7 sep 2026, 11 nov 2026, 25 nov 2026
- full information about location and times can be found at https://www.sjsu.edu/classes/schedules/ --- you can parse the raw HTML from the page for the specific term to get information for all classes.
- schedule 2 midterms that will be taken during class time
- final exam schedule is at https://www.sjsu.edu/classes/final-exam-schedule/index.php

# canvas organization

* every week will be a module in canvas
* each module will have the following
    * links to the reading
    * a link to the study guide
    * a link to the chapter quiz
    * a link to the slides
    * a link to a discussion for interesting concepts for the week, the title will be "Discussion: MODULE_TITLE"

# quizzes

Each chapter has a quiz with 24 multiple choice questions. the questions should cover key concepts from the required reading but skip minutiae.

- files in this directory are written in markdown compatible with the text2qti command
- each question has 4 single-line choices a) through d) with exactly one correct answer marked with *
- the correct answer should be in a random position for each question
- write distractors with the same length and detail as the correct answer so answer length gives no signal; the correct answer should be the longest choice in no more than about a quarter of the questions (and the shortest in no more than about a quarter)
- indent fenced code blocks in questions to the width of the question text (3 spaces under single-digit questions, 4 under double-digit) or canvas rendering breaks; answer choices stay flush-left
- validate each quiz compiles with text2qti before asking for review
- the quiz is due at 1PM the day that the chapter is first covered in class, and the until date matches the due date
- the quiz becomes available (available date) 10 days before it is due
- chapter quizzes allow 3 attempts (`canvas-sak update-quiz COURSE_NAME "Quiz" --all --attempts 3`) keeping the highest score
- ask for the quizzes to be reviewed before uploading
- the files should start with the following header where TITLE is the title of the chapter:
        Quiz Title: TITLE Quiz
        Quiz description: This is a graded quiz that must be done on your own. You are allowed to use the book from class, but no online resources, no notes from others, and no answers from others.

        shuffle answers: true

        GROUP
        points per question: 10
        pick: 10

- the files should end with the line

        END_GROUP

# study guide

- study guides are .md files that use python markdown
- the first line has the title of the page with a title: prefix
- the next lines are template/kicker/heading/tagline headers that wrap the page in the styled banner from `templates/study-guide.html` (kicker is "Study Guide • Week N" following module order, heading is the chapter name, tagline is a one-line description of the chapter)
- study guide titles are "Week N Study Guide" (e.g., "Week 4 Study Guide") so they match the module links in `canvas/modules`
- there is a study guide for each required reading
- at the top of the page indicate the required reading that the study guide covers --- include page numbers if available
- it should ask open ended questions about concepts in the reading that help the reader ensure that they have thought about the key concepts of the reading
- the answer to the question should be covered in the reading
- when appropriate, suggest experiments to run or programs to write
- the questions should be ordered according to the order their answers appear in the text
- the study guide should only have questions to suggestions for experiments, it should not have notes or answers

# assignment discussions

every assignment has a link to a corresponding ungraded discussion titled "Discussion: ASSIGNMENT_TITLE".

- in the discussion description say that the discussion is used for questions and issues related to ASSIGNMENT_TITLE and include a link back to the assignment

# interesting conception discussion

there will be a canvas discussion for each of the weeks, except the first two, where students can reply with their own interesting study guide question.

- the discussion will be a graded discussion worth one point
- allow threaded replies but only graders can like
- in the description mention the topic of the discussion, the reply should be phrased as a study question, and the reply should be insightful and unique --- the concept is not covered in the study guide or a previous reply
- make the due date and util date be at 1:00 on the day that the topic is first covered. make the available date a week before
