# Legacy Skills artifact transaction (#858)

This describes the draft implementation, not a released capability or a
cross-platform qualification claim.

## Ownership and lifecycle

The preserved legacy `plugin-kit-ai skills generate` command uses one
`Repository.ApplyArtifacts` operation. A private current-user state namespace
under `~/.uap-skills-state-v1/<canonical-project-path-sha256>` holds the OS
mutation lock, the state anchor and immutable receipt/journal documents. It is
outside the selected project. The anchor binds the project and state directory
identities, independently sealed document references, and the durable decision.

Recovery runs under the same lease before rendering. Generation uses the
recorded artifact inventory, not the names or generated-looking content of
arbitrary existing files. The whole desired batch is observed before changes.
Prepared file identities survive exclusive moves through a private project-local
staging directory. A prepared interruption rolls back; a committed interruption
verifies the published result and resumes cleanup. Only recorded, empty
directories created by the tool are eligible for pruning. Unknown files are
never recursively deleted.

## Compatibility and refusal

- Existing unrecorded output whose bytes already equal the desired output is a
  read-only no-op. It does not become owned. A conflicting unrecorded file is
  refused. Preserve or move it explicitly before requesting a new generation;
  do not manufacture or edit the ownership state.
- Missing, changed or replaced recorded objects and unknown pre-intent staging
  or metadata refuse further mutation. Preserve the state and all retained
  files for inspection. The draft does not provide an automatic force/adoption
  path.
- No native runtime, authentication, VS Code, YAML retirement or release changes.

## Qualification boundary

The candidate currently uses POSIX UID/mode and held-object checks; real Linux
and Darwin test evidence is required. The Darwin ACL and cross-principal
boundary must still be qualified. Windows mutation admission deliberately
refuses rather than using an unproven ACL fallback (see #1163). This is not
Windows lifecycle compatibility and must not be merged as complete while the
existing Windows E2E contract is unmet. The private state trust boundary does
not claim isolation from hostile same-user or privileged processes. Race and
durability guarantees must be tested on the supported filesystems, not inferred
from a clean compilation.

The existing package-manager workflow executes named native state-owner
restart cases and the actual legacy CLI lifecycle. A skipped, queued or
unexecuted case is not a PASS.
