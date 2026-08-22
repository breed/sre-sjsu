# project description

canvas course content for SRE

# tools

* `canvas-sak upload-course-content --all` to upload the content to canvas --- need to prompt for the title of the canvas course

# directories

* `SJSU 2026` has the source files with content for the course which is cloned from google drive https://drive.google.com/drive/u/0/folders/1ZaDQUOTRpDz1RGSWi_pS3jXYoFKmhrEw?resourcekey=0-slf_QjAGBDsk_a4miHP9CQ
* `canvas` the directory with the generated markdown files for canvas
- `COURSE_INFO.md` : course info for concourse syllabus.

# concourse

build @concourse-syllabus-template.md that can be used with a webpage with AI integration to setup concourse using information from:

- text for the course info from @COURSE_INFO.md --- use text verbatim. do not change or add to text except to append the schedule and grade mapping 
- schedule from @SCHEDULE.md
- generate a grade mapping by assigning A+ >= 96, A >=93, A- >= 90. Use the scores descending for B, C, and D. F is anything below 60

update the concourse syllabus at https://sjsu.campusconcourse.com/ using playwright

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

