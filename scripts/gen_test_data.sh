#!/usr/bin/env bash

REPOSITORY="https://github.com/go-git/go-git"
REFERENCE="8aed58b04473b771f474e0579d162d511cbba15e"

set -e

TMP_DIR=$(mktemp -d)
# trap "rm -rf $TMPDIR" EXIT

(
  cd $TMP_DIR
  git clone --revision=$REFERENCE --depth=1 $REPOSITORY .

  go test -coverprofile=coverage.out -coverpkg=./... -covermode=set ./...
)

cp $TMP_DIR/coverage.out test_data
