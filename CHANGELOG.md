# [0.4.0](https://github.com/badrick/clonecmdr/compare/v0.3.0...v0.4.0) (2026-12-21)


### Bug Fixes

* **presenter:** allow --max-delete 0 ([a5089a5](https://github.com/badrick/clonecmdr/commit/a5089a569b1eff52565d29119a19e6a55cfcef42))
* **presenter:** reject flag values starting with a dash ([1370ad7](https://github.com/badrick/clonecmdr/commit/1370ad73fa95f933fd79007b49f90d845575134b))
* **ui:** relayout pair form when badge rows wrap ([8b7f835](https://github.com/badrick/clonecmdr/commit/8b7f835776c95fdfa712e4a7d8e871f49945b45d))


### Features

* **linux:** install desktop entry and notify when window closes ([7813c84](https://github.com/badrick/clonecmdr/commit/7813c845fdd2bea45439dcf8cf53b48bda5fd5d7))
* **presenter:** add rclone flag catalog with typed value validation ([96b053b](https://github.com/badrick/clonecmdr/commit/96b053b83dcb7311ca22cfcdc36c6169fed49db3))
* **settings:** add ui scale setting ([9d90ad0](https://github.com/badrick/clonecmdr/commit/9d90ad0a6783a6611c149e2d6f5ab68510a6b2f5))
* **ui:** pick rclone flags from a catalog and show them as removable badges ([f7c8a06](https://github.com/badrick/clonecmdr/commit/f7c8a06e1012be2a1ae610302dabb2db69dac672))
* **ui:** show include/exclude patterns as removable badges ([17e9426](https://github.com/badrick/clonecmdr/commit/17e942676b655c8a0f7bdab38b0b307d8dd45903))
* **ui:** show the flag picker as a table ([32b99d2](https://github.com/badrick/clonecmdr/commit/32b99d27c9fac0cc6a7e512a2eff0bb5e753539c))

# [0.3.0](https://github.com/badrick/clonecmdr/compare/v0.2.0...v0.3.0) (2026-12-11)


### Bug Fixes

* **ipc:** call OnClosed handler if the connection closed before registration ([33274bd](https://github.com/badrick/clonecmdr/commit/33274bd943876a03f96b00ad00eb49b05dd6d30b))
* **ipc:** send initial state before any other message to a new UI ([65d8797](https://github.com/badrick/clonecmdr/commit/65d8797bc26b2a68eb6d7261efbac352b5438892))


### Features

* **ipc:** add service/UI protocol with server and client ([4e7ae6d](https://github.com/badrick/clonecmdr/commit/4e7ae6d4e6649a81d532cba0e87ef75390572175))
* **service:** run startup update check in the tray service ([74170b2](https://github.com/badrick/clonecmdr/commit/74170b2fe6493c8fd61d775e128ec731e55e3d2d))
* split into tray service process and on-demand UI process ([249039b](https://github.com/badrick/clonecmdr/commit/249039b4e5a95e4cfa62e156e805408a69899b74))
* **ui:** rename Quit to Shut down to distinguish it from closing the window ([9d4c019](https://github.com/badrick/clonecmdr/commit/9d4c0197e89a96678d832b15b03d79422a024e35))


### Performance Improvements

* **ui:** fix per-run memory leak by replacing TextGrid with a line list and reusing one output tab per pair ([2d918d1](https://github.com/badrick/clonecmdr/commit/2d918d134bcc0435bd9a91316eb1b31612c06cb0))

# [0.2.0](https://github.com/badrick/clonecmdr/compare/v0.1.0...v0.2.0) (2026-12-11)


### Bug Fixes

* **ui:** center empty-state label instead of overlaying the table header ([4325533](https://github.com/badrick/clonecmdr/commit/4325533de4e186eabd396e41cca9e0a52c0e8a30))
* **update:** restart-specific confirm wording and manual check status ([e119c98](https://github.com/badrick/clonecmdr/commit/e119c98b15c1140ce778ed5852c0bd799460348e))


### Features

* **model:** add github release updater and update-check setting ([93c5b70](https://github.com/badrick/clonecmdr/commit/93c5b705e6491f4ba0c382538beea219a4019430))
* **presenter:** check for updates and restart after install ([4b7b450](https://github.com/badrick/clonecmdr/commit/4b7b450a5e5208a5b55b9e025c7ae08df5ef93ee))
* **ui:** add update dialog and update settings ([1d9a937](https://github.com/badrick/clonecmdr/commit/1d9a937f3794bdf17b00d268d16995588ea562b8))

# [0.1.0](https://github.com/badrick/clonecmdr/compare/v0.0.0...v0.1.0) (2026-12-11)


### Bug Fixes

* **docker:** add wayland and xkbcommon dev headers for glfw v3.4 linux build ([cd983da](https://github.com/badrick/clonecmdr/commit/cd983da70d42ac47f2b74f91a29ad71317bcd486))


### Features

* implement initial clonecmdr GUI ([7f18b06](https://github.com/badrick/clonecmdr/commit/7f18b065128010828d9b91ba3b0014f853f420d1))
