#!/usr/bin/env bash
# Runs the integration tests against a throwaway docker compose stack.
#
#   backend/integration/run.sh                 # start the stack, run every test, remove the stack
#   backend/integration/run.sh -run TestAuth   # extra arguments go to `go test`
#
# Environment:
#   NTA_IT_PROJECT=nta-integration  compose project name of the test stack
#   NTA_IT_KEEP=1                   leave the stack running afterwards (reuse it with NTA_IT_REUSE=1)
#   NTA_IT_REUSE=1                  don't build or start the stack, use the running one
#   NTA_IT_RESILIENCE=0             skip the tests that stop and start containers
#   NTA_IT_IMAGE_TAG=<tag>          don't build: use the images nta-integration-<service>:<tag>
#                                   that are already loaded (CI loads the images the PR built)
#
# The stack uses its own ports (see compose.override.yml), so it runs next to the
# development stack, and its own volumes, so it never touches development data.
# Turnstile tokens are checked against Cloudflare, so the stack needs internet access.
set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
project=${NTA_IT_PROJECT:-nta-integration}
# --env-file /dev/null: the stack must not depend on a developer's .env.
compose=(docker compose --env-file /dev/null -f "$root/docker-compose.yml" -f "$root/backend/integration/compose.override.yml" -p "$project")

if [[ "${NTA_IT_REUSE:-0}" != 1 ]]; then
  if [[ "${NTA_IT_KEEP:-0}" != 1 ]]; then
    trap 'status=$?; [[ $status -ne 0 ]] && "${compose[@]}" logs --no-color --tail=200 > "${TMPDIR:-/tmp}/$project.log" 2>&1 && echo "service logs: ${TMPDIR:-/tmp}/$project.log"; "${compose[@]}" down -v --remove-orphans >/dev/null 2>&1; exit $status' EXIT
  fi

  # Start from empty volumes, so the seed runs and old data can't hide a bug.
  "${compose[@]}" down -v --remove-orphans >/dev/null 2>&1 || true
  build=--build
  if [[ -n "${NTA_IT_IMAGE_TAG:-}" ]]; then
    # Test the images as they were built; a missing one is an error, not a reason to build.
    build=--no-build
  fi
  "${compose[@]}" up -d "$build" --wait --wait-timeout 300
fi

resilience_project=$project
if [[ "${NTA_IT_RESILIENCE:-1}" == 0 ]]; then
  resilience_project=
fi

cd "$root/backend/integration"
NTA_IT_COMPOSE_PROJECT=$resilience_project \
NTA_IT_COMPOSE_FILES="$root/docker-compose.yml:$root/backend/integration/compose.override.yml" \
  go test -count=1 -timeout 30m "$@" ./...
