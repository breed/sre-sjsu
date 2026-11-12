#!/bin/sh
# Autograder helper for the SLO Game homework. CodEval unzips this script,
# slo_evaluator_test.go, and grader_main.go.txt in the submission's
# slo_evaluator/ directory (CD slo_evaluator) and runs it there.
#
#   sh slo_grader.sh build            find slo_evaluator.go and main.go, set up the two
#                                     grading modules under .slo_grade/, and compile both
#   sh slo_grader.sh TestName [flags] run one test function; prints PASS, or FAIL plus the expected
#                                     and actual values, and exits 1 on failure (for a codeval TCMD)
#
# Two copies of the student's package are graded:
#   .slo_grade/student/  the submission as written (slo_evaluator.go + main.go), used to
#                        check the report main() prints for the assignment's dataset
#   .slo_grade/graded/   slo_evaluator.go with the student's main.go replaced by the
#                        grader's main (different dataset and target SLO) plus the hidden test
#
# The assignment does not say which directory the files go in, so build looks
# in slo/ first, then the repo root, then anywhere in the repo. Only the
# standard library is needed, so there is no network access.
export GOTOOLCHAIN=local GOFLAGS=-mod=mod GOPROXY=off GOWORK=off
export GOCACHE="${TMPDIR:-/tmp}/slo-gocache" GOPATH="${TMPDIR:-/tmp}/slo-gopath"
export HOME="${HOME:-/tmp}"

GRADE_DIR=.slo_grade
TEST_FILE=slo_evaluator_test.go
GRADER_MAIN=grader_main.go.txt

locate() {
  if [ -f slo/slo_evaluator.go ]; then echo slo; return; fi
  if [ -f slo_evaluator.go ]; then echo .; return; fi
  f=$(find . -name slo_evaluator.go -not -path '*/.git/*' -not -path "./$GRADE_DIR/*" 2>/dev/null | sort | head -1)
  [ -n "$f" ] && dirname "$f"
}

# copy the student's non-test .go files from $1 into $2, skipping main.go when $3 is "nomain"
copy_package() {
  for f in "$1"/*.go; do
    case "$f" in
      *_test.go) ;;
      */main.go) [ "$3" = nomain ] || cp "$f" "$2"/ ;;
      *) cp "$f" "$2"/ ;;
    esac
  done
}

compile() {
  ( cd "$1" && go mod init slo >/dev/null 2>&1 && go build . 2>&1 && go test -count=1 -vet=off -run '^$' . 2>&1 )
}

case "$1" in
  build)
    dir=$(locate)
    if [ -z "$dir" ]; then
      echo "slo_evaluator.go was not found anywhere in the submission"
      exit 1
    fi
    if [ ! -f "$dir/main.go" ]; then
      echo "main.go was not found next to $dir/slo_evaluator.go; main() must live in its own main.go"
      exit 1
    fi
    echo "grading $dir/slo_evaluator.go and $dir/main.go"
    rm -rf "$GRADE_DIR"
    mkdir -p "$GRADE_DIR/student" "$GRADE_DIR/graded"
    copy_package "$dir" "$GRADE_DIR/student"
    copy_package "$dir" "$GRADE_DIR/graded" nomain
    cp "$GRADER_MAIN" "$GRADE_DIR/graded/main.go"
    cp "$TEST_FILE" "$GRADE_DIR/graded/"
    echo "compiling your program (slo_evaluator.go + your main.go)..."
    compile "$GRADE_DIR/student" || { echo "your program failed to compile"; exit 1; }
    echo "compiling slo_evaluator.go with the grader's main.go and the hidden test..."
    compile "$GRADE_DIR/graded" || { echo "slo_evaluator.go failed to compile with a different main.go: main.go must contain only main(), and every type and function must be in slo_evaluator.go"; exit 1; }
    echo "build ok"
    ;;
  *)
    name="$1"
    shift
    if [ ! -d "$GRADE_DIR/graded" ]; then
      echo FAIL
      echo "the build step did not run"
      exit 1
    fi
    # codeval TCMD shows this output as is and fails the test on a nonzero exit.
    # go test's own framing (--- FAIL, file:line prefixes, the 8-space
    # continuation indent, the trailing FAIL/ok lines) is stripped so the
    # student sees just the expected and actual values.
    if out=$(cd "$GRADE_DIR/graded" && go test -count=1 -vet=off -timeout 150s "$@" -run "^${name}\$" . 2>&1); then
      echo "$name: PASS"
    else
      echo "$name: FAIL"
      echo "$out" | sed -E \
        -e '/^--- FAIL: /d' -e '/^FAIL$/d' -e '/^FAIL[[:space:]]/d' -e '/^ok[[:space:]]/d' -e '/^exit status /d' \
        -e 's/^    [A-Za-z0-9_]+\.go:[0-9]+: //' -e 's/^        //'
      exit 1
    fi
    ;;
esac
