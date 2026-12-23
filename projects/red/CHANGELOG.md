# Changelog

## [3.4.2](https://github.com/davidaparicio/microsvcs/compare/red/3.4.1...red/3.4.2) (2026-12-23)


### Bug Fixes

* **build:** unblock image publishing ([0709a62](https://github.com/davidaparicio/microsvcs/commit/0709a629f695a84eb57b604ef5966aed795bf02d))
* red production crash, git-sync probes and skipped image builds ([65ed142](https://github.com/davidaparicio/microsvcs/commit/65ed1426e0923000538fdd3212ea277d6b053879))
* **red:** start without the git-sync sidecar ([453091c](https://github.com/davidaparicio/microsvcs/commit/453091c68be19ca63133e06c8c682924f2b38cce)), closes [#347](https://github.com/davidaparicio/microsvcs/issues/347)

## [3.4.1](https://github.com/davidaparicio/microsvcs/compare/red/3.4.0...red/3.4.1) (2026-02-17)


### Bug Fixes

* **red:** remove animations ([#139](https://github.com/davidaparicio/microsvcs/issues/139)) ([e1c0f76](https://github.com/davidaparicio/microsvcs/commit/e1c0f766dc77ff51a1b1da33024d6fd43e632ce1))

## [3.4.0](https://github.com/davidaparicio/microsvcs/compare/red/3.3.0...red/3.4.0) (2026-01-30)


### Features

* **red:** add rendering speed KPI to web interface and /metrics endpoint ([#101](https://github.com/davidaparicio/microsvcs/issues/101)) ([a73fd57](https://github.com/davidaparicio/microsvcs/commit/a73fd57bd7d9b645c630ffc8687f2a39c591d3b6))


### Bug Fixes

* **color:** make quay.io image ([#99](https://github.com/davidaparicio/microsvcs/issues/99)) ([2cce2c2](https://github.com/davidaparicio/microsvcs/commit/2cce2c2eb6062a2f3e5c30483640bb8c7987178e))

## [3.3.0](https://github.com/davidaparicio/microsvcs/compare/red/3.2.0...red/3.3.0) (2026-01-29)


### Features

* add test coverage reporting to CI and Makefiles ([#68](https://github.com/davidaparicio/microsvcs/issues/68)) ([cb4c7dd](https://github.com/davidaparicio/microsvcs/commit/cb4c7dd2007a4cc346e88356f44dbb90278cf825))
* **red:** use git-sync ff sidecar ([#62](https://github.com/davidaparicio/microsvcs/issues/62)) ([7bc03d0](https://github.com/davidaparicio/microsvcs/commit/7bc03d0f75d257a2a349aa4b2a7ba83b886aa3f5))


### Bug Fixes

* handle feature flag initialization and evaluation errors ([#85](https://github.com/davidaparicio/microsvcs/issues/85)) ([86a5d27](https://github.com/davidaparicio/microsvcs/commit/86a5d271a3731624eaeb735832008e7a63bc17a2))

## [3.2.0](https://github.com/davidaparicio/microsvcs/compare/red/3.1.0...red/3.2.0) (2026-01-29)


### Features

* **color:** basic nominal distribution ([#56](https://github.com/davidaparicio/microsvcs/issues/56)) ([994fc51](https://github.com/davidaparicio/microsvcs/commit/994fc51c45c6b2c5837f314759346cdff2ae4aa6))

## [3.1.0](https://github.com/davidaparicio/microsvcs/compare/red/3.0.1...red/3.1.0) (2026-01-29)


### Features

* **color:** 90-10 rule ([#52](https://github.com/davidaparicio/microsvcs/issues/52)) ([5d41f5a](https://github.com/davidaparicio/microsvcs/commit/5d41f5acf5b92c07f07d702e86861bec52d491f4))

## [3.0.1](https://github.com/davidaparicio/microsvcs/compare/red/3.0.0...red/3.0.1) (2026-01-28)


### Bug Fixes

* **red:** add the buggy version ([#47](https://github.com/davidaparicio/microsvcs/issues/47)) ([73706d9](https://github.com/davidaparicio/microsvcs/commit/73706d9d1ef2c2de6a1f500c70428006336c8c15))

## [3.0.0](https://github.com/davidaparicio/microsvcs/compare/red/2.6.1...red/3.0.0) (2026-01-28)


### ⚠ BREAKING CHANGES

* 4 new color projects

### Features

* 4 new color projects ([79d899b](https://github.com/davidaparicio/microsvcs/commit/79d899bd094ea7b1067eb2748f1c6184a9dbcd51))
* **color:** FF update ([ed84bdb](https://github.com/davidaparicio/microsvcs/commit/ed84bdb2764322a3ebaf81c0e834cebe2b7f72ee))
* **color:** healthz endpoint ([#21](https://github.com/davidaparicio/microsvcs/issues/21)) ([7574c27](https://github.com/davidaparicio/microsvcs/commit/7574c27147c4e65e90bc09ea82a249078cbb748f))
* **color:** new distribution ([#37](https://github.com/davidaparicio/microsvcs/issues/37)) ([8bf4420](https://github.com/davidaparicio/microsvcs/commit/8bf442045826c7a7743bd7756e2f60119ff59cda))
* **color:** print version and commit hash ([#10](https://github.com/davidaparicio/microsvcs/issues/10)) ([4fc0311](https://github.com/davidaparicio/microsvcs/commit/4fc031159525e6d2003c265cd34b7aa6998b205b))
* **color:** update percentage distribution ([1f8ad7b](https://github.com/davidaparicio/microsvcs/commit/1f8ad7b2a5244806628bf204589215b27bb5c490))
* **color:** version endpoint ([#19](https://github.com/davidaparicio/microsvcs/issues/19)) ([a324e2c](https://github.com/davidaparicio/microsvcs/commit/a324e2cb0926b2f2df59eb6d048cc4ab81469b44))


### Bug Fixes

* **color:** 80-20 rule ([#16](https://github.com/davidaparicio/microsvcs/issues/16)) ([5135ed0](https://github.com/davidaparicio/microsvcs/commit/5135ed09d36069b2459e5a0b60a5eff88b55f9f4))
* **color:** 80|20 color distribution updated ([#43](https://github.com/davidaparicio/microsvcs/issues/43)) ([8ddbd45](https://github.com/davidaparicio/microsvcs/commit/8ddbd4588558f8f9ba965cf2dedba6656d283df7))
* **color:** adjust default percentage splits for colors to 90/10 ([efd6428](https://github.com/davidaparicio/microsvcs/commit/efd64280411ba1f7cfe3f6a9e7e7ae03b5026d2e))
* **colors:** adjust color 80|20 rule ([#33](https://github.com/davidaparicio/microsvcs/issues/33)) ([3b91c52](https://github.com/davidaparicio/microsvcs/commit/3b91c528280b6e5c87cf8f16799c40d843a46c9c))
* **color:** update image names ([1e4fcc2](https://github.com/davidaparicio/microsvcs/commit/1e4fcc249aaf50dd6423729cc001005ccb2d98d3))
* **red:** new theme ([4672883](https://github.com/davidaparicio/microsvcs/commit/4672883e6f8f3a814a7cbd0e175c222ee9a931ce))
* **red:** to the "standard" color code ([598f8cc](https://github.com/davidaparicio/microsvcs/commit/598f8cc2748ebc98309a10e7e3c5dd4b1e910ef8))

## [2.6.1](https://github.com/davidaparicio/microsvcs/compare/red/2.6.0...red/2.6.1) (2026-01-28)


### Bug Fixes

* **red:** to the "standard" color code ([34a55e0](https://github.com/davidaparicio/microsvcs/commit/34a55e0baf3b9832a4cb762f0cff7eb2faaeccd2))

## [2.6.0](https://github.com/davidaparicio/microsvcs/compare/red/2.5.2...red/2.6.0) (2026-01-28)


### Features

* **color:** new distribution ([#37](https://github.com/davidaparicio/microsvcs/issues/37)) ([8bf4420](https://github.com/davidaparicio/microsvcs/commit/8bf442045826c7a7743bd7756e2f60119ff59cda))

## [2.5.2](https://github.com/davidaparicio/microsvcs/compare/red/2.5.1...red/2.5.2) (2026-01-27)


### Bug Fixes

* **colors:** adjust color 80|20 rule ([#33](https://github.com/davidaparicio/microsvcs/issues/33)) ([3b91c52](https://github.com/davidaparicio/microsvcs/commit/3b91c528280b6e5c87cf8f16799c40d843a46c9c))

## [2.5.1](https://github.com/davidaparicio/microsvcs/compare/red/2.5.0...red/2.5.1) (2026-01-27)


### Bug Fixes

* **color:** adjust default percentage splits for colors to 90/10 ([efd6428](https://github.com/davidaparicio/microsvcs/commit/efd64280411ba1f7cfe3f6a9e7e7ae03b5026d2e))

## [2.5.0](https://github.com/davidaparicio/microsvcs/compare/red/2.4.0...red/2.5.0) (2026-01-21)


### Features

* **color:** healthz endpoint ([#21](https://github.com/davidaparicio/microsvcs/issues/21)) ([7574c27](https://github.com/davidaparicio/microsvcs/commit/7574c27147c4e65e90bc09ea82a249078cbb748f))

## [2.4.0](https://github.com/davidaparicio/microsvcs/compare/red/2.3.1...red/2.4.0) (2026-01-20)


### Features

* **color:** version endpoint ([#19](https://github.com/davidaparicio/microsvcs/issues/19)) ([a324e2c](https://github.com/davidaparicio/microsvcs/commit/a324e2cb0926b2f2df59eb6d048cc4ab81469b44))

## [2.3.1](https://github.com/davidaparicio/microsvcs/compare/red/2.3.0...red/2.3.1) (2026-01-20)


### Bug Fixes

* **color:** 80-20 rule ([#16](https://github.com/davidaparicio/microsvcs/issues/16)) ([5135ed0](https://github.com/davidaparicio/microsvcs/commit/5135ed09d36069b2459e5a0b60a5eff88b55f9f4))

## [2.3.0](https://github.com/davidaparicio/microsvcs/compare/red/2.2.0...red/2.3.0) (2026-01-20)


### Features

* **color:** print version and commit hash ([#10](https://github.com/davidaparicio/microsvcs/issues/10)) ([4fc0311](https://github.com/davidaparicio/microsvcs/commit/4fc031159525e6d2003c265cd34b7aa6998b205b))

## [2.2.0](https://github.com/davidaparicio/microsvcs/compare/red-v2.1.2...red/2.2.0) (2026-01-20)


### Features

* **color:** FF update ([ed84bdb](https://github.com/davidaparicio/microsvcs/commit/ed84bdb2764322a3ebaf81c0e834cebe2b7f72ee))

## [2.1.2](https://github.com/davidaparicio/microsvcs/compare/red-v2.1.1...red-v2.1.2) (2026-01-15)


### Bug Fixes

* **red:** new theme ([4672883](https://github.com/davidaparicio/microsvcs/commit/4672883e6f8f3a814a7cbd0e175c222ee9a931ce))

## [2.1.1](https://github.com/davidaparicio/microsvcs/compare/red-v2.1.0...red-v2.1.1) (2026-01-15)


### Bug Fixes

* **color:** update image names ([1e4fcc2](https://github.com/davidaparicio/microsvcs/commit/1e4fcc249aaf50dd6423729cc001005ccb2d98d3))

## [2.1.0](https://github.com/davidaparicio/microsvcs/compare/red-v2.0.0...red-v2.1.0) (2026-01-15)


### Features

* **color:** update percentage distribution ([1f8ad7b](https://github.com/davidaparicio/microsvcs/commit/1f8ad7b2a5244806628bf204589215b27bb5c490))

## [2.0.0](https://github.com/davidaparicio/microsvcs/compare/red-v1.0.0...red-v2.0.0) (2026-01-15)


### ⚠ BREAKING CHANGES

* 4 new color projects

### Features

* 4 new color projects ([79d899b](https://github.com/davidaparicio/microsvcs/commit/79d899bd094ea7b1067eb2748f1c6184a9dbcd51))
