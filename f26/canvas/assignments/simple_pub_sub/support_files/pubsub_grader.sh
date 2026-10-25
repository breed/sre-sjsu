#!/bin/sh
# Autograder helper for the pub/sub lab. CodEval unzips this script, plus the
# hidden test fixtures, at the submission's repo root and runs it there.
#
#   sh pubsub_grader.sh build        drop in the hidden tests, compile both modules
#   sh pubsub_grader.sh TestName     run one test (looked up in whichever module it
#                                     belongs to) and print PASS, or FAIL plus output
#   sh pubsub_grader.sh teardown     nothing is deployed, so this is a no-op
#
# Unlike the gRPC lab, nothing here is deployed: both packages are tested
# in-process (httptest for the server, an in-process fake broker for the
# subscriber), so there is no docker/tofu dependency and no network needed
# to run the tests themselves.
set -e

SERVER_DIR=pubsub-server
CLIENT_DIR=pubsub

# Never try to download a newer Go toolchain: there is no network for the
# client build, and a go.mod asking for one should be fixed up, not fetched.
export GOTOOLCHAIN=local

# Maps a hidden test's name to the module directory it lives in, the same
# way motdrpc_grader.sh's static_test() keyed off known names.
test_dir() {
  case "$1" in
    TestHandlePublish*|TestHandleFetch*) echo "$SERVER_DIR" ;;
    TestPublish*|TestPoll*|TestLag*|TestCatchUp*|TestReport*|TestRun*) echo "$CLIENT_DIR" ;;
    *) echo "" ;;
  esac
}

require() {
  command -v "$1" >/dev/null 2>&1 || { echo "MISSING TOOL: $1 is not installed in the evaluation image"; exit 1; }
}

drop_in_hidden_tests() {
  # The Z directive already placed server_test.go/go.mod/go.sum into
  # pubsub-server/ and subscriber_test.go into pubsub/, each "replacing yours"
  # by simple overwrite. What's left is moving any *other* *_test.go a student
  # wrote out of the way (renamed to *_test.go.disabled, which Go ignores), so
  # only the official tests run and nothing a student wrote is deleted.
  if [ -d "$SERVER_DIR" ]; then
    find "$SERVER_DIR" -maxdepth 1 -name '*_test.go' ! -name 'server_test.go' -exec sh -c 'mv "$1" "$1.disabled"' _ {} \;
  fi
  if [ -d "$CLIENT_DIR" ]; then
    find "$CLIENT_DIR" -maxdepth 1 -name '*_test.go' ! -name 'subscriber_test.go' -exec sh -c 'mv "$1" "$1.disabled"' _ {} \;
  fi
}

pin_client_go_version() {
  # pubsub-server/go.mod comes from the hidden tests, but pubsub/go.mod is the
  # student's own `go mod init`, which writes the version of whatever Go they
  # have installed (e.g. go 1.27.1). The evaluation image runs Go 1.22, which
  # refuses a newer go line, so pin it (and drop any toolchain line) to match
  # the server module.
  if [ -f "$CLIENT_DIR/go.mod" ]; then
    ( cd "$CLIENT_DIR" && go mod edit -go=1.22 -toolchain=none )
  fi
}

case "$1" in
  build)
    require go
    [ -d "$SERVER_DIR" ] || { echo "missing $SERVER_DIR/ directory"; exit 1; }
    [ -d "$CLIENT_DIR" ] || { echo "missing $CLIENT_DIR/ directory"; exit 1; }
    drop_in_hidden_tests
    pin_client_go_version

    # No separate go vet: the skeletons' planted bugs (e.g. a malformed struct
    # tag) are for the hidden tests to catch, and a lint warning shouldn't
    # leave a student with no test results. go test still runs vet's small
    # high-confidence default set.
    echo "compiling $SERVER_DIR (Go 1.22, modernc.org/sqlite v1.35.0)..."
    ( cd "$SERVER_DIR" && go build ./... && go test -count=1 -run '^$' ./... ) \
      || { echo "$SERVER_DIR failed to compile"; exit 1; }

    echo "compiling $CLIENT_DIR (Go 1.22, standard library only, no network)..."
    ( cd "$CLIENT_DIR" && GOFLAGS=-mod=mod GOPROXY=off go build ./... \
        && GOFLAGS=-mod=mod GOPROXY=off go test -count=1 -run '^$' ./... ) \
      || { echo "$CLIENT_DIR failed to compile with Go 1.22 and only the standard library; see the errors above"; exit 1; }

    echo "build ok"
    ;;

  teardown)
    # Nothing is deployed by this lab's tests; nothing to tear down.
    echo "teardown ok"
    ;;

  *)
    name="$1"
    [ -n "$name" ] || { echo "usage: sh pubsub_grader.sh build|TestName|teardown"; exit 2; }
    dir=$(test_dir "$name")
    if [ -z "$dir" ]; then
      echo "FAIL"
      echo "unknown test name: $name"
      exit 1
    fi
    if out=$(cd "$dir" && go test -count=1 -timeout 60s -v -run "^${name}\$" ./... 2>&1); then
      echo PASS
    else
      echo FAIL
      echo "$out"
      exit 1
    fi
    ;;
esac
