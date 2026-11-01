# description

in-class quizzes given for the assignments that have one.
CMPE 189 has a single section, so each quiz has one version and there are no per-section variants.

# naming

quizzes are named `quiz-N.md` where N is the quiz number. quiz numbers run in due date order over the assignments that have a quiz --- not every assignment does:

| quiz | assignment                                           |
|------|------------------------------------------------------|
| 1    | Modeling Workload Runtime Parameters and Cluster PUE |
| 2    | Terraforming my MoTD --- cancelled, folded into quiz 3 |
| 3    | My MoTD with gRPC and Terraforming my MoTD           |
| 4    | Simple Pub/Sub                                       |
| 5    | SLO Game                                             |

each quiz has a canvas gradebook column in the `Quiz` group named `Quiz for ASSIGNMENT (in-class)`: 100 points, submission type `none`, published, with due and until set to the end of the class period the quiz is given in (2:30 PM). `canvas-sak update-assignment --create --assignment-group Quiz` cannot make it --- `Quiz` is a substring of `Chapter Quizzes`, so the group filter is ambiguous --- create it through the canvas API instead.

# content

- the first question on the exam is worth 50 and is free --- students don't need to respond.
- the second question is a write a program style.
- the third question is a implement-this-function style question, where a function signature is given and the students need to implement the function, or a fix-the-bug question where non working code is presented and they have to fix it.
- the questions should be easy to answer if they implemented the code themselves and should require new concepts they used for the corresponding assigment.
- the solutions should not require more than 12 lines of code.
- the third question should require the student to write, fix, or add 3-7 lines of code.
- question 3 must not hand over question 2: a fix-the-bug listing or a class/struct shown in question 3 cannot contain the lines question 2 asks the student to write (e.g. no `argv[1]` and `length()` in question 3 when question 2 is "print the length of the name on the command line"). check every quiz for this before calling it done.
- write a reference solution for every question and run it against the example in the question before calling the quiz done.
- every quiz has an answer key in `keys/quiz-N.md` for the grading procedure in `../assignments-quizzes-grading`: for each question the reference solution, a "full credit needs" list of the essential elements, and a "deductions" list mapped to the rubric levels (-3 minor, -8 partial, -17 severe). fix-the-bug keys list every bug with its fix and the deduction for leaving it unfixed.
- questions are written so the rubric is easy to apply: one clear expected approach with a few essential elements, fix-the-bug listings have three or four distinct bugs of different severity.

# format

the quiz is one sheet: questions 1 and 2 on the front and 3 on the back.

the source is pandoc markdown and `make` renders every `quiz-*.md` to a PDF next to it (pandoc, `quiz.latex` template, `io.lua` filter, pdflatex). the PDF is checked in with the markdown.

- the file starts with a YAML block giving `quiz:`; the template prints it on both pages ("CMPE 189 Quiz 1 (100 points)" on the front, "CMPE 189 Quiz 1" on the back) so the grader can read the quiz number from a scan and find `keys/quiz-1.md`. an optional `section:` is appended as a variant ("CMPE 189 Quiz 1-03") if per-section variants are ever needed; the file is then `quiz-N-SECTION.md` with its key in `keys/quiz-N-SECTION.md`. the boxed instructions, header, and the points/ID/signature footer live in `quiz.latex`, not in the quiz.
- questions are an ordered list: `1. (50 points) ...`, `2. (25 points) ...`; a `\newpage` line between question 2 and 3 puts 3 on the back, and question 3 starts a new list with `3.`.
- fenced code blocks inside a question are indented 3 spaces (the width of `N. `) or pandoc drops them out of the list.
- example runs are ```` ```io ```` blocks: normal lines are what the user types, lines wrapped in `_..._` are program output and render in italics. introduce them with "Example: (The normal text is what the user types, the *italics* is what the program outputs.)".
- in a fix-the-bug question, leave two or three blank lines in the listing wherever the fix means adding lines, so students have room to write them in (edits to existing lines need no space).

# uploading grades

- the graded quizzes have the scores paper
- the pdf of the graded assignment is attached as a comment
- use `canvas-sak grade-submission COURSE ASSIGNMENT --sisid STUDENT_ID --grade SCORE --attachment PDF_GRADED_ASSIGNMENT` to upload the grades
