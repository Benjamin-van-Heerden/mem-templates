---
name: background-jobs
description: Background, periodic and scheduled work, and caching, in this single-binary app - goroutines owned by serve() and stopped on shutdown, the every() helper for periodic jobs, gocron for real schedules, durable jobs that must survive restarts, and caching slow reads with otter and singleflight. Use when work must run outside a request, on a timer, later, or when a slow query needs caching.
---

# Background Jobs and Caching

The app is one process on one server, so background work runs inside it as goroutines that `serve()` in `cmd/app/serve.go` starts, and stops on shutdown. There is no separate worker or queue service.

## Rules

- **Never start work in a handler that outlives the request.** A goroutine started there has no owner and dies silently on restart. Record what must happen (a row in a table) and let a job pick it up, or do it within the request if it is quick.
- **Every job is started in `serve`** with `wg.Go(...)` under the `jobs` context, which is cancelled on shutdown before the server waits for in-flight requests. Jobs must return promptly when their context ends: pass it to every query and call.
- **Jobs are idempotent.** A restart can interrupt one halfway, and the next tick runs it again. Use upserts, unique constraints, or a status column that the job updates in the same transaction as its work.
- **Log failures and keep going.** A failing tick logs an error with the job's name and tries again next time.

## Periodic jobs

`every(ctx, interval, name, log, job)` in `cmd/app/jobs.go` runs a job at once and then on each tick. The job returns a count, which is logged when non-zero:

```go
wg.Go(func() { every(jobs, time.Hour, "delete expired sessions", log, authService.DeleteExpiredSessions) })
wg.Go(func() { every(jobs, 15*time.Minute, "send reminders", log, reminders.Send) })
```

Put the job's function in its feature package (`reminders.Send(ctx) (int64, error)`), taking its dependencies from the feature's struct.

## Schedules ("every day at 06:00")

When a job must run at a time of day, add `github.com/go-co-op/gocron/v2`: one scheduler created in `serve`, jobs registered with `gocron.DailyJob(1, gocron.NewAtTimes(gocron.NewAtTime(6, 0, 0)))` and `gocron.WithSingletonMode(gocron.LimitModeReschedule)`, and `scheduler.Shutdown()` on the way out. Set the scheduler's location explicitly (`gocron.WithLocation`), because the server's time zone may be UTC.

## Work that must survive restarts

For jobs that must not be lost (sending an email after an action, a long import), keep them in a table: `jobs(id, kind, payload jsonb, run_at, attempts, last_error, done_at)`. The action inserts a row in the same transaction as its other writes, and a periodic job claims due rows with `SELECT … FOR UPDATE SKIP LOCKED`, runs them, and marks them done or schedules a retry with backoff. If this grows beyond a handful of job kinds, discuss River (riverqueue.com, a Postgres job queue for Go) with the user before building more.

## Caching slow reads

Cache only what is slow and may be slightly stale (an expensive aggregate, a call to an external API), and say how stale in the UI when it matters.

- **otter v2** (`github.com/maypok86/otter/v2`), an in-memory cache with expiry and size limits. Create one per kind of data in `serve`, sized and timed for it, and hand it to the feature.
- **singleflight** (`golang.org/x/sync/singleflight`), so that many requests for the same missing key run the query once. otter's `Get` with a loader does this for you.
- The key includes everything the result depends on: the user or their permissions, filters, the period.
- After a write that changes cached data, invalidate the affected keys in the same handler.
- The cache is per process and empties on restart; never treat it as storage.
