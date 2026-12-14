# description

in-class midterm exams. CMPE 189 has a single section, so each exam has one version and there are
no per-section variants.

# naming

exams are named `exam-N.md` where N is the midterm number, with its key in `keys/exam-N.md`. a
second version of the same midterm --- different questions from the same study guides, no
overlap with the first version or its spares --- is `exam-Nb.md` with `exam: Nb` in its YAML
block and its key in `keys/exam-Nb.md`. the final is `exam-final.md` with `exam: final` and
`name: Final` in its YAML block and its key in `keys/exam-final.md`.

| exam | date          | covers  |
|------|---------------|---------|
| 1    | Mon, Sep 28   | weeks 1--6 |
| 2    | Wed, Oct 28   | weeks 7--10 |
| final| Mon, Dec 14   | weeks 11-15 |

# content

- every question is short answer, a calculation, or a one-sentence answer. nothing multiple choice
  and nothing that takes a paragraph.
- the first question is worth 50 points and is free --- students don't need to respond.
- the remaining 25 questions are worth 2 points each, for 100 points total.
- every question is covered by a question in one of the week's study guides, but is never the
  study guide question verbatim: reword it, or ask for the other half of what the study guide
  asked for. a student who worked the study guides should be able to answer all of them.
- calculation questions use numbers that work out by hand --- no calculators are allowed --- and
  do not reuse the exact numbers from the study guide or the reading.
- the questions run in course order, roughly five per week covered.
- five spare questions follow the exam under a `# Spare questions` heading, one per week covered.
  they are there so a question can be thrown out and replaced before printing; delete the section
  from the copy that goes to the students.
- every question has an answer in `keys/exam-N.md`: a reference answer, a "needs" line listing what
  the two points require, and what earns 1 or 0. group the key by week so it matches the exam order.
- the final has two questions derived from the first midterm and two questions derived from the send midterm.
  the questions should not be exactly the same, but if the student knows how to answer the midterm question they should be able to answer the final question

# format

the source is pandoc markdown and `make` renders every `exam-*.md` to a PDF next to it (pandoc,
`exam.latex` template, `io.lua` filter, pdflatex). the PDF is checked in with the markdown.

- the file starts with a YAML block giving `exam:`; the template prints it in the header on every
  page ("CMPE 189 Midterm 1 (100 points)" on the front, "CMPE 189 Midterm 1" after that). an
  optional `section:` is appended as a variant ("CMPE 189 Midterm 1-03") if per-section variants
  are ever needed. an optional `name:` replaces "Midterm N" in the header (the final sets
  `name: Final` and prints "CMPE 189 Final"). the boxed instructions, header, and the ID/signature footer live in
  `exam.latex`, not in the exam.
- questions are one ordered list: `1. (50 points) ...`, `2. (2 points) ...`. the spares continue
  the numbering after the heading.
- answer space is the `itemsep` set in `exam.latex` (0.8in, overridable with an `answerspace`
  variable). a question that needs room to show work adds its own `\vspace{...}` as a block inside
  the list item, indented to the width of the list marker (3 spaces under single-digit questions,
  4 under double-digit).
- fenced code blocks inside a question are indented the same way or pandoc drops them out of
  the list. `io` blocks work the same as in `../assignment-quizzes`.
