# Change Log

## [v0.0.13] - 27.12.2026
### Changed
* Migrated the linting configuration to golangci-lint v2
* Aligned the linting configuration Go version with the module toolchain

## [v0.0.12] - 21.12.2026
### Changed
* Bumped indirect dependencies to fix moderate Dependabot vulnerabilities:
  * `golang.org/x/net` v0.33.0 -> v0.65.0
  * `golang.org/x/sys` v0.28.0 -> v0.51.0

## [v0.0.11] - 21.12.2026
### Changed
* Added support of Go 1.27.5

## [v0.0.10] - 06.03.2025
### Changed
* Added support of lib-errors/lib-tinyerrors
* Added linter and fixed up all linter issues

## [v0.0.9] - 06.03.2025
### Changed
* Removed zap.Logger dependency - migrated to slog.Logger

## [v0.0.8] - 06.03.2025
### Changed
* Added support of Go 1.23
* Updated License
  * Copyright - new year 2025
  * MIT -> MIT NON-AI
  * Added License banner to *.go files
  * Added License of Bitnami Redis Helm Chart
  * Added License of DragonflyDB Helm Chart

## [v0.0.6, v0.0.7] - 17.04.2024
### Changed
* Bump golang version 1.19 -> 1.22
* Changed env variables name for supporting kubernetes naming standard:
  * REDIS_HOST -> REDIS_SERVICE_HOST
  * REDIS_PORT -> REDIS_SERVICE_PORT

## [v0.0.5] - 14.04.2024
### Added
* Added support of healthcheck flow, which required by [lib-healthcheck](https://github.com/crypto-bundle/bc-wallet-common-lib-healthcheck)

## [v0.0.4] - 09.05.2023
### Added
* Added Dragonfly helm-chart for local development. Chart cloned from [official Dragonfly repository](https://github.com/dragonflydb/dragonfly/tree/main/contrib/charts/dragonfly)
### Changed
* Changed content of license file - MIT license
* Changed go-namespace

## [v0.0.3] - 07.04.2023 18:49 MSK
### Changed
* Changed redis client config
  * Added supporting of _secret_ tags for lib-config
  * Small refactoring for using config interface implementation

## [v0.0.2] - 17.03.2023 16:35 MSK
### Changed
* Lib-redis moved to another repository - https://github.com/crypto-bundle/bc-wallet-common-lib-redis

## [v0.0.1] - 31.04.2022 20:42 MSK
### Added
* Connection config
* Connection wrapper with client option preparation flow