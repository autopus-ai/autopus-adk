# Shadow test selection

`auto ci select` predicts tests affected by a Git change. The full suite remains required on every run. A successful prediction alone never satisfies CI. Keep existing required checks and branch protection in place. The design borrows [Stripe's observed dependency approach](https://stripe.dev/blog/selective-test-execution-at-stripe-fast-ci-for-a-50m-line-ruby-monorepo), with static import expansion where the repository can provide it.

## 1. Record the baseline

Run the full suite at a known, clean baseline commit. Have its test reporter export JSON with stable, unique test IDs, repository-relative paths using `/`, and the exact commit from `git rev-parse HEAD`. Store all evidence outside the worktree or under untracked `.autopus/`. An example for a repository with four tests follows.

```json
{
  "commit": "<full baseline commit SHA>",
  "complete": true,
  "shared": ["config/settings.yaml"],
  "tests": [
    {"id":"shop.TestPrice","file":"shop/price_test.go","status":"pass"},
    {"id":"cart renders","file":"web/cart.test.ts","inputs":["web/labels.json"],"status":"fail"},
    {"id":"tests/test_price.py::test_price","file":"tests/test_price.py","inputs":["shop/price.py","fixtures/sku.json"],"status":"pass"},
    {"id":"checkout::policy","file":"checkout/tests/policy.rs","mandatory":true,"status":"pass"}
  ]
}
```

```sh
auto ci select record --observations /tmp/observed.json > /tmp/index.json
```

Only declare `complete: true` for a complete inventory with all relevant inputs. Status is `pass`, `fail` or `skip`. Mark non-optional checks with `mandatory: true` and glob, directory and discovery tests with `discovery: true`. Both categories and prior failures or skips are always selected. List shared setup and global dependencies in `shared`.

The index imports observations from the operator's own runner. It cannot detect fabricated inputs, silent omissions or undeclared environmental dependencies. Include the runtime, toolchain, suite and configuration in the artifact identity and use a compatible index only. Do not run code supplied in a PR to make decisions about skipping checks.

- **Go** expands reverse imports through `auto impact`. To include measured statement coverage, collect a separate profile per test and pass `--go-cover` repeatedly. Coverage alone cannot see fixture reads. Also record those files in `inputs`.
- **TypeScript** follows resolvable static imports and combines them with observed files from the test runner. Include dynamic dependencies and test data in `inputs`.
- **Python** uses observed project imports and file reads per test, including transitive imports and files opened by shared fixtures. Missing Python inputs on a passing, optional test widen to the full suite.
- **Rust** groups changed sources and observed source inputs by their enclosing `Cargo.toml`. Include source paths from every dependent crate used by the test in the observation. A crate without a resolvable manifest widens the plan.

```sh
go test -count=1 -run '^TestPrice$' -coverpkg=./... -coverprofile=/tmp/price.out ./shop
auto ci select record --observations /tmp/observed.json \
  --go-cover shop.TestPrice=/tmp/price.out > /tmp/index.json
```

## 2. Inspect and compare

In the changed checkout, choose the same baseline commit. A missing or stale index, a non-ancestor base, changed shared setup, new or deleted files and unresolved dependencies request the entire suite. The full runner must rediscover the inventory on fallback. The old index may lack newly added tests.

```sh
auto ci select --base origin/main --index /tmp/index.json --json
auto ci select --base origin/main --index /tmp/index.json --results /tmp/full.json --json
```

The second command audits a completed full run at the current clean commit. Its JSON uses the baseline format and needs only `commit`, `complete`, and a row with `id` and `status` for each test. The report names selected and excluded IDs, selection reasons, and failures among the excluded tests. An empty `missed_failures` array means a complete comparison with zero misses. Null means no comparison. A failed suite, missed failure, skipped check, stale result or incomplete comparison exits nonzero. An offline report has no measured selection duration.

## 3. Execute through an explicit adapter

```sh
auto ci select --base origin/main --index /tmp/index.json \
  --runner /opt/ci/trusted-adapter --timeout 15m --json
```

The adapter is an operator-provided executable at an absolute path. It runs in the clean repository root and receives a JSON object on standard input. First it gets `{"full":false,"tests":["shop.TestPrice"],"commit":"<HEAD SHA>"}` with the actual selection, then `{"full":true,"tests":[],"commit":"<HEAD SHA>"}` for independent full discovery. A full fallback sends only the second request. Map IDs to tests as data, never via shell interpolation. Send one result manifest to standard output, keeping logs separate. A nonzero process exit remains a failure even when the JSON contains passing tests. Each call has its own timeout and a 32 MiB capture limit per stream.

The report contains the observed outcomes and durations in milliseconds for both calls. Keep the project’s existing full CI as the authority. No automatic narrowing or test omission is enabled by this command.
