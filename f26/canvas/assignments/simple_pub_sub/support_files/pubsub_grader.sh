#!/bin/sh
# Autograder helper for the Simple Pub/Sub lab. CodEval unzips this script and
# subscriber_test.go into the submission's pubsub/ directory and runs it there.
#
#   sh pubsub_grader.sh build            set up a standalone Go module and compile the package
#   sh pubsub_grader.sh TestName [flags] run one test function; prints PASS, or FAIL plus go test output
#
# The grader never needs the network: the package only imports the standard
# library and the tests talk to an in-process httptest server.
export GOTOOLCHAIN=local GOFLAGS=-mod=mod GOPROXY=off GOWORK=off
export GOCACHE="${TMPDIR:-/tmp}/pubsub-gocache" GOPATH="${TMPDIR:-/tmp}/pubsub-gopath"
export HOME="${HOME:-/tmp}"

case "$1" in
  build)
    # only the official tests are graded; a student's own test files are not compiled
    find . -maxdepth 1 -name '*_test.go' ! -name subscriber_test.go -exec rm -f {} +
    # pubsub/ is graded as its own module so the submission's go.mod (or lack of one) cannot interfere
    rm -f go.mod go.sum
    go mod init pubsub >/dev/null 2>&1 || { echo "go mod init failed"; exit 1; }
    go build . 2>&1 && go test -count=1 -run '^$' . 2>&1
    ;;
  *)
    name="$1"
    shift
    if out=$(go test -count=1 -timeout 60s "$@" -run "^${name}\$" . 2>&1); then
      echo PASS
    else
      echo FAIL
      echo "$out"
      exit 1
    fi
    ;;
esac
