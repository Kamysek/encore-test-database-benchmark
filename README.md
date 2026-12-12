# encore test PostgreSQL contention repro

A small, self-contained Encore (`sdk.encore.dev/v2`) Go repository that reproduces local Postgres contention when running `encore test` across multiple packages concurrently with `encoretest.Begin(t)`.

## The problem

By default, `encore test` runs `go test ./...` with `-p=<num CPUs>`. When packages are independent and each test gets its own database, running packages in parallel would normally be faster than running them one by one.

In practice, increasing concurrency has the opposite effect on stock `encore v2.0.6`:

- At `-p=1`, 15 simple `INSERT`/`SELECT` subtests take 3.19s–4.04s per service (33.88s total).
- At `-p=2`, per-package times climb to 6.02s–19.70s and total wall time (53.48s) is 1.58x slower than `-p=1`.
- At `-p=4`, per-package times jump to 66.49s–77.45s (~20x slower per package) and total wall time (147.57s) is 4.36x slower than `-p=1`.

As a result, parallel `encore test` runs don't scale here, and limiting concurrency to `-p=1` is much faster than letting Go run packages in parallel.

## Repository contents

- `encore.app.json` and `go.mod` (`sdk.encore.dev/v2 v2.0.6`, `framework.encore.dev/v2 v2.0.6`)
- `svc1/` through `svc8/`: 8 minimal services, each containing:
  - `migrations/001_init.up.sql` (two tables: `items` and `item_events`)
  - `service.go` (a `POST /api/v1/svcN/items` endpoint using `DB.Write()`)
  - `service_test.go` (15 subtests calling `encoretest.Begin(t)` followed by an `INSERT` and `SELECT`)
- `bench.sh`: precompiles the test binaries (`encore test go test -exec=true ./...`), then runs `-p=1`, `-p=2`, and `-p=4` with `-count=1`

## Running it

```bash
git clone git@github.com:Kamysek/encore-test-database-benchmark.git
cd encore-test-database-benchmark
./bench.sh
```

Or run each step manually:

```bash
encore test go test -exec=true ./...
encore test go test -count=1 -p=1 ./...
encore test go test -count=1 -p=2 ./...
encore test go test -count=1 -p=4 ./...
```

## Timings (encore v2.0.6, macOS arm64, clean cache)

| Flag | Per-package (`svc1`-`svc8`) | Total wall time | vs `-p=1` |
| --- | --- | --- | --- |
| `-p=1` | 3.19s - 4.04s | 33.88s | 1.00x |
| `-p=2` | 6.02s - 19.70s | 53.48s | 1.58x slower |
| `-p=4` | 66.49s - 77.45s | 147.57s | 4.36x slower |

## Testing daemon-side changes in mod.rs

To check how much of the slowdown came from the daemon itself, I tested three local changes in `crates/encore_cli/src/daemon/test/mod.rs`:

1. Non-blocking `ReleaseInstance` (`mod.rs:2135`, `2708-2716`): `CreateInstance` spawns onto a `JoinSet`, while `ReleaseInstance` awaited `drop_sql_clone` (`DROP DATABASE IF EXISTS ... WITH (FORCE)`) inline inside the `tokio::select!` stream loop, which delayed reading the next `CreateInstance` until the drop completed. I moved `drop_sql_clone` into a background task.
2. Concurrent `teardown()` drops (`mod.rs:2075-2083`): At the end of each package, `TestRun::teardown` dropped remaining `created_dbs` (including unused warm clones) sequentially. I changed that loop to use a `JoinSet`.
3. Fewer warm pre-clones (`mod.rs:450`): Lowered `WARM_CLONES_REFLINK` from `8` to `2`. At `-p=4`, four packages each pre-cloning 8 databases produced 32+ concurrent `CREATE DATABASE`, role grant, and `COMMENT ON DATABASE` statements at once.

```diff
--- a/crates/encore_cli/src/daemon/test/mod.rs
+++ b/crates/encore_cli/src/daemon/test/mod.rs
@@ -447,7 +447,7 @@ fn destroy_when_idle(
 
 /// How many spare clones of a database a run keeps ready when a clone shares
 /// its template's blocks: it costs neither time nor space to have them waiting.
-const WARM_CLONES_REFLINK: usize = 8;
+const WARM_CLONES_REFLINK: usize = 2;
 
 /// How many when a clone is a copy of the template, in time and in space.
 const WARM_CLONES_COPY: usize = 2;
@@ -2075,11 +2075,16 @@ impl TestRun {
         if let Some(conn) = self.conn.get().cloned() {
             let dbs = std::mem::take(&mut *self.created_dbs.lock().await);
             tracing::debug!(count = dbs.len(), "test run: dropping the run's databases");
+            let mut set = tokio::task::JoinSet::new();
             for db in dbs {
-                if let Err(e) = drop_database_force(&Self::setup(&conn, &db, None)).await {
-                    tracing::warn!(database = db, error = %e, "failed to drop test database");
-                }
+                let conn = conn.clone();
+                set.spawn(async move {
+                    if let Err(e) = drop_database_force(&Self::setup(&conn, &db, None)).await {
+                        tracing::warn!(database = db, error = %e, "failed to drop test database");
+                    }
+                });
             }
+            while set.join_next().await.is_some() {}
         }
         self.leave_cluster(shutdown);
         // Its ClickHouse instances go too, and its hold on the server.
@@ -2132,9 +2137,12 @@ struct InstanceRecord {
 
 impl InstanceRecord {
     /// Tears down what the instance holds.
-    async fn release(self, run: &TestRun) {
+    async fn release(self, run: &Arc<TestRun>) {
         if let Some(clone) = self.sql_clone {
-            run.drop_sql_clone(&clone).await;
+            let run = run.clone();
+            tokio::spawn(async move {
+                run.drop_sql_clone(&clone).await;
+            });
         }
         if let Some(objects) = self.objects {
```

Before and after timings (both run with a freshly restarted daemon and wiped Postgres test cache):

| Flag | Stock `encore v2.0.6` | Patched |
| --- | --- | --- |
| `-p=1` | 33.88s (3.19s - 4.04s/pkg) | 25.76s (1.85s - 3.73s/pkg) |
| `-p=2` | 53.48s (6.02s - 19.70s/pkg) | 25.51s (3.41s - 7.18s/pkg) |
| `-p=4` | 147.57s (66.49s - 77.45s/pkg) | 47.97s (9.53s - 35.16s/pkg) |

These changes improve wall time across the board (roughly 3.1x faster at `-p=4`), but they still don't solve the underlying scaling issue: adding parallelism does not make the suite faster. With the patch, `-p=2` (25.51s) only breaks even with `-p=1` (25.76s), and `-p=4` (47.97s) is still 1.86x slower than `-p=1`, whereas 8 independent packages at `-p=4` would ideally be faster than `-p=1`.

The core issue is that all concurrent test packages share a single Postgres instance and run `CREATE DATABASE` and `DROP DATABASE` for each test. Even with `STRATEGY = SNAPSHOT` (`pg_pagestore`) and `fsync=off` / `synchronous_commit=off` / `full_page_writes=off`, database creation and deletion still serialize on Postgres's cluster-wide `pg_database` catalog lock and keep `pg_pagestore`'s merger/checkpointer busy. While packages contend on that shared instance, daemon-side changes only lower the constant factor without fixing parallel scaling.
