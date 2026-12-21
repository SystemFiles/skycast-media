# Changelog

## [0.2.0](https://github.com/SystemFiles/skycast-media/compare/v0.1.1...v0.2.0) (2026-12-21)


### Features

* **plex:** schedule on Intel GPU worker for VAAPI transcoding ([#71](https://github.com/SystemFiles/skycast-media/issues/71)) ([17e30d8](https://github.com/SystemFiles/skycast-media/commit/17e30d89020d0e2906861acee316d7d07208a5ad))


### Bug Fixes

* **deploy:** use LinuxServer stable images ([#66](https://github.com/SystemFiles/skycast-media/issues/66)) ([81df135](https://github.com/SystemFiles/skycast-media/commit/81df135c862ee1e1517dbb2115902d318c0abee3))
* **plex:** disable HTTPRoute request timeout for long media streams ([#67](https://github.com/SystemFiles/skycast-media/issues/67)) ([94467fc](https://github.com/SystemFiles/skycast-media/commit/94467fc957cd5e64026e25f0a2d0fb9e81ea8ee4))
* **plex:** include VLAN 35 IPv6 subnet in LAN networks ([#68](https://github.com/SystemFiles/skycast-media/issues/68)) ([72eccab](https://github.com/SystemFiles/skycast-media/commit/72eccab883ce0b9fefe7972053c7facf122780ad))
* **plex:** lower memory request to 1Gi and update ADR-0005 ([#58](https://github.com/SystemFiles/skycast-media/issues/58)) ([76e0d2d](https://github.com/SystemFiles/skycast-media/commit/76e0d2db281871393592a46ec80b2be005d225a4))
* **plex:** raise remote bandwidth cap for 155 Mbps upload ([#70](https://github.com/SystemFiles/skycast-media/issues/70)) ([f3abc06](https://github.com/SystemFiles/skycast-media/commit/f3abc06478a9af84ec2772ae979410358e2c2d3c))

## [0.1.1](https://github.com/SystemFiles/skycast-media/compare/v0.1.0...v0.1.1) (2026-12-11)


### Bug Fixes

* **sabnzbd:** allow the web UI from the home gateway ([#55](https://github.com/SystemFiles/skycast-media/issues/55)) ([576710b](https://github.com/SystemFiles/skycast-media/commit/576710bf1a947d3763880d9e7130c276a3326431))

## [0.1.0](https://github.com/SystemFiles/skycast-media/compare/v0.0.0...v0.1.0) (2026-12-11)


### Features

* **plex:** fixed resources and RAM-backed transcode dir ([#49](https://github.com/SystemFiles/skycast-media/issues/49)) ([ada1155](https://github.com/SystemFiles/skycast-media/commit/ada11558e23c72c5d0e1559e6a7aa3b5d708c74b))
* **recyclarr:** sync Easy Stream 1080p profile and its custom formats ([#50](https://github.com/SystemFiles/skycast-media/issues/50)) ([8c412bb](https://github.com/SystemFiles/skycast-media/commit/8c412bb8efaba7d56c6c1d56bc59ee942952faa8))
* **sabnzbd:** raise memory to 8Gi for article caching ([#47](https://github.com/SystemFiles/skycast-media/issues/47)) ([cd0b5fa](https://github.com/SystemFiles/skycast-media/commit/cd0b5fa50d60c3c61e055bae673c842368e17899))


### Bug Fixes

* **plex:** drop Plex CPU request ([#53](https://github.com/SystemFiles/skycast-media/issues/53)) ([177556d](https://github.com/SystemFiles/skycast-media/commit/177556d156bc5e106ddc49ebc96f6ee23db90bbe))
* **recyclarr:** drop stale 'Size: over 55 GB' from Sonarr WEB-1080p except list ([#51](https://github.com/SystemFiles/skycast-media/issues/51)) ([5a0c00b](https://github.com/SystemFiles/skycast-media/commit/5a0c00be47116c33bd6b295a35add555e1e72b98))

## 0.0.0 (2026-12-03)


### Features

* **decluttarr:** deploy decluttarr in test mode ([#42](https://github.com/SystemFiles/skycast-media/issues/42)) ([e66236e](https://github.com/SystemFiles/skycast-media/commit/e66236efa92e2b11151bf8b05a90000745589fbf))
* deploy the media stack, and run it on a local kind cluster ([#11](https://github.com/SystemFiles/skycast-media/issues/11)) ([125fd95](https://github.com/SystemFiles/skycast-media/commit/125fd95ffbbd957396195077a5e15d63bb952332))
* **deploy:** add the oauth2-proxy Keycloak client secret ([#9](https://github.com/SystemFiles/skycast-media/issues/9)) ([c4d4e73](https://github.com/SystemFiles/skycast-media/commit/c4d4e7378d6837d13d7284182b5bc6ebd8019a78)), closes [#2](https://github.com/SystemFiles/skycast-media/issues/2)
* **deploy:** put plex on the public gateway and the admin apps behind oauth2-proxy ([#19](https://github.com/SystemFiles/skycast-media/issues/19)) ([2bd55d5](https://github.com/SystemFiles/skycast-media/commit/2bd55d5b95d880842c98481f7d84a239c73f689a))
* **deploy:** put seerr on the public gateway ([#33](https://github.com/SystemFiles/skycast-media/issues/33)) ([8ad2d26](https://github.com/SystemFiles/skycast-media/commit/8ad2d2612a505de747a9d7b347bdced7aab754bb))
* **plex:** create the data folder layout from an init container ([#31](https://github.com/SystemFiles/skycast-media/issues/31)) ([458f31d](https://github.com/SystemFiles/skycast-media/commit/458f31dc577224a5ce1a1d6c1d16e276dfb3ea09))
* **plex:** seed settings and claim the server on a fresh volume ([#14](https://github.com/SystemFiles/skycast-media/issues/14)) ([0e3ae4d](https://github.com/SystemFiles/skycast-media/commit/0e3ae4d59db1ff17e26522634cabdefa2d928277))


### Bug Fixes

* **plex:** reclaim when plex.tv rejects the saved token, and fail when it rejects the account token ([#28](https://github.com/SystemFiles/skycast-media/issues/28)) ([62051dc](https://github.com/SystemFiles/skycast-media/commit/62051dcf40f1fc767e380ba4c29d4922358479ae))
* **plex:** restart plex when it stops answering, so a fresh claim comes up ([#17](https://github.com/SystemFiles/skycast-media/issues/17)) ([b94cd61](https://github.com/SystemFiles/skycast-media/commit/b94cd61e415fe00d0b6b771362dc7c8239f64847))
* **plex:** seal a new plex.tv account token ([#27](https://github.com/SystemFiles/skycast-media/issues/27)) ([dcdf4bb](https://github.com/SystemFiles/skycast-media/commit/dcdf4bb7ce93d9b37e23f764f713ad48c6440531))
* **recyclarr:** drop stale config file entry from kustomization ([#45](https://github.com/SystemFiles/skycast-media/issues/45)) ([f8a8a89](https://github.com/SystemFiles/skycast-media/commit/f8a8a89a9ad5f02364ee2f538641fb4a832fd3dc))
* **recyclarr:** keep sonarr's release size cap score ([#39](https://github.com/SystemFiles/skycast-media/issues/39)) ([4a5acb1](https://github.com/SystemFiles/skycast-media/commit/4a5acb13d13f1b508b9c2122d147874fca0fea2b))
* **sabnzbd:** give the readiness probe a 5 s timeout and 6 failures ([#38](https://github.com/SystemFiles/skycast-media/issues/38)) ([9e55373](https://github.com/SystemFiles/skycast-media/commit/9e553737c8723bcc3378d655dd5188479399c30c))
* **sabnzbd:** keep incomplete downloads on a local volume ([#37](https://github.com/SystemFiles/skycast-media/issues/37)) ([1ce03f5](https://github.com/SystemFiles/skycast-media/commit/1ce03f5e2c364a4141907f531685a9be08c118f6))
