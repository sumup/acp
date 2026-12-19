# Changelog

## [0.2.0](https://github.com/sumup/acp/compare/v0.1.0...v0.2.0) (2026-12-19)


### ⚠ BREAKING CHANGES

* Replace discount and extension imports with github.com/sumup/acp/acpdiscount and github.com/sumup/acp/acpextension and update package qualifiers.

### Features

* improve testing setup ([1084063](https://github.com/sumup/acp/commit/1084063291c85c337c4259b94617fd232b5f017c))
* support ACP checkout previews and feed update IDs ([#7](https://github.com/sumup/acp/issues/7)) ([f2b5950](https://github.com/sumup/acp/commit/f2b595091ca3dde531ccb5a1918acf31b27246d4))


### Bug Fixes

* release config ([608bc89](https://github.com/sumup/acp/commit/608bc89a69d0caf51aaf2533f8e05c2563ab5dc0))


### Code Refactoring

* prefix discount and extension packages with acp ([#8](https://github.com/sumup/acp/issues/8)) ([8314a08](https://github.com/sumup/acp/commit/8314a08fc77f47e72b369b8b2fda21f31432afc7))

## [0.1.0](https://github.com/sumup/acp/compare/v0.0.1...v0.1.0) (2026-08-15)


### Features

* 2025-12-11 version of ACP ([647c431](https://github.com/sumup/acp/commit/647c4313d4c673c1836257ff19a09a51d72ef416))
* add support for 3DS ([7891ecf](https://github.com/sumup/acp/commit/7891ecf5aa9aa50fc056151a0a7bee9693a7c2a0))
* allow passing internal errors on Error ([0c3c215](https://github.com/sumup/acp/commit/0c3c2158178c54a006de2766b6f41959e7d95f69))
* cancel session requests ([81eb074](https://github.com/sumup/acp/commit/81eb0741e553adfb77e4265574e6e79688da59b6))
* docs ([2327a22](https://github.com/sumup/acp/commit/2327a2241640f9158081e49cd13f610c6df8a770))
* don't panic in GetWebhookSender ([531ec63](https://github.com/sumup/acp/commit/531ec63130b474de4000006909837cf01f6bfccc))
* **examples:** feed export ([0be59ee](https://github.com/sumup/acp/commit/0be59eec638c5e476dcf9bad32cabb1f9b84c563))
* **examples:** webhooks for checkouts ([e3b7f41](https://github.com/sumup/acp/commit/e3b7f412d7daa3df79e6dfe05813d77c19f1ed71))
* **feed:** feed readers, refactor ([5788395](https://github.com/sumup/acp/commit/57883959ee0440e76389bcf032eae7f034347104))
* **feed:** improv go.doc ([f334288](https://github.com/sumup/acp/commit/f334288f778ce9188e783403387991bcaf0cf5a6))
* **feed:** improve docs ([8bf3210](https://github.com/sumup/acp/commit/8bf321035a015add5bf275c86637aeeee87e59f9))
* further cleanup and improvements ([a7b5525](https://github.com/sumup/acp/commit/a7b55255e18ce3e1b45ce89d6653947378b8ca82))
* further improve webhooks api ([2bf1123](https://github.com/sumup/acp/commit/2bf112303f670753fa46e1ac26c7ce9cf652e058))
* further typing improvements ([d71a15e](https://github.com/sumup/acp/commit/d71a15e4113378e261f8702eac68a9d586c28de4))
* improve webhooks api ([dd7392c](https://github.com/sumup/acp/commit/dd7392cd1d2c6fc94d15c0d4ddc54aceaaf82893))
* init ([52f3108](https://github.com/sumup/acp/commit/52f3108ab33894a1a04f4f89e4da12199163d1d0))
* major refactor ([b78766b](https://github.com/sumup/acp/commit/b78766beeae3992f1b61358fd3345853aee30e1e))
* package for handling ACP product feeds ([bd20bc9](https://github.com/sumup/acp/commit/bd20bc9b1197c139e9755f5de89ded2b4badc53b))
* release process ([4566714](https://github.com/sumup/acp/commit/45667141eed1aecf32a265cff8d85c07565e9750))
* request context propagation ([2f5d8c4](https://github.com/sumup/acp/commit/2f5d8c4724d2621b917ff3558865a6c4fe9db45e))
* simplify typing for checkouts ([72dc5a2](https://github.com/sumup/acp/commit/72dc5a2b660eb286e9f2c96979050d601a05050d))
* supported_payment_methods ([8718d2c](https://github.com/sumup/acp/commit/8718d2c2c0d368ba29d1e8901baf9e0a66887e88))
* update based on latest specs ([98ac828](https://github.com/sumup/acp/commit/98ac828bfbcc9cc4cb7f4c1eca037698438a3895))
* update to acp 2026-01-30 ([b0d6ee3](https://github.com/sumup/acp/commit/b0d6ee32a37323b2ddb971a15be76aacb18ffef3))
* update to latest specs ([b4abd9c](https://github.com/sumup/acp/commit/b4abd9c733773e10f16e872b33ef5eb3d252fee3))
* webhooks support ([1d6a597](https://github.com/sumup/acp/commit/1d6a597b3b9c74cf8bb1e096326530d3d61a2235))


### Bug Fixes

* bump version to 2026-01-16 ([318fab1](https://github.com/sumup/acp/commit/318fab17f18d579f6f99d6f5ca34246fc76df3ec))
* cancel checkout empty body ([fa19eb7](https://github.com/sumup/acp/commit/fa19eb70017c8d504538f64d1049c0794f556787))
* doc comments ([b089339](https://github.com/sumup/acp/commit/b089339f5e5b2ae6b3c2c7a0ae2ac27befe745bb))
* **docs:** readme package name ([04594ba](https://github.com/sumup/acp/commit/04594baf3cf347b6c58293851d903ca72d2cdf75))
