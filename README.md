# Claret

[![Server](https://github.com/evaan/Claret/actions/workflows/Server.yml/badge.svg)](https://github.com/evaan/Claret/actions/workflows/Server.yml)
[![ScheduleBuilder](https://github.com/evaan/Claret/actions/workflows/ScheduleBuilder.yml/badge.svg)](https://github.com/evaan/Claret/actions/workflows/ScheduleBuilder.yml)

A schedule builder for Memorial University students, with course search, instructor ratings, calendar exports, and shareable schedules.

- `Server/` — Go API and scrapers.
- `ScheduleBuilder/` — React frontend built with Bun.

## Scraping all semesters with Docker Compose

`compose.yml` enables `SCRAPER_ALL=true`, including all archived/View Only
semesters available from MUN's Self-Service catalog. Semester discovery follows
every page of the upstream term list; terms no longer exposed by MUN cannot be
scraped.

Rebuild the server to apply scraper changes and start a catalog run:

```sh
docker compose up -d --build server
docker compose logs -f server
```

Look for `Discovered N semesters (SCRAPER_ALL=true)` and `Processing semester`
in the logs. The initial historical backfill can take a long time. Only verified
complete View Only catalogs are skipped on subsequent runs; legacy and incomplete
catalogs are retried. Some archived MI sections have broken faculty-name lookups
in Banner: these retain any existing meetings/instructors without blocking the
rest of the semester. Missing details are not treated as an empty schedule.
The completeness flag is added by the server's default automatic migration.
Catalogs refresh on startup and Mondays at 05:30 in the configured timezone;
startup runs during MUN's 03:00–04:59 maintenance window are skipped.
