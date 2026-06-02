# Copyright 2026 Trustap. All rights reserved.
# Use of this source code is governed by an MIT
# licence that can be found in the LICENCE file.

FROM golang:1.26.3-bookworm

SHELL ["/bin/bash", "-o", "errexit", "-o", "pipefail", "-c"]

RUN \
    echo 'exec curl --fail --silent --show-error --location "$@"' \
        > /tmp/curl.sh

ENV GOCACHE=/.cache/go-build

WORKDIR /go/src/test

COPY \
    . \
    /go/src/test

# We run `go build` to "pre-warm" the test environment otherwise the first run
# of `journey_tester` in each container created from this image will start off
# with Go pulling and compiling dependencies.
#
# We remove the local `test` directory from the current project so that the end
# user can mound their own directory here instead.
#
# Finally, we make sure that cache directories that got created above when run
# as root, will be readable and writable by local users when they're run using
# this image.
RUN \
    mv \
        journey_tester \
        /usr/local/bin \
    && find \
        . \
        -iname '*.go' \
        -exec chmod \
            --recursive \
            0644 \
            {} \
            + \
    && go build \
        -v \
        ./... \
    && rm -rf test \
    && chmod \
        --recursive \
        0777 \
        /.cache

ENTRYPOINT ["journey_tester"]
