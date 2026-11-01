# project description

some of the grades in canvas are derived from others. the policies are the same as CMPE 30's
(`~/git/courses/cmpe30/f26/derived-grades/CLAUDE.md`), adapted to this course's assignment names.

## course identifier

use `CMPE-189 Sec 03` (the full canvas name is `FA26 CMPE-189 Sec 03 - Spcl Topics in CmpE`).
the term has started, so no `--inactive` is needed; `derive-assignment-score` has no such flag anyway.

## command to derive the grades

`canvas-sak derive-assignment-score "CMPE-189 Sec 03" ASSIGNMENT --formula FORMULA --no-dryrun`

note: `--dryrun` is the default; pass `--no-dryrun` to actually update grades. a dryrun prints the
variable resolution and every student's new score next to the previous one, so run it first.

## formula variable names

- scores are converted to percentages (0-100) before the formula is applied, so a formula never
  has to know an assignment's points possible (the raw assignments here are 10 or 20 points, the
  in-class quizzes 100)
- spaces and math operators (`+ - * /`) in an assignment name become `_`; consecutive ones collapse
  into one `_`. so `Simple Pub/Sub` is `Simple_Pub_Sub` and `My MoTD with gRPC` is
  `My_MoTD_with_gRPC`. colons are kept (`Midterm_1`, but `Compute:_From_..._Quiz`)
- matching is substring first: every assignment whose normalized title contains the normalized
  variable is a candidate. if more than one matches, a candidate whose normalized title is
  *exactly* the variable wins the tiebreak; otherwise canvas-sak errors out and lists the ties.
  this is why `Simple_Pub_Sub` resolves to `Simple Pub/Sub` even though
  `Quiz for Simple Pub/Sub (in-class)` and `Combined Simple Pub/Sub` also contain it
- the installed canvas-sak (1.8.0) keeps parentheses when it normalizes a title, so the in-class
  quizzes show up as `Quiz_for_NAME_(in_class)`, which cannot be used in a formula (the variable
  extractor splits it at the paren and eval reads it as a function call). address them with the
  short `Quiz_for_NAME` form instead: it is a unique substring for every quiz in this course, so
  the tiebreak is never needed. verified against the live course 2026-10-03
- `canvas-sak derive-assignment-score "CMPE-189 Sec 03" "In-class iClicker" --formula bogus`
  prints every assignment with its formula name --- the quickest way to look one up
- the target assignment is matched the same way, so `"In-class iClicker"` (exact) is safe but a
  prefix like `"Combined"` would be ambiguous once there is more than one combined grade

## iclicker grades

structure:

- `Raw iClicker Grade` --- what the iClicker canvas sync writes, points (40 so far; it grows as
  sessions are added), in the `Imported Assignments` group (0%) with omit-from-final-grade set
  (moved there 2026-10-03). iClicker syncs by assignment id, not by name, so renaming and moving
  it does not break the sync
- `In-class iClicker` --- derived, percent out of 100, in the `In-class iClicker` group (3%)

derive with:

    canvas-sak derive-assignment-score "CMPE-189 Sec 03" "In-class iClicker" \
        --formula "max(50, min(100, (Raw_iClicker_Grade/70)*100))" --no-dryrun

full credit at 70% participation, prorated below that, 50% minimum-grading floor. rerun it after
each iClicker sync.

the Student View test student has no raw score and shows up as skipped; that is expected.

`Imported Assignments` is also where `upload-qti-quiz` puts new chapter quizzes; those belong in
`Chapter Quizzes` (4%), so check the group after uploading a quiz and move it with the canvas
API recipe below. `update-assignment` cannot move an assignment between groups
(`--assignment-group` only filters on an existing assignment).

## assignment grades

not yet set up --- the assignments in the `Assignments` group are still the raw codeval scores.
the quiz cap is applied the same way as CMPE 30:

- each `Combined NAME` grade is derived by `max(50, min(RAW_ASSIGNMENT, ASSIGNMENT_QUIZ+10))`
- only assignments that have an in-class quiz (see `../assignment-quizzes/CLAUDE.md`) get a
  combined grade. `Deploy Apps to Google Cloud`, `Network Topology Back-of-the-Envelope
  Calculations`, and the incident postmortem stay as they are
- some quizzes cover more than one assignment: quiz 2 (Terraforming my MoTD) was folded into
  quiz 3, so both MoTD assignments are capped by the gRPC quiz
- `SLO Game` (week 11, due 2026-11-16) is half written SLO math and half a Go program; its raw
  grade is the 20-point canvas rubric (8 written, 12 code, with the codeval results as the
  evidence for the code criteria), not a bare codeval score. its in-class quiz is quiz 5 and the
  `Quiz for SLO Game (in-class)` column does not exist yet (as of 2026-10-31); create it with the
  recipe in `../assignment-quizzes/CLAUDE.md` before deriving. `SLO_Game` is also a substring
  of the quiz and combined names, so the exact-title tiebreak resolves it like `Simple_Pub_Sub`
- assignment and quiz variable names:

|Combined target                                               |RAW_ASSIGNMENT                                      |ASSIGNMENT_QUIZ (canvas title)                                           |formula name for the quiz                                      |
|--------------------------------------------------------------|----------------------------------------------------|-------------------------------------------------------------------------|---------------------------------------------------------------|
|Combined Modeling Workload Runtime Parameters and Cluster PUE |Modeling_Workload_Runtime_Parameters_and_Cluster_PUE|Quiz for Modeling Workload Runtime Parameters and Cluster PUE (in-class) |Quiz_for_Modeling_Workload_Runtime_Parameters_and_Cluster_PUE  |
|Combined Terraforming my MoTD                                 |Terraforming_my_MoTD                                |Quiz for My MoTD with gRPC (in-class)                                    |Quiz_for_My_MoTD_with_gRPC                                     |
|Combined My MoTD with gRPC                                    |My_MoTD_with_gRPC                                   |Quiz for My MoTD with gRPC (in-class)                                    |Quiz_for_My_MoTD_with_gRPC                                     |
|Combined Simple Pub/Sub                                       |Simple_Pub_Sub                                      |Quiz for Simple Pub/Sub (in-class)                                       |Quiz_for_Simple_Pub_Sub                                        |
|Combined SLO Game                                             |SLO_Game                                            |Quiz for SLO Game (in-class)                                             |Quiz_for_SLO_Game                                              |

- create the target first. `canvas-sak update-assignment --create --assignment-group Assignments`
  does not work here: `Assignments` is a substring of `Imported Assignments`, so the group filter
  is ambiguous and `--create` refuses. create it through the canvas API in the `Assignments`
  group (id 2294621) with: grading type percent, submission type none, published, 100 points, and
  the description `Derived from <b>RAW</b> and <b>QUIZ</b> using formula: <code>max(50, min(RAW, QUIZ + 10))</code>`
- then derive it:

        canvas-sak derive-assignment-score "CMPE-189 Sec 03" "Combined Simple Pub/Sub" \
            --formula "max(50, min(Simple_Pub_Sub, Quiz_for_Simple_Pub_Sub+10))" --no-dryrun

- the raw assignment should then be moved to `Imported Assignments` (or omitted from the final
  grade) so it does not count twice. `update-assignment "CMPE-189 Sec 03" "Simple Pub/Sub"`
  matches three assignments by substring (raw, quiz, combined) and errors out, so do this through
  the canvas API too
- rerun the derivation whenever the raw assignment or the quiz is regraded (codeval regrades, late
  submissions, quiz grade changes)

## canvas API

for what canvas-sak cannot do (move an assignment between groups, set omit-from-final-grade on an
ambiguous name, create in an ambiguous group), use the REST API with the token from
`~/.config/canvas_sak.ini`. course id is 1632479; `requests` is in canvas-sak's pipx venv.

    python3 - <<'PY'
    import configparser, os, requests
    c = configparser.ConfigParser(); c.read(os.path.expanduser('~/.config/canvas_sak.ini'))
    url, tok = c['SERVER']['url'].rstrip('/'), c['SERVER']['token']
    h = {'Authorization': 'Bearer ' + tok}
    cid = 1632479
    # move an assignment to Imported Assignments (0%) and omit it from the final grade
    requests.put(f'{url}/api/v1/courses/{cid}/assignments/ASSIGNMENT_ID', headers=h,
                 json={'assignment': {'assignment_group_id': 2324141, 'omit_from_final_grade': True}}).raise_for_status()
    PY

assignment group ids: Assignments 2294621, Quiz 2322214, In-class iClicker 2322216,
Imported Assignments 2324141, Chapter Quizzes 2322215. look up assignment ids with
`GET /api/v1/courses/1632479/assignments?per_page=100`.
