# Task Scheduler

The scheduler coordinates automated scraper runs using standard Cron expressions interpreted in the configured system timezone.

![Task Scheduler](../../images/schedule.png)

## Scheduler Controls

Inside `Schedule`, administrators can:

- Inspect enabled state, Cron expression, last run timestamp, and outcome for every registered scraper task.
- Edit individual task schedules or batch-update multiple jobs in one save.
- Trigger any task immediately without waiting for the next Cron tick.
- Review execution history logs including failures and runtime durations.

![Schedule Execution History](../../images/schedule-history.png)

## Common Cron Expressions

| Expression | Schedule |
| --- | --- |
| `0 */1 * * *` | Every hour on the hour |
| `0 */2 * * *` | Every 2 hours |
| `*/30 * * * *` | Every 30 minutes |
| `0 8 * * *` | Daily at 08:00 |
| `0 8,18 * * *` | Daily at 08:00 and 18:00 |
| `0 9 * * 1-5` | Weekdays at 09:00 |
| `0 10 * * 5` | Fridays at 10:00 |

## Timezone & Timeout

- The scheduler uses `System Settings -> System -> Timezone` and injects `TZ`, `UTOPIA_TIMEZONE`, and `UTOPIA_UTC_OFFSET_SECONDS` into plugin subprocesses.
- Global timeout is set by `task_timeout_seconds` (default `30` seconds) and exposed as `UTOPIA_TASK_TIMEOUT`.
- Override timeout per module when a single source needs longer execution windows.
