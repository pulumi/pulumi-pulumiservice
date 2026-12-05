#!/usr/bin/env bash
# Regenerates the provider's per-entity-type RBAC scope enums
# (RbacOrganizationScope, RbacStackScope, RbacEnvironmentScope,
# RbacAccountScope in provider/pkg/functions/zz_generated_rbac_scopes.go) from
# the Pulumi Cloud SDK's scopes, categorized by entity type in
# provider/pkg/rbacscopes/scopes.yaml. Descriptions come from scopes.yaml, or
# from the vendored OpenAPI spec (provider/pkg/cloud/spec.json) for scopes
# scopes.yaml doesn't describe.
#
# Run it after upgrading github.com/pulumi/pulumi-cloud-sdk/go or editing
# scopes.yaml. It fails if the SDK has a scope scopes.yaml doesn't list.
#
# Generation also fails if it would drop a value the enums already have,
# because removing an enum member breaks SDK users. Pass --allow-removals when
# that is intended (and note it in the CHANGELOG as a breaking change).
#
# Usage: scripts/gen-rbac-scopes.sh [--allow-removals]

set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

gen_flags=()
for arg in "$@"; do
  case "$arg" in
    --allow-removals) gen_flags+=(-allow-removals) ;;
    *) echo "unknown argument: $arg" >&2; exit 1 ;;
  esac
done

cd "${repo_root}/provider"
go run ./tools/gen-rbac-scopes "${gen_flags[@]+"${gen_flags[@]}"}" \
  -spec pkg/cloud/spec.json \
  -out pkg/functions/zz_generated_rbac_scopes.go
