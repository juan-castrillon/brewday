# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Show nachguss amount in the lautern screen
- Add frontend helper to input partial nachguss and see how much is missing
- Add field to input real nachguss
- Add VDW Hops to summary and add input fields to take notes on them
- Add Original Recipe to summary
- Add configuration option to input templates for the summary (`summary-templates`)
- Add new data available for summaries:
  - Yeast attenuation (Apparent)
  - Primary Fermentation Duration (Hours)

### Removed

- Nachguss reminder in the rast screens
- Past data from db migrations

## [3.1.1] - 2026-10-31 

### Added

- Stop button to skip fermentation wait if wanted

### Changed

- Fixed non ARM docker image

## [3.1.0] - 2026-09-03

### Added

- `brewday` native JSON recipe format
- Delete functionality including recipes and stats independently
- `brewing-systems` support to define brewing systems and their measurement to facilitate volume measurements and split statistics
- `brewing_system` column to `recipes` and `stats` tables in sqlite database. By default all recipes will have `undefined`

### Changed

- Fixed bug where dry hop ingredients could not have a "/"
- Fixed bug where going to stats while working on a recipe before boiling resulted in a broken page

## [3.0.0] - 2026-04-18

### Added

- HA Notifier. Works by using Home Assistant (and a device with its companion app) to send notifications via the `notify` service

### Changed

- **Breaking Change** Changed notifier configuration syntax. Now a `type` is expected and under `settings` the specific configuration for the type

## [2.2.0] - 2026-03-16

### Added

- Notes support for individual dry hops
- Add bottling time to summary
- Optional configuration parameter `process.lautern-rest-time-min`. Defaults to 15 minutes
- Lautern real duration now shown in summary
- Notifications on fermentation and secondary fermentation now checked for all recipes when the app starts (instead of having to open the page)
- Correction of Gravity measurements during fermentation both for refractometers and hydrometers based on Terril Linear and Novotny linear correlation models

### Changed

- Fixed summary bugs:
  - Last rast and notes are now displayed in summary
  - Water for sugar solution is now shown in the pre-bottling part
    - Added `bottling_water` column to `summaries` db for persistent storage

### Removed
- Wrong assumption to always add 1L to the recipe volume to take into consideration yeast loss. This must be done in the recipe not here 

## [2.1.0] - 2026-02-28

### Added

- Statistics page showcasing Evaporation and Efficiency from past recipes
  - For existing DBs, manual cleanup is necessary
    ```sql
    ALTER TABLE "summaries" DROP COLUMN timeline;
    ALTER TABLE "summaries" DROP COLUMN stats_effiency;
    ALTER TABLE "summaries" DROP COLUMN stats_evaporation;
    ```

### Changed

- Added proper SQL migrations
- Added seed data for statistics from past recipes
- Update dependencies
  - `github.com/knadh/koanf/providers/file` v1.2.0 -> v1.2.1
	- `github.com/knadh/koanf/v2` v2.2.2 -> v2.3.2
	- `github.com/labstack/echo/v4` v4.13.4 -> v4.15.1
	- `github.com/mattn/go-sqlite3` v1.14.28 -> v1.14.34
	- `github.com/stretchr/testify` v1.10.0 -> v1.11.1

## [2.0.5] - 2025-07-19

### Changed
- Updated to go 1.24
- Update dependencies
  - `github.com/knadh/koanf/parsers/yaml` v0.1.0 -> v1.1.0
  - `github.com/knadh/koanf/providers/env` v0.1.0 -> v1.1.0
  - `github.com/knadh/koanf/providers/file` v0.1.0 -> v1.2.0
  - `github.com/knadh/koanf/v2` v2.0.1 -> v2.2.2
  - `github.com/labstack/echo/v4` v.11.1 -> v4.13.4
  - `github.com/mattn/go-sqlite3` v.1.14.22 -> v1.14.28
  - `github.com/rs/zerolog` v1.30.0 -> v1.34.0
  - `github.com/stretchr/testify` v.1.8.4 -> v1.10.0
- Update actions in pipeline to latest
- Update gotify recommendation

## [2.0.4] - 2025-07-19

### Changed

- New logo that is way cooler

## [2.0.3] - 2024-06-08

### Changed

- ARM Base image is now `arm64v8/debian:bookworm-slim`. This fixes the execution issues but makes the image considerably more heavy (~100MB)

## [2.0.2] - 2024-06-08

- Fix CGO compilation in ARM targets

## [2.0.1] - 2024-06-08

- Compile binaries with CGO=1 to enable sqlite 

## [2.0.0] - 2024-06-08

### Added
- Option in frontend to select summary format
- Option to add notes in each hop
- Persistent storage option based on `sqlite` to enable application restarts without data loss
- New Dry Hopping front end that makes sense

## [1.0.1] - 2024-02-02

### Added
- Fixed status bug where recipes that are just starting had a "Unknown" status, and could not be continued

## [1.0.0] - 2023-11-21

### Added
- Recipes page with a list of all active recipes and possibility to continue a recipe.
- Extended fermentation with notification setting pages. Now, the user can choose which notifications to receive and when.
- Added dry hop , secondary fermentation and bottling to the process.

### Changed
- Fixed efficiency calculation for mash.


## [0.3.0] - 2023-10-01

### Added
- Extended Mash View: Now, an overview of missings rasts and their duration can be seen from any rast.

### Changed
- Improved color scale for estimating EBC. The scale now contains better colors for the higher values and covers a wider range of values. The method is now also more robust, avoiding panics when the EBC is out of range.

## [0.2.0] - 2023-09-25

### Added
- Configuration trough YAML file and/or environment variables.
- Notifications for timers via Gotify

## [0.1.1] - 2023-09-09
### Changed

- Changed "Läuterruhe" from 1 to 15 minutes.

## [0.1.0] - 2023-09-09

Initial release.
