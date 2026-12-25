# CI

Pull-request checks run on the maintainer's own Windows machine via three
GitHub Actions self-hosted runners, instead of GitHub-hosted runners.
The release workflow (`release.yml`) stays on GitHub-hosted macOS
runners: signing and notarization need that environment, and release
secrets must never be reachable from PR jobs.

## Runners

- Three persistent (non-ephemeral) runner instances registered to this
  repository only, labelled `global-clock-ci` (plus the default
  `self-hosted`/`Windows`/`X64` labels).
- Install dirs: `C:\actions-runner\ci-1`, `C:\actions-runner\ci-2` and
  `C:\actions-runner\ci-3`. Three instances let the `test`, `lint` and
  `race` jobs start together instead of queueing, while `test` spreads
  the suite across four shards on the machine's cores.
- Autostart: scheduled tasks `GlobalClockCI-ci-1` / `GlobalClockCI-ci-2`
  / `GlobalClockCI-ci-3` launch `run.cmd` at logon. Restart the tasks (or
  re-run `run.cmd` in the runner dir) if a runner dies; check state with
  `gh api repos/kvoon3/global-clock/actions/runners`.
- First run on a fresh runner downloads Go and NSIS (mygo fetches NSIS
  itself on Windows); later runs reuse the warm caches under the user
  profile, which is where most of the time saving comes from.

## Enforcement (no check, no merge)

`main` is protected:

- Pull requests required (approving reviews: 0 — solo maintainer).
- Required status checks, strict (branch must be up to date):
  `test`, `lint`, `race`.
- `enforce_admins`: the rule binds administrators too.
- Force pushes and deletions disabled.
- The repository allows only rebase merging; merge commits and squash
  merging are disabled, so `main` keeps linear history.

`test` runs the full suite through `scripts/test-shards.ps1`: it compiles
the test binary once and runs four `-run` shards in parallel, balanced by
the duration weights in the script (tests absent from the table get
0.16s), and runs the `clock` and `tools/nocomment` packages. Refresh the
weight table from `go test -count=1 -json .` when slow tests are added or
move. `lint` also runs vet, the no-comment policy, the `devbadge` tests
(`TestDev*`, `TestShortDirHash*`) under the tag, and the cross-compile and
installer builds; its lint runs cap `--concurrency=2` so the test shards
keep their CPU. `race` runs the same script with `-Shards 2 -Race -Short
-SkipExtraPackages` over the concurrency tests in `$racePatterns`
(updater background checks and installs, online-gallery fetches,
background picker and eyedropper goroutines, pixel weather refetch, pin
ordering, coalescing) under the race detector. Race instrumentation slows
every painted UI frame by an order of magnitude and the full rendering
suite took ~50 minutes under it, while the non-race `test` job still runs
every test. Add new concurrency tests to `$racePatterns`.

Because the checks only run on the local runners, they fail closed:
if all runners are offline (machine asleep/off), checks never pass
and nothing can merge. That is intentional — a skipped check must
never look like a passed one.

Break-glass (machine down, urgent fix): an admin can temporarily
delete the protection, merge, then re-apply it with the payload below.
Prefer fixing the runner; use glass only when the machine itself is
the outage.

```sh
gh api -X DELETE repos/kvoon3/global-clock/branches/main/protection
gh api -X PUT repos/kvoon3/global-clock/branches/main/protection --input protection.json
```

with `protection.json`:

```json
{
  "required_status_checks": { "strict": true, "contexts": ["test", "lint", "race"] },
  "enforce_admins": true,
  "required_pull_request_reviews": { "required_approving_review_count": 0 },
  "restrictions": null,
  "allow_force_pushes": false,
  "allow_deletions": false
}
```

## Security notes

- Runners are scoped to this repository, not the owner/user account.
- GitHub does not auto-run self-hosted jobs for fork pull requests;
  they need manual approval. Only approve branches you trust — job code
  executes as the logged-in user on this machine.
- CI jobs receive no release secrets; the update signing key and the
  code-signing certificate are used only by the manually run release
  steps, never by `ci.yml`.

## Removing a runner

```powershell
cd C:\actions-runner\ci-1
.\config.cmd remove --token <remove-token>   # from repo Settings > Actions > Runners
Unregister-ScheduledTask -TaskName GlobalClockCI-ci-1 -Confirm:$false
```
