# Copyright 2026 Trustap. All rights reserved.
# Use of this source code is governed by an MIT
# licence that can be found in the LICENCE file.

# `$0 <compose-proj-name> <tgt-dir> <env> [--dev] [--docker-flag <flag>*]
# [journey-tester-args...]` runs journey tests for this project in the `env`
# test environment, and uses `tgt-dir` as a scratch space for temporary files.
#
# The `--dev` argument runs an interactive shell in the build environment,
# connected to the test environment, instead of running the journey tests.

set -o errexit
set -o pipefail
set -o nounset

main() {
    if [ $# -lt 3 ] ; then
        echo "usage: $0 <compose-proj-name> <tgt-dir> <env>" >&2
        exit 1
    fi

    compose_proj_name="$1"
    tgt_dir="$2"
    env="$3"
    shift 3

    docker_flags=''
    dev=0
    while true ; do
        case "${1:-}" in
            --dev)
                dev=1
                shift 1
                ;;
            --docker-flag)
                docker_flags="
                    $docker_flags
                    $2
                "
                shift 2
                ;;
            *)
                break
                ;;
        esac
    done

    just build_run_img

    tgt_confs_dir="$tgt_dir/confs"
    mkdir --parents "$tgt_confs_dir"

    populate_conf_files \
        "$env" \
        "$tgt_confs_dir"

    tgt_compose_confs_dir="$tgt_dir/docker_compose"
    mkdir --parents "$tgt_compose_confs_dir"

    proj_dir="test/envs"
    gen_docker_compose_confs \
        "$proj_dir" \
        "$tgt_compose_confs_dir"

    docker_compose() {
        docker compose \
            --ansi=always \
            --project-name="$compose_proj_name" \
            --project-directory="$proj_dir" \
            --file="$tgt_compose_confs_dir/common.yaml" \
            --file="$tgt_compose_confs_dir/$env.yaml" \
            "$@"
    }

    echo 'Starting the test environment...'
    echo ''
    docker_compose up \
            --detach \
            --no-build \
            --force-recreate \
            --wait \
            --wait-timeout 180 \
            2>&1 \
        | sed 's/^/     [init] /g' \
        || {
            echo ''
            echo 'Starting the test environment failed:' >&2
            echo '' >&2
            docker_compose logs \
                    2>&1 \
                | sed 's/^/    [logs] /g'
            echo ''
            echo 'Stopping the test environment...' >&2
            echo '' >&2
            docker_compose down \
                    2>&1 \
                | sed 's/^/    [down] /g'
            exit 1
        }

    output=''
    exit_code=0

    teardown() {
        exit_code="$?"

        echo "$output"

        echo "Stopping the test environment..."
        docker_compose down \
                --remove-orphans \
                --volumes \
                2>&1 \
            | sed 's/^/    [clean] /g'

        exit "$exit_code"
    }
    trap 'teardown' EXIT

    docker_compose logs \
        --follow \
        > "$tgt_dir/docker_compose_log.txt" \
        &

    report_dir="$tgt_dir/report"
    mkdir "$report_dir"

    if [ $dev -eq 1 ] ; then
        time \
            bash scripts/with_build_env.sh \
                --docker-flag "--network=${compose_proj_name}_default" \
                --docker-flag --interactive \
                --docker-flag --tty \
                $docker_flags \
                bash
    else
        echo "Running tests..."
        host_proj_dir="$(bash scripts/docker_hostpath.sh "$(pwd)")"

        time \
            docker run \
                $docker_flags \
                --rm \
                --init \
                --user="$(id -u)":"$(id -g)" \
                --network=${compose_proj_name}_default \
                --volume="$host_proj_dir/target:/go/src/test/target" \
                --volume="$host_proj_dir/test/journey_tests:/go/src/test/test/journey_tests" \
                trustap/journey_tester:latest \
                    -main-file="$tgt_dir/journey_tester.go" \
                    -tests-dir="test/journey_tests" \
                    -sample-config="test/journey_tests/journey_tester.sample.yaml" \
                    -config="$tgt_confs_dir/journey_tester.yaml" \
                    -result-dir="$report_dir" \
                    -output=minimal \
                    "$@"
    fi
}

populate_conf_files() {
    if [ $# -ne 2 ] ; then
        echo "usage: $0 <env> <tgt-dir>" >&2
        exit 1
    fi

    local env="$1"
    local tgt_dir="$2"

    go run tools/merge_yaml/main.go \
        "test/envs/configs/journey_tester.yaml" \
        "test/envs/env_${env}/journey_tester.yaml" \
        > "$tgt_dir/journey_tester.in.yaml"

    gomplate \
        --file "$tgt_dir/journey_tester.in.yaml" \
        --context .='test/envs/vars.env?type=application/x-env' \
        --out "$tgt_dir/journey_tester.yaml"
}

gen_docker_compose_confs() {
    # `$0 <src-dir> <tgt-dir>` generates new `docker_compose.yaml` files in
    # `tgt-dir` where relative paths inside the container are replaced with
    # absolute paths on the host to allow `docker compose` to be invoked from
    # within a Docker container, where these paths are then based on absolute
    # paths on the Docker server's host.

    if [ $# -ne 2 ] ; then
        echo "usage: $0 <src-dir> <tgt-dir>" >&2
        exit 1
    fi

    local src_dir="$1"
    local tgt_dir="$2"

    local host_abs_src_dir="$(bash scripts/docker_hostpath.sh $(pwd)/$src_dir)"
    for conf_env in 'common' 'live' 'mock' ; do
        local dir="$src_dir"
        if [ "$conf_env" != 'common' ] ; then
            dir="$dir/env_$conf_env"
        fi

        sed \
            --expression "s|source: \./|source: $host_abs_src_dir/|" \
            --expression "s|source: \.\./|source: $host_abs_src_dir/../|" \
            "$dir/docker_compose.yaml" \
            > "$tgt_dir/$conf_env.yaml"
    done
}

main "$@"
