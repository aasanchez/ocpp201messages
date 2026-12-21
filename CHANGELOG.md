# Changelog

This file lists the changes in each release of `ocpp201messages`. The
version numbers follow [Semantic Versioning](https://semver.org/). v1.0.0
is the first release. The module path has no major-version suffix: it
stays `github.com/evcorehq/ocpp201messages`.

Each release groups its changes the [Conventional
Changelog](https://github.com/conventional-changelog/conventional-changelog)
way: breaking changes first, then features, bug fixes, documentation, and
build and CI. Each line links the pull request that made the change.

Every pull request that changes the public API or a validation rule adds a
line to the `Unreleased` section, under the heading that fits. A line names
the message or function, says what changed, cites the OCPP 2.0.1 Edition 4
section and links the pull request.

## [Unreleased]

### Build System and CI

- Add bats tests of the release scripts (`scripts/*.bats`, from the shared
  template), the `make test-scripts` target and the CI job "Script tests",
  which the required checks now include.
- The Release workflow checks the tag signature against the GPG keys of
  the `aasanchez` account. It read the keys of the repository owner, the
  `evcorehq` organization, which has none, so the v1.1.0 run failed
  ([#15](https://github.com/evcorehq/ocpp201messages/pull/15)).
- `scripts/release.sh` uses `grep`, not `rg`, which a release machine may
  lack. When the Release workflow has already created the GitHub release,
  the script keeps it instead of failing
  ([#15](https://github.com/evcorehq/ocpp201messages/pull/15)).
- Adopt the testing policy in [docs/testing.md](docs/testing.md). The fuzz,
  race and benchmark suites move from `tests_fuzz/`, `tests_race/` and
  `tests_benchmark/` into the package they test (`fuzz_test.go`,
  `race_test.go`, `bench_test.go`), without build tags, so plain
  `go test ./...` runs every fuzz seed and race test. The race test and the
  benchmark that spanned every package are split into one per message
  (`TestRace_<Message>`, `BenchmarkNew`). The schema conformance tests are
  now functional tests (`schema_conformance_functional_test.go`). CI runs
  every level under `-race`, holds each package to 90% coverage and checks
  the level of each test file. New `make` targets: `check`, `test-unit`,
  `test-functional`, `test-integration`, `test-coverage-html`,
  `lint-levels`. `make test-all` is gone; `make check test` replaces it.
  No API change.
  ([#14](https://github.com/evcorehq/ocpp201messages/pull/14))

## [1.1.0] - 2026-12-20

This release moves the module to the `evcorehq` GitHub organization. It needs
`ocpp201types` v1.2.0, the first release at its new path. The names and the
behavior of the API do not change, but the API now uses the `ocpp201types` types
from their new path.

### Build System

- The module path is now `github.com/evcorehq/ocpp201messages`. It was
  `github.com/aasanchez/ocpp201messages`. The module now requires
  `github.com/evcorehq/ocpp201types` v1.2.0. To upgrade, replace the old paths
  with the new ones in your imports and run `go get
  github.com/evcorehq/ocpp201messages@v1.1.0`. Versions up to v1.0.0 stay
  available at the old path.
  ([#13](https://github.com/evcorehq/ocpp201messages/pull/13))

## [1.0.0] - 2026-12-19

The first stable release. It holds all 64 messages of OCPP 2.0.1 Edition
4, Part 2, section 1, with the errata sheet 2026-09, and the rules that
the spec states for their fields. Every field uses the types of
`ocpp201types` v1.1.0. Tests check every message against the official JSON
schemas of Part 3, and fuzz, race and benchmark suites cover every
constructor.

### Features

- Messages Authorize, BootNotification, ClearCache, DataTransfer,
  GetLocalListVersion, Heartbeat, SendLocalList and StatusNotification
  (Part 2, Messages, sections 1.1, 1.2, 1.6, 1.13, 1.23, 1.29, 1.50 and
  1.59): the authorization, boot, heartbeat, status, data transfer and
  local list messages, one package each, with `NewRequest` and
  `NewResponse`, and the rules of their fields
  ([#4](https://github.com/evcorehq/ocpp201messages/pull/4)).
- Messages ClearVariableMonitoring, CustomerInformation, GetBaseReport,
  GetLog, GetMonitoringReport, GetReport, GetVariables,
  LogStatusNotification, NotifyCustomerInformation, NotifyEvent,
  NotifyMonitoringReport, NotifyReport, Reset, SetMonitoringBase,
  SetMonitoringLevel, SetNetworkProfile, SetVariableMonitoring and
  SetVariables (Part 2, Messages, sections 1.10, 1.12, 1.17, 1.24, 1.25,
  1.26, 1.28, 1.31, 1.34, 1.38, 1.39, 1.40, 1.48, 1.53, 1.54, 1.55, 1.56
  and 1.57): the device model, report, monitoring, reset, network profile,
  customer information and log messages, one package each, with
  `NewRequest` and `NewResponse`, and the rules of their fields
  ([#5](https://github.com/evcorehq/ocpp201messages/pull/5)).
- Messages CertificateSigned, DeleteCertificate, Get15118EVCertificate,
  GetCertificateStatus, GetInstalledCertificateIds, InstallCertificate,
  SecurityEventNotification and SignCertificate (Part 2, Messages,
  sections 1.4, 1.14, 1.16, 1.18, 1.22, 1.30, 1.49 and 1.58): the
  certificate and security event messages, one package each, with
  `NewRequest` and `NewResponse`, and the rules of their fields
  ([#6](https://github.com/evcorehq/ocpp201messages/pull/6)).
- Messages CancelReservation, ChangeAvailability, CostUpdated,
  GetTransactionStatus, MeterValues, RequestStartTransaction,
  RequestStopTransaction, ReservationStatusUpdate, ReserveNow,
  TransactionEvent, TriggerMessage and UnlockConnector (Part 2, Messages,
  sections 1.3, 1.5, 1.11, 1.27, 1.32, 1.44, 1.45, 1.46, 1.47, 1.60, 1.61
  and 1.62): the transaction, metering, cost, remote control, availability
  and reservation messages, one package each, with `NewRequest` and
  `NewResponse`, and the rules of their fields
  ([#7](https://github.com/evcorehq/ocpp201messages/pull/7)).
- Messages ClearChargingProfile, ClearedChargingLimit,
  GetChargingProfiles, GetCompositeSchedule, NotifyChargingLimit,
  NotifyEVChargingNeeds, NotifyEVChargingSchedule, ReportChargingProfiles
  and SetChargingProfile (Part 2, Messages, sections 1.7, 1.9, 1.19, 1.20,
  1.33, 1.36, 1.37, 1.43 and 1.51): the charging profile, composite
  schedule, charging limit and EV charging needs messages, one package
  each, with `NewRequest` and `NewResponse`, and the rules of their fields
  ([#8](https://github.com/evcorehq/ocpp201messages/pull/8)).
- Messages ClearDisplayMessage, FirmwareStatusNotification,
  GetDisplayMessages, NotifyDisplayMessages, PublishFirmware,
  PublishFirmwareStatusNotification, SetDisplayMessage, UnpublishFirmware
  and UpdateFirmware (Part 2, Messages, sections 1.8, 1.15, 1.21, 1.35,
  1.41, 1.42, 1.52, 1.63 and 1.64): the firmware update, firmware
  publication and display message messages, one package each, with
  `NewRequest` and `NewResponse`, and the rules of their fields
  ([#9](https://github.com/evcorehq/ocpp201messages/pull/9)).

### Tests

- Schema conformance tests check every message against the 128 official
  JSON schemas of Part 3 (2020-03-31), copied into `testdata/schemas/`: the
  messages, the field names, the Go type of each field, optional fields as
  pointers, and the cardinality and bounds that each field godoc states.
  They found no difference
  ([#10](https://github.com/evcorehq/ocpp201messages/pull/10)).
- Fuzz, race and benchmark suites for every message: 85 fuzzers of the
  integer rules, list sizes and enumeration fields, a race test and a
  benchmark of each Request and Response, built from the samples of
  `internal/testutil/sample`
  ([#11](https://github.com/evcorehq/ocpp201messages/pull/11)).

[Unreleased]: https://github.com/evcorehq/ocpp201messages/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/evcorehq/ocpp201messages/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/evcorehq/ocpp201messages/releases/tag/v1.0.0
