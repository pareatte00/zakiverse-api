---
name: local-add-scheduler-job
description: Add a recurring background job with the project's panic-safe runner. Use for "add cron", "background job", "periodic cleanup".
---

# Add a scheduler job

1. **Create** `src/scheduler/<job>/<job>_scheduler.go` with a `Scheduler` struct, `NewScheduler(service)` and `Run(ctx)`. `Run` calls one service method, logs an error with `logger.Error(..., logger.Field(cst.LoggerKeyError, err))` and returns. The logic belongs in the service.

2. **Register** it in [src/scheduler/scheduler.go](../../../src/scheduler/scheduler.go):
   ```go
   go New(interval, <job>.NewScheduler(service.X)).Start(ctx)
   ```
   It runs once at startup and then on every tick.

3. **Don't add `recover()`**: [src/scheduler/runner.go](../../../src/scheduler/runner.go) already catches panics.

4. **Make it safe to run twice.** Every API instance runs every job, and a restart runs it again: claim rows with a conditional `UPDATE`, don't read then write.

5. **Verify**: test the service method, then start the API against a local database and check the effect.

Reference: [src/scheduler/pack_pool/pack_pool_scheduler.go](../../../src/scheduler/pack_pool/pack_pool_scheduler.go)
