# project description

canvas course content for SRE

# tools

- `canvas-sak` from pypi. commands default to dryrun; add --no-dryrun to apply. use --inactive where supported because the FA26 term has not started
    - upload study guides: `canvas-sak upload-course-content --pages --no-dryrun COURSE_NAME` (run from the `canvas` directory; it reads `./pages`)
    - upload modules: `canvas-sak upload-course-content --modules --no-dryrun COURSE_NAME` (run from the `canvas` directory; it reads `./modules`)
    - upload a quiz: `canvas-sak upload-qti-quiz COURSE_NAME quizzes/NAME.zip` (needs the fix from canvas_sak PR #7 to find future-term courses)
        - the uploaded quiz lands in the `Imported Assignments` group; move it to `Chapter Quizzes` with the canvas API recipe in `derived-grades/AGENTS.md`
    - set due dates: `canvas-sak set-due-dates --inactive --no-dryrun COURSE_NAME dates.txt`
    - set visible navigation items: `canvas-sak settings-navigation update COURSE_NAME --inactive --no-dryrun < NAVIGATION_ITEMS.lst`
- use `text2qti` from pypi to generate canvas QTI quizzes to upload: `text2qti quizzes/NAME.md` produces the .zip
- `assignment-codeval` from pypi grades programming assignments; see the codeval autograding section

# directories

* `SJSU_2026` has the source files with content for the course which is cloned from google drive https://drive.google.com/drive/u/0/folders/1ZaDQUOTRpDz1RGSWi_pS3jXYoFKmhrEw?resourcekey=0-slf_QjAGBDsk_a4miHP9CQ - this directory is not checked into git
* `canvas` the directory with the generated markdown files for canvas
* `canvas/assignments` has each programming assignment's canvas description, rubric, codeval file, hidden tests, and reference solution
- `COURSE_INFO.md` : course info for concourse syllabus.
* `derived-grades` has the policies and commands for canvas grades computed from other grades (iClicker and the quiz cap on assignments); see its AGENTS.md before touching those columns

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
- chapter quizzes allow 3 attempts (`canvas-sak update-quiz COURSE_NAME "Quiz" --all --attempts 3` (no dryrun flag; it applies immediately)) keeping the highest score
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
- don't change existing study guides, but new study guides should average about 15 questions and never exceed 20; scale the count to the density of the reading and merge related questions so every key concept is still covered

# assignment discussions

every assignment has a link to a corresponding ungraded discussion titled "Discussion: ASSIGNMENT_TITLE".

- in the discussion description say that the discussion is used for questions and issues related to ASSIGNMENT_TITLE and include a link back to the assignment

# interesting concept discussion (discontinued 2026-10-14)

the weekly graded "Discussion: MODULE_TITLE" study discussions are no longer part of the course. do not create new ones. the existing ones (weeks 3, 4, 9-14) were moved to the `Imported Assignments` group (0%) with omit-from-final-grade set; the `Study Discussion` group (3%) is now empty. the old files remain in `canvas/discussions` for reference only.

# derived grades

the iClicker grade and the quiz-capped `Combined NAME` assignment grades are derived from other
canvas columns with `canvas-sak derive-assignment-score`. the same policies as CMPE 30 apply;
`derived-grades/AGENTS.md` has the formulas, the variable names for this course's assignments,
and the canvas API recipe for the structure changes canvas-sak cannot make.

# codeval autograding

programming assignments are graded with `assignment-codeval` (source at https://github.com/SJSU-CS-systems-group/CodEval, checkout in `~/git/CodEval`). the reference for the file format is the C++ course in `~/git/courses/cmpe30/f26/assignments`.

## files

for an assignment NAME in `canvas/assignments`:

- `NAME.md` : the canvas assignment description. canvas-sak's assignment upload is a stub, so push description changes through the canvas API (render the body with canvas-sak's `md2htmlstr` and set the assignment description)
- `NAME-rubric.txt` : the rubric in canvas-sak format. apply with `canvas-sak rubrics "CMPE-189 Sec 03" "RUBRIC TITLE" --update-with canvas/assignments/NAME-rubric.txt --no-dryrun`
- `NAME.codeval` : the description verbatim from `NAME.md` (body after the front matter) between `ASSIGNMENT START TITLE` and `ASSIGNMENT END`, then the grading tags. keep it regenerated from the md so the two never diverge
- `NAME-tests.zip` : the `Z` payload, built from the support files: `cd canvas/assignments/NAME/support_files && zip -r ../../NAME-tests.zip *` (-r because some, like simple_pub_sub, have subdirectories)
- `NAME/support_files/` : the hidden test file and the grader helper script
- `NAME/solution/` : a reference solution

## conventions

- the go test suite comes from the "proposed solution / test suite" tab of the week's homework docx in `SJSU_2026`. run the reference solution against it first; the week 2 suite had two expected cooling values rounded past their tolerance
- the test file is not published, but results are visible. older assignments use `T` with a `HINT`, so a failure shows the go test output as a diff against `O PASS` plus the hint. newer ones (slo-game) use `TCMD sh ./GRADER.sh TestName || { echo; echo "HINT: ..."; exit 1; }`: TCMD prints the command's output as is, so the grader script strips go test's framing and the test prints each expected value next to the line the program actually produced. TCMD never prints a `HINT` tag (hence the echo) and has no timeout, so rely on `go test -timeout`. put the constants and checkpoint values students need into the description instead of publishing the test file
- codeval stops at the first failing test, so order tests from basic to advanced
- for `T` tests stderr must be empty to pass, so grader commands fold stderr into stdout and print PASS or FAIL plus the go test output; for `TCMD` tests the exit status decides, so the grader exits 1 on failure
- the `C` tag runs the grader script's build step: it removes student `*_test.go` files, creates a standalone go module in the assignment directory (`go mod init`), and compiles both the package and the test binary so signature mismatches show up in the visible compile log
- validate before deploying: unzip `NAME-tests.zip` into an empty directory, copy the solution in, and run `assignment-codeval run-evaluation canvas/assignments/NAME.codeval` there under `ulimit -f 1000000`. run the unimplemented skeleton the same way to check it fails with the hints

## office deployment

grading runs on the `office` host (ssh alias) every 5 minutes from cron. the `autograder-java` docker image there includes go (`golang-go`, go 1.22) and the Dockerfile in `~/git/CodEval` has the install line.

- copy `NAME.codeval` and `NAME-tests.zip` to `office:~/codeval`. codeval finds the file by the `ASSIGNMENT START` title, which must match the canvas assignment title
- `~/.config/codeval.ini` on office maps the canvas course name with the colon removed to the github repo prefix: `FA26 CMPE-189 Sec 03 - Spcl Topics in CmpE=git@github.com:SJSU-Reed/fa26-cmpe-189-assignments`. student repos are `PREFIX-First-Last.git`; check the names with `gh repo list SJSU-Reed` before trusting a prefix
- cron line: `*/5 * * * * cd /home/bcr33d/autograder/189 && /home/bcr33d/git/CodEval/test_submissions.sh "CMPE-189 Sec 03" >> /var/tmp/189.log 2>&1`
- the cron cycle skips submissions that already have a codeval comment. to regrade one, run in a scratch directory on office: `assignment-codeval download-submissions "CMPE-189 Sec 03" "ASSIGNMENT" --repo-from-name --include-commented --for-name "Student Name"`, then `assignment-codeval github-setup-repo submissions`, `assignment-codeval evaluate-submissions`, and `assignment-codeval upload-submission-comments submissions`. the container writes as root, so remove leftovers with `docker run --rm -v DIR:/x autograder-java rm -rf /x/submissions`

## postmortem

at the end of the course create a postmortem --- POSTMORTEM.md --- using the SRE postmortem template.
initialize with all the information available and any trends or problems noticed.
