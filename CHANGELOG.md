# Changelog

## [0.1.4](https://github.com/pksorensen/pks-agent-pulse/compare/pulse-v0.1.3...pulse-v0.1.4) (2026-12-31)


### Bug Fixes

* **store:** read only the day files a report covers ([efe70b1](https://github.com/pksorensen/pks-agent-pulse/commit/efe70b13c4a07e37c68238cfc2c060d73ce936fb))

## [0.1.3](https://github.com/pksorensen/pks-agent-pulse/compare/pulse-v0.1.2...pulse-v0.1.3) (2026-12-30)


### Bug Fixes

* **probe:** check the address a connection is made to, and refuse more reserved ranges ([465687f](https://github.com/pksorensen/pks-agent-pulse/commit/465687fbba5506c42c23893248f61ed97ec9ed9a))

## [0.1.2](https://github.com/pksorensen/pks-agent-pulse/compare/pulse-v0.1.1...pulse-v0.1.2) (2026-08-29)


### Bug Fixes

* **release:** deploy production from the repo, not the registry ([eca3bfd](https://github.com/pksorensen/pks-agent-pulse/commit/eca3bfd122f5e83ea2ee257f86bece01be3e20ae))
* **release:** publish the image without a Docker daemon ([cfcacc4](https://github.com/pksorensen/pks-agent-pulse/commit/cfcacc4b298093f42f0c023e0a7cdd7a3a953d4c))

## [0.1.1](https://github.com/pksorensen/pks-agent-pulse/compare/pulse-v0.1.0...pulse-v0.1.1) (2026-08-29)


### Bug Fixes

* **release:** use federated registry login ([2a0dcf5](https://github.com/pksorensen/pks-agent-pulse/commit/2a0dcf58955723ecca11dbaae2e0bbe34a626e21))
* **report:** keep empty report lists as arrays ([65143ec](https://github.com/pksorensen/pks-agent-pulse/commit/65143ec5603e047d012ef6e6914244affd5ef8a2))

## [0.1.0](https://github.com/pksorensen/pks-agent-pulse/compare/pulse-v0.1.0...pulse-v0.1.0) (2026-08-17)


### Features

* **auth:** add Keycloak service access ([eb24ef6](https://github.com/pksorensen/pks-agent-pulse/commit/eb24ef6dc0d1e70ffa53e2b244cd1a41430ed143))
* launch owner-scoped Pulse measurements ([50ff2d7](https://github.com/pksorensen/pks-agent-pulse/commit/50ff2d73ddaf6ef3b70967fe32f91e80ce46d3c2))


### Bug Fixes

* **container:** support Coolify health checks ([47185e2](https://github.com/pksorensen/pks-agent-pulse/commit/47185e2c9541a4c333d1400c99c2e957b78bd318))
* **release:** allow idempotent docs publish ([a9068ff](https://github.com/pksorensen/pks-agent-pulse/commit/a9068ff8373c8c2b7cde96a56e7733aa6cdbddac))
* **release:** build OCI in Docker-enabled runner ([26284c7](https://github.com/pksorensen/pks-agent-pulse/commit/26284c7ce352d8428de7b7dda56d1a0228cc87a6))
* **release:** install ko without privileged paths ([7be2997](https://github.com/pksorensen/pks-agent-pulse/commit/7be2997cee73c7593b61738cf9048b1fceb57e31))
* **release:** publish OCI without Docker daemon ([6a233f5](https://github.com/pksorensen/pks-agent-pulse/commit/6a233f52b2df9ffc7e24bb9e08e50c30a69ca0b6))
* **release:** support explicit first version ([13ee4ff](https://github.com/pksorensen/pks-agent-pulse/commit/13ee4fff0a544698d8c8defa5e1421024679c962))


### Miscellaneous Chores

* cut first release as 0.1.0 ([ea99fa4](https://github.com/pksorensen/pks-agent-pulse/commit/ea99fa42ecdc60a07e9ac20d54439ef498343a85))

## 0.1.0 (2026-08-17)


### Features

* launch owner-scoped Pulse measurements ([50ff2d7](https://github.com/pksorensen/pks-agent-pulse/commit/50ff2d73ddaf6ef3b70967fe32f91e80ce46d3c2))


### Miscellaneous Chores

* cut first release as 0.1.0 ([ea99fa4](https://github.com/pksorensen/pks-agent-pulse/commit/ea99fa42ecdc60a07e9ac20d54439ef498343a85))
