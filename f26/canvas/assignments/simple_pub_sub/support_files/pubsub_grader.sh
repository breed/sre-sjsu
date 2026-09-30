#!/bin/sh
# Autograder helper for the Simple Pub/Sub lab. CodEval unzips this script,
# subscriber_test.go, server_test.go.txt, server.go.mod, and server.go.sum into
# the submission's pubsub/ directory and runs it there. The server lives in
# the sibling pubsub-server/ directory.
#
#   sh pubsub_grader.sh build                   set up both modules and compile both packages
#   sh pubsub_grader.sh TestName [flags]        run one subscriber test in pubsub/
#   sh pubsub_grader.sh server TestName [flags] run one server test in ../pubsub-server/
#
# Each prints PASS, or FAIL plus the go test output. The subscriber package
# only imports the standard library and is built without the network. The
# server needs modernc.org/sqlite, pinned by server.go.mod, which the
# container downloads.
export GOTOOLCHAIN=local GOFLAGS=-mod=mod GOWORK=off
export GOCACHE="${TMPDIR:-/tmp}/pubsub-gocache" GOPATH="${TMPDIR:-/tmp}/pubsub-gopath"
export HOME="${HOME:-/tmp}"
SERVER=../pubsub-server

run_test() {
  name="$1"
  shift
  if out=$(go test -count=1 -timeout 120s "$@" -run "^${name}\$" . 2>&1); then
    echo PASS
  else
    echo FAIL
    echo "$out"
    exit 1
  fi
}

case "$1" in
  build)
    # only the official tests are graded; a student's own test files are not compiled
    find . -maxdepth 1 -name '*_test.go' ! -name subscriber_test.go -exec rm -f {} +
    # pubsub/ is graded as its own module so the submission's go.mod (or lack of one) cannot interfere
    rm -f go.mod go.sum
    go mod init pubsub >/dev/null 2>&1 || { echo "go mod init failed"; exit 1; }
    echo "== pubsub (the subscriber package)"
    GOPROXY=off go build . 2>&1 && GOPROXY=off go test -count=1 -run '^$' . 2>&1 || exit 1
    echo "== pubsub-server"
    if [ ! -f "$SERVER/main.go" ]; then
      echo "pubsub-server/main.go not found next to pubsub/"
      exit 1
    fi
    # the server is graded with the grader's go.mod, pinned to modernc.org/sqlite v1.35.0
    cp server.go.mod "$SERVER/go.mod" && cp server.go.sum "$SERVER/go.sum" && cp server_test.go.txt "$SERVER/server_test.go"
    cd "$SERVER" || exit 1
    find . -maxdepth 1 -name '*_test.go' ! -name server_test.go -exec rm -f {} +
    go build . 2>&1 && go test -count=1 -run '^$' . 2>&1
    ;;
  server)
    shift
    cd "$SERVER" || { echo "pubsub-server not found"; exit 1; }
    run_test "$@"
    ;;
  *)
    export GOPROXY=off
    run_test "$@"
    ;;
esac
