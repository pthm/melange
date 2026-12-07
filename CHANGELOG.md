# Changelog

## [0.11.1](https://github.com/pthm/melange/compare/v0.11.0...v0.11.1) (2026-12-04)


### Bug Fixes

* **sqlgen:** list users a nested exclusion re-includes beside the wildcard ([65f623f](https://github.com/pthm/melange/commit/65f623f46de007adc9bce2ca02cb6e66a4a4a4b3))
* **sqlgen:** list users a nested exclusion re-includes beside the wildcard ([fce76aa](https://github.com/pthm/melange/commit/fce76aa2b51f7d49f5a695c26aeb87a8397c51f3))


### Performance

* **sqlgen:** match the self-referential userset walk frontier as an array ([e2824b1](https://github.com/pthm/melange/commit/e2824b1d6ed5b9fd57fbcd1f4b993b72b50b2869))
* **sqlgen:** match the self-referential userset walk frontier as an array ([6113fcd](https://github.com/pthm/melange/commit/6113fcd2197720337354db8484f655781d74f25e))

## [0.11.0](https://github.com/pthm/melange/compare/v0.10.3...v0.11.0) (2026-11-09)


### Features

* add melange functions and a Studio SQL API page ([83be4d5](https://github.com/pthm/melange/commit/83be4d532c1485949fbfa6a32cca6f20030a6163))
* **cli:** configure the exposed SQL API in melange.yaml and flags ([4af43e2](https://github.com/pthm/melange/commit/4af43e2aa00e7e855df8dbeed73df27349c59fc7))
* **clientgen:** check a generated client against config and database ([b97d191](https://github.com/pthm/melange/commit/b97d191e5bd51cc83201c5cf43dab27c8d46d9b6))
* **clientgen:** follow the exposure and emit exact accessible function names ([6ad7c01](https://github.com/pthm/melange/commit/6ad7c01d52b30c7d3951167ec34e1e549ffddc30))
* generate explain and expand on demand when they are not installed ([babab8c](https://github.com/pthm/melange/commit/babab8c1b4968560aadf6a433589963b52a5ec65))
* map not-exposed errors and skip unexposed relations in tools ([ed39873](https://github.com/pthm/melange/commit/ed398739097e610bb286eba76f0e4ad91e0775c5))
* **migrator:** predict what an unforced migrate would do ([ee149be](https://github.com/pthm/melange/commit/ee149be2b635019a9be8b033bade3135a770be1f))
* **migrator:** record the exposure, refuse unsafe drops and follow it in doctor and status ([7aa518b](https://github.com/pthm/melange/commit/7aa518bf7ecd8c06a351db06971b916a0899661d))
* **schema:** accept parent relation cycles across types ([638df87](https://github.com/pthm/melange/commit/638df8761564ec3ed9b4d0ed7d5621bda04c9678))
* **sqlgen:** fold accessiblesk_* into accessible_* and add accessible_objects ([83f89ed](https://github.com/pthm/melange/commit/83f89ed74642c905e9e048b43a70397ef8bb0359))
* **sqlgen:** generate inlinable accessible_* functions for list_objects ([7d765a2](https://github.com/pthm/melange/commit/7d765a27ea41d682ec6f0dcb4e7a0d3306c820b9))
* **sqlgen:** generate only the exposed SQL API and what it depends on ([25bfe00](https://github.com/pthm/melange/commit/25bfe006e812a1424daee75b54a62292c62428a6))
* **sqlgen:** generate parent-key accessible functions ([cc71ac8](https://github.com/pthm/melange/commit/cc71ac85854e208f8f7c7d2ca970df2802c17be0))
* **studio:** lead the SQL API page with calls and ease reading ([b196c77](https://github.com/pthm/melange/commit/b196c77ad8973d3b7977f685ba8c2749d8d8c9ce))


### Bug Fixes

* **checker:** see contextual tuples on a session reused after plain calls ([c0fd9db](https://github.com/pthm/melange/commit/c0fd9db4943f4f42dcd8536016c158ca15b0979a))
* **doctor:** suggest a migrate command that fixes the database ([08f89f0](https://github.com/pthm/melange/commit/08f89f09b8cce451cea8609231f535c46d079ecd))
* **doctor:** suggest a per-call expand leaf cap, not a session setting ([3618e69](https://github.com/pthm/melange/commit/3618e693fb8ddc892e5b0513cecf87b6d5591ae4))
* **migrator:** refuse exposure changes on unrecorded migrations ([bae1fa5](https://github.com/pthm/melange/commit/bae1fa5cb08a92d6f06fa92605574d6221a35214))
* **sqlapi:** tell an unreadable recorded model from a missing one ([97e0a07](https://github.com/pthm/melange/commit/97e0a07ec21b7eda362feddbf9b324f43fd17c08))
* **sqlgen:** check userset subjects against constrained grants ([309070c](https://github.com/pthm/melange/commit/309070c9eed55a87c04c5652a259883f6ccccb4d))
* **sqlgen:** count check resolution steps like OpenFGA and allow 25 hops ([d24b560](https://github.com/pthm/melange/commit/d24b5603b3ca44ab4efbf25346a90ed7e3dd86c0))
* **sqlgen:** count the last userset or cross-type step in list depth ([7f210ed](https://github.com/pthm/melange/commit/7f210edfec3cc976517939cfe12b80dafd72a829))
* **sqlgen:** raise M2002 for deep nested groups instead of truncating lists ([975569b](https://github.com/pthm/melange/commit/975569b8822850fd91d5342b96ae052b8e796469))
* **sqlgen:** reference only the parent types of intersection TTU parts ([5666ff9](https://github.com/pthm/melange/commit/5666ff9104a09f24e98659659fde5d254ae42ccf))
* **sqlgen:** resolve the linking types of excluded intersection parts ([ea43c40](https://github.com/pthm/melange/commit/ea43c40208e38385bba93603e2eeb35ea15e9a94))
* **sqlgen:** stop userset-filter list_subjects recursing forever on parent cycles ([7e09fd0](https://github.com/pthm/melange/commit/7e09fd0bb663d68bc61f2b796f1d77957ea6cbc8))


### Performance

* call check functions directly and make Studio easier to read ([925e7d6](https://github.com/pthm/melange/commit/925e7d6aa6e0606de2c1f9e840cef7889fd0d863))
* **sqlgen:** anchor intersection list_subjects without the pool ([b6457a0](https://github.com/pthm/melange/commit/b6457a0aa9b2ea136b73074e9b8c362c50c050da))
* **sqlgen:** bound the userset-filter checked fallback to reachable grants ([da9caba](https://github.com/pthm/melange/commit/da9caba2f33843fcb10a99d18cd8e7ff6b7c91db))
* **sqlgen:** call specialized check functions directly ([54ec6ba](https://github.com/pthm/melange/commit/54ec6ba4dd281f750f4b366421cc8905de8481ad))
* **sqlgen:** fold userset arms of composed lists at plan time ([95b965b](https://github.com/pthm/melange/commit/95b965b1df66529277506a18d0de7630fc6cfd4c))
* **sqlgen:** keep list_objects plans cached for plain subjects ([43f4da7](https://github.com/pthm/melange/commit/43f4da70b5c3646e3b75ca2b4ebb30f9bc7069e2))
* **sqlgen:** look up complex userset grants by member userset ID ([86d86b4](https://github.com/pthm/melange/commit/86d86b430a9bc677aae9e25be978543912b6030a))
* **sqlgen:** page TTU compositions a parent at a time ([e853fa4](https://github.com/pthm/melange/commit/e853fa44542f186b103831c13089d84aa60a0b8d))
* **sqlgen:** paginate list_objects as a top-k query ([b7e8d7a](https://github.com/pthm/melange/commit/b7e8d7a5bf283e6260bfde2b7ad6df142ede15d2))
* **sqlgen:** plan generated functions once per session, without JIT ([02ea65f](https://github.com/pthm/melange/commit/02ea65ff2f08c3ad6a3da099d25c2edf37acf7c6))
* **sqlgen:** plan parent-key functions once and estimate them small ([5931fa8](https://github.com/pthm/melange/commit/5931fa8d04957db5bf2768d65135d94bf30dbe85))
* **sqlgen:** walk recursive list_objects breadth first and raise M2002 ([a5e8b60](https://github.com/pthm/melange/commit/a5e8b6081637da494648973f266ac1d2bb42b432))
* **sqlgen:** walk recursive list_subjects breadth first and raise M2002 ([337fa6e](https://github.com/pthm/melange/commit/337fa6ec730a2bce5c001f201422661cc7c83b01))


### Miscellaneous

* drop a test recipe that runs nothing and stale lib/sqlgen paths ([2c9d43a](https://github.com/pthm/melange/commit/2c9d43af4ce4036a83bf844c8c178c70cd38ba65))

## [0.10.3](https://github.com/pthm/melange/compare/v0.10.2...v0.10.3) (2026-11-06)


### Features

* **doctor:** recommend real composite indexes on a view's source tables ([8fca37c](https://github.com/pthm/melange/commit/8fca37cb0647fc03ecebf26a4b95cf10938f9543))
* **doctor:** recommend real composite indexes on a view's source tables ([90fc37d](https://github.com/pthm/melange/commit/90fc37da9a18eefb240797aa10cd54f214ad7e9d))
* **studio:** align the History picker's badges and group model changes by relation ([a1282e6](https://github.com/pthm/melange/commit/a1282e6ee7c93834d677bbaf59665c52f68554ed))
* **studio:** detect more name columns, case-insensitively, with description as a fallback ([693fd7b](https://github.com/pthm/melange/commit/693fd7b535d4a87816e06a9c15719faec95e011d))
* **studio:** give direct tuples separate relation, type, id and name columns ([1fee49f](https://github.com/pthm/melange/commit/1fee49f775ba6d4eee0afc90e4002d9fb3efee5b))
* **studio:** list relations under each entity on the access tabs, collapsing long lists ([20b5773](https://github.com/pthm/melange/commit/20b5773a4e249d5bd3f10adc36c7acd53b631031))
* **studio:** redesign History as a migration picker with one migration in detail ([178df7e](https://github.com/pthm/melange/commit/178df7effb0a8ea2b468c66b91e18346dcceafbf))
* **studio:** show entity types as badges and highlight clickable rows on hover ([821f0d2](https://github.com/pthm/melange/commit/821f0d25942f1408498f10ae4b9e1795990ff513))
* **studio:** show schema diffs between migrations on the History page ([98a6f42](https://github.com/pthm/melange/commit/98a6f4204c19dbbf35c1d6b49cad3fd76785064d))
* **studio:** usability pass — id-first entities, History redesign, name detection ([b3afff4](https://github.com/pthm/melange/commit/b3afff4b396069a4176ea07b73e788e95ebfc1cb))


### Bug Fixes

* **cli:** resolve melange.yaml paths against the project root ([ac5c70a](https://github.com/pthm/melange/commit/ac5c70ac074cc6d403f4832b7b58414e66b13e9b))
* **cli:** resolve melange.yaml paths against the project root, not the working directory ([8f35b79](https://github.com/pthm/melange/commit/8f35b7969c7acdd4d739f45f190b020b2273e871))
* **doctor:** checksum the full modular schema, not the fga.mod manifest ([7ac78db](https://github.com/pthm/melange/commit/7ac78db6f195e25ec271a04cd15a2233ea8eac49))
* **doctor:** don't ask for ::text expression indexes on varchar columns a plain index serves ([d22a62c](https://github.com/pthm/melange/commit/d22a62ca1846eeec0404ca964c153ad55e75d633))
* **doctor:** don't ask for ::text expression indexes on varchar columns a plain index serves ([2d67ceb](https://github.com/pthm/melange/commit/2d67ceb8e96927665640e56bbd0e14bf5fae1120))
* **doctor:** ignore the v prefix when comparing codegen versions ([319d269](https://github.com/pthm/melange/commit/319d269134f0603c73408141cf42455971a03442))
* drop all orphaned functions on migrate; doctor sync and codegen version checks ([fad7322](https://github.com/pthm/melange/commit/fad7322ec1cfeb129bf4b6b3ad5abaf75031de1e))
* **migrator:** drop expand_ and explain_ functions of removed relations ([bf3ced9](https://github.com/pthm/melange/commit/bf3ced919cee8b1d2a383722fa8d55ecd701e958))
* **studio:** read a relation's generated SQL on Postgres 13 ([58ea332](https://github.com/pthm/melange/commit/58ea332f89dfa4488b30b38e8285bfc8e6118d0b))
* **studio:** show entities id-first and stop long names breaking layouts ([6f8cc87](https://github.com/pthm/melange/commit/6f8cc873fadb9f8d6ecb497be70a8cc71b9dcaad))
* **studio:** skip the schema file check when no schema is configured ([7bcb1ae](https://github.com/pthm/melange/commit/7bcb1ae96ddca959fbdd9ca515b42c01da9c302b))

## [0.10.2](https://github.com/pthm/melange/compare/v0.10.1...v0.10.2) (2026-11-05)


### Bug Fixes

* **analysis:** propagate subject types through same-type TTU targets ([6162502](https://github.com/pthm/melange/commit/6162502cdcc07b692a1c948f083cc33a26197fca))
* **sqlgen:** apply the gating exclusion to composed closure seeds ([2ee1fc5](https://github.com/pthm/melange/commit/2ee1fc5815d1d8d0e2c6871952559344f6b022d4))
* **sqlgen:** don't gate an implied relation's parent walk with the outer exclusion ([17472ac](https://github.com/pthm/melange/commit/17472ac7a714bc2747096bfee12d7a73ac0202da))
* **sqlgen:** keep list_subjects parent_closure chains on one linking relation ([0dec422](https://github.com/pthm/melange/commit/0dec422912c9e306077ce630562741334fa7e9ce))
* **sqlgen:** list functions disagree with check for same-type tuple-to-userset ([2545df1](https://github.com/pthm/melange/commit/2545df198f0bca646ed7f572f7a7de6c68d393ef))
* **sqlgen:** treat same-type TTU to a different relation as one hop in list functions ([e998d09](https://github.com/pthm/melange/commit/e998d0999830adbf52986fa8789be7e8fd45cca8))
* **sqlgen:** verify list_objects walks over more than one linking relation ([d54882e](https://github.com/pthm/melange/commit/d54882efe12000b8725bf8e150e073e7e27c86f6))


### Performance

* **sqlgen:** build reference graph and inline index once per call ([a19b519](https://github.com/pthm/melange/commit/a19b519b8e8ef90f6fb28ba3839b1a21fbb4a835))
* **sqlgen:** faster codegen on large models, plus release build hardening ([503a5a0](https://github.com/pthm/melange/commit/503a5a0feb54e0bb98fe7a94942c409bea9cda22))

## [0.10.1](https://github.com/pthm/melange/compare/v0.10.0...v0.10.1) (2026-10-21)


### Features

* **cli:** warn when the CLI or deployed functions match an advisory ([60450b1](https://github.com/pthm/melange/commit/60450b1a2ebc0e37ca3197592bd52a8924fad7f4))
* **migrator:** serialize migrations and refuse codegen downgrades ([f877a2b](https://github.com/pthm/melange/commit/f877a2b33aa389ad43cce9f5a40e321aae60e1b3))
* publish a Scoop manifest and document every install channel ([9490259](https://github.com/pthm/melange/commit/9490259e48a0601b489cb5f4181b566cfa14ba07))
* Windows distribution and install-channel hardening ([c4b08b0](https://github.com/pthm/melange/commit/c4b08b057f275856ad825ba60d07c56199ffe103))


### Bug Fixes

* **init:** write forward-slash paths into agent instructions ([5c45cb3](https://github.com/pthm/melange/commit/5c45cb34f8d254db06961bb885821531770f3147))
* qualify Homebrew commands with the pthm/tap path ([f5e8a72](https://github.com/pthm/melange/commit/f5e8a72269e7e5146a7484c054a5393b0bf01919))
* **release:** don't fail when the Scoop token is unset ([15a48f1](https://github.com/pthm/melange/commit/15a48f1159964ef0702173bc08c040df659fba10))
* show the upgrade command for how melange was installed ([d8f95f8](https://github.com/pthm/melange/commit/d8f95f840fb32efa534326db76d0be5063a4f72d))
* **test:** build the explain CLI from the root module ([89f6426](https://github.com/pthm/melange/commit/89f6426f894dc5469a534060f4d7c885549f59b4))
* use os.UserCacheDir for the update-check cache ([372429a](https://github.com/pthm/melange/commit/372429ae201103ea78e613ea1f159068e9f95e6e))

## [0.10.0](https://github.com/pthm/melange/compare/v0.9.6...v0.10.0) (2026-10-20)


### ⚠ BREAKING CHANGES

* **parser:** parser.ConvertProtoModel now returns ([]schema.TypeDefinition, error). It rejects unsupported models, including conditions, which it previously dropped silently.

### Features

* **cli:** add --format json to validate and doctor ([4eeb295](https://github.com/pthm/melange/commit/4eeb295569a1342ce85e33df71a690ef969fbd9f))
* **cli:** add coding-agent instructions to melange init ([c99167b](https://github.com/pthm/melange/commit/c99167bedf475e51d7a392cc94c1e46d46805ffe))
* make Melange easier to use with coding agents ([990430c](https://github.com/pthm/melange/commit/990430cbedb3d9836c372c83c32ec4e43e14f708))


### Bug Fixes

* keep direct tuples and top-level paths inside intersection groups ([69d0af1](https://github.com/pthm/melange/commit/69d0af1d8bed01384ee735a09f1425d23711d975))
* **parser:** compile nested exclusions and intersections exactly ([1c79028](https://github.com/pthm/melange/commit/1c7902821700f0e522ae2d613cc2be9ccf8c68ed))
* **parser:** reject references to undefined types and relations ([1ce6fb4](https://github.com/pthm/melange/commit/1ce6fb4407fcad6aa089f5ae95558084931b454a))
* **sqlgen:** apply every exclusion kind in composed and userset lists ([e313536](https://github.com/pthm/melange/commit/e313536cce29bb0ef26f7bdd2e9a16b4e83fd827))
* **sqlgen:** apply exclusions to usersets from implied relations ([5048d32](https://github.com/pthm/melange/commit/5048d32f80bbf3c0c2d8dd76c2ac3c64ef91cd4a))
* **sqlgen:** complete userset-filter and recursive list_subjects ([c40eb5f](https://github.com/pthm/melange/commit/c40eb5feec0794361320955ac539ed91c51c98dc))
* **sqlgen:** list every parent lookup of a pure parent-lookup relation ([c908651](https://github.com/pthm/melange/commit/c908651052e69600c1518a7bcbfd4618c4a14b26))
* **sqlgen:** list narrowed wildcard grants in direct list_subjects ([479d638](https://github.com/pthm/melange/commit/479d63847bf0547274580470e3cb4e36c5e88e6f))
* **sqlgen:** list users a narrowed wildcard grant still covers ([7d41ef9](https://github.com/pthm/melange/commit/7d41ef90468046457873d6cfd6aacb343457ca37))


### Performance

* **sqlgen:** anchor intersection list_subjects candidates ([ebc2f2e](https://github.com/pthm/melange/commit/ebc2f2e0f9a16752107abaf32be580c6d1a3a5cb))
* **sqlgen:** compose covering closure relations once in list functions ([8543b8e](https://github.com/pthm/melange/commit/8543b8ec4c5df36b577ffe341a110bacc65aa256))
* **sqlgen:** cut list_subjects and list_objects cost on composed relations ([19b9f72](https://github.com/pthm/melange/commit/19b9f7278f8e47b5519eb02ffe2732ea05f4fc8b))
* **sqlgen:** skip redundant implied and exclusion checks ([e3a4370](https://github.com/pthm/melange/commit/e3a437016295cfc74e620438cfa9f18ee5f07f8b))
* **sqlgen:** walk parent closure for cross-type parents and lookups ([6865e33](https://github.com/pthm/melange/commit/6865e3395108724d4559230e8be477233b9b2d55))

## [0.9.6](https://github.com/pthm/melange/compare/v0.9.5...v0.9.6) (2026-10-19)


### Features

* **cli:** add a local read-only `melange studio` console ([27df7dc](https://github.com/pthm/melange/commit/27df7dcadc041e543c0faed41061808e8ddbc01c))
* **cli:** add a studio check matrix for a subject and object ([c106c78](https://github.com/pthm/melange/commit/c106c78090730255c0911adb1f431705f17b1951))
* **cli:** add a studio relation detail page ([c8433c6](https://github.com/pthm/melange/commit/c8433c66eca9e2c32dd092a0ce585c05bdea2fe9))
* **cli:** add a tuple browser to melange studio ([54fc7f6](https://github.com/pthm/melange/commit/54fc7f6ed326d7cf441f00cd940697f89417071b))
* **cli:** add melange studio, a local read-only web console ([fcde414](https://github.com/pthm/melange/commit/fcde414426de61062ff351ca741a9df0214ee306))
* **cli:** add what-if contextual tuples to studio Explain ([feeaa01](https://github.com/pthm/melange/commit/feeaa018fc3b3fc8a6626b63f36c235a6c88797e))
* **cli:** format studio counts with thousands separators ([00e306b](https://github.com/pthm/melange/commit/00e306bb451794e6386d28d96b0435a480342e0a))
* **cli:** give the studio Model page tabs and a query mode switcher ([13b8d64](https://github.com/pthm/melange/commit/13b8d642f0e22fc1d64749b1f9b1bcb64df7fe05))
* **cli:** harden how studio serves pages and assets ([0eab5b9](https://github.com/pthm/melange/commit/0eab5b96f0447713bb1f4de43d29c6620b622622))
* **cli:** page studio's long lists with infinite scroll ([41b1947](https://github.com/pthm/melange/commit/41b1947857ba4fa0a5c0328c85b97ea2daf68e07))
* **cli:** show studio query timings and an EXPLAIN ANALYZE view ([ce865bb](https://github.com/pthm/melange/commit/ce865bb5e5909bd5bd9321cfb5b8e088f50fde5a))
* **cli:** show the running version and docs links in the studio top bar ([256982d](https://github.com/pthm/melange/commit/256982d36efc619022cd3b049b4ec7d7837d24a1))


### Bug Fixes

* **cli:** show studio's "No matches." when the model filter finds nothing ([94ccb4d](https://github.com/pthm/melange/commit/94ccb4d30e9b2e239489663dfd1875514dac8d80))

## [0.9.5](https://github.com/pthm/melange/compare/v0.9.4...v0.9.5) (2026-10-17)


### Bug Fixes

* compose self-ref userset closure boundaries for nested usersets ([ac68a9c](https://github.com/pthm/melange/commit/ac68a9c4654d85f68767a086d16d8f8b76fd061a))
* enforce exclusion boundaries and isolate contextual tuple sources ([394d76d](https://github.com/pthm/melange/commit/394d76d0628aa50b5d78b8f3d46fee52b2f77bad))
* enforce exclusion boundaries in list functions ([12ca6e7](https://github.com/pthm/melange/commit/12ca6e7ac31b19c5c09dcd982ecbec29648b5826))
* isolate contextual tuple source discovery ([e49c155](https://github.com/pthm/melange/commit/e49c155f8d29b55171bd87e33ca5fab77ba36eed))
* list objects for userset subjects in self-ref and recursive TTU strategies ([324521f](https://github.com/pthm/melange/commit/324521f3a44131fc37b5dbfafe13e5f6d6104e06))
* list objects for userset subjects in self-ref and recursive TTU strategies ([07ded5d](https://github.com/pthm/melange/commit/07ded5d7e473d9bd91ea34a5c6c71667c3b91c6b))
* preserve exclusion boundaries in relation closure ([5c4aabc](https://github.com/pthm/melange/commit/5c4aabca008ef11c93e44e37e69d2ff9532358c9))
* report write errors on data output instead of exiting 0 ([03183c8](https://github.com/pthm/melange/commit/03183c85312d569b69ba1fb24e6f0d85315ebb71))
* report write errors on data output instead of exiting 0 ([a8a91b3](https://github.com/pthm/melange/commit/a8a91b3e16fc49b11ee9f0ae9c8016321b917a41))
* scope exclusions using generated OpenFGA differential coverage ([96d4feb](https://github.com/pthm/melange/commit/96d4febfe5274a952fdf0f8fdf514b3ba39767c2))

## [0.9.4](https://github.com/pthm/melange/compare/v0.9.3...v0.9.4) (2026-08-27)


### Bug Fixes

* **parser:** preserve pure TTU intersections ([5cd5ccc](https://github.com/pthm/melange/commit/5cd5ccc87998a6c7fcb5a1d5d260d7a7b68f0ffb))
* **parser:** preserve pure TTU intersections ([ee17f38](https://github.com/pthm/melange/commit/ee17f380e64e589e63fe688cc1697cb6ff120b6d))

## [0.9.3](https://github.com/pthm/melange/compare/v0.9.2...v0.9.3) (2026-08-21)


### Features

* add schema diff engine and `melange diff` command ([a0821ec](https://github.com/pthm/melange/commit/a0821ecbb0b03b5fa37064f65e3a87140ced66b0))
* **cli:** add `melange history` to list the migration audit trail ([f32319d](https://github.com/pthm/melange/commit/f32319da6e8e0b8a3d89592194f089e5c5a5376f))
* **cli:** add `schema pull` and enrich `status` with deployed-model state ([c30a618](https://github.com/pthm/melange/commit/c30a6185d23b04276006a9897104e2acaf9fd406))
* **cli:** add a semantic-diff header to generated migrations ([519f2a1](https://github.com/pthm/melange/commit/519f2a145963fcaee97fccb55c5e4acb03f44d09))
* **cli:** add named environment profiles ([51a2dcf](https://github.com/pthm/melange/commit/51a2dcf60f71208b6c0892707f7e24ea269b51bd))
* **cli:** add the database-ahead sync state to status ([ceca7d9](https://github.com/pthm/melange/commit/ceca7d9e29ce1f98a844ef0c7992682bbfdc54a6))
* **cli:** show semantic drift detail in status ([d3a4e76](https://github.com/pthm/melange/commit/d3a4e76382065851983e48fcf4082ef3e4bb4dcb))
* deployed model storage, environment profiles, and drift-safe migrate ([1c9c696](https://github.com/pthm/melange/commit/1c9c696c01612c3da2a3a295c8028fd60180ba20))
* **doctor:** add deployed-model and breaking-drift checks ([b961e06](https://github.com/pthm/melange/commit/b961e064dfbc9e4c1a358c8089ca81299b3f6aee))
* **migrator:** add --if-deployed-checksum drift guard to migrate ([896a261](https://github.com/pthm/melange/commit/896a261d0c4ddd9083b8dc302c168382387b5540))
* **migrator:** record the deployed model in melange_migrations ([a26ddd5](https://github.com/pthm/melange/commit/a26ddd53008687b86f0e77094075e7f9d7f280ff))


### Bug Fixes

* **cli:** drop premature v0.9 claims from deployed-model messages ([55e2d60](https://github.com/pthm/melange/commit/55e2d60e701324e305e067a4aeee86884e8692c9))
* **parser:** reject schemas containing conditions instead of dropping them ([ff65f9e](https://github.com/pthm/melange/commit/ff65f9e07c6a4c8cebe4bc05e3416f5e15c58f29))
* **parser:** reject schemas containing conditions instead of dropping them ([538764e](https://github.com/pthm/melange/commit/538764e7f9735a48008899463a38450918967406)), closes [#81](https://github.com/pthm/melange/issues/81)

## [0.9.2](https://github.com/pthm/melange/compare/v0.9.1...v0.9.2) (2026-08-18)


### Bug Fixes

* **list_subjects:** apply exclusion to TTU-composed arms in recursive path ([46c7042](https://github.com/pthm/melange/commit/46c70427be431920670b22febceff39afff4c3e4))
* **list_subjects:** apply exclusion to TTU-composed arms in recursive path ([84d884b](https://github.com/pthm/melange/commit/84d884be24d14a8958d71f6cf5aa9420c6abf8a6)), closes [#80](https://github.com/pthm/melange/issues/80)

## [0.9.1](https://github.com/pthm/melange/compare/v0.9.0...v0.9.1) (2026-08-17)


### Bug Fixes

* **build:** move the genproto replace out of root go.mod so go install works ([08d8aeb](https://github.com/pthm/melange/commit/08d8aeb85192dc03af2c0fcc971ea3febc1051bb))

## [0.9.0](https://github.com/pthm/melange/compare/v0.8.6...v0.9.0) (2026-08-17)


### ⚠ BREAKING CHANGES

* **modules:** the CLI install path changed. Install with `go install github.com/pthm/melange@latest` instead of `go install github.com/pthm/melange/cmd/melange@latest`. The cmd/melange module is retired to a deprecated error-shim and its prior versions are retracted.

### Refactoring

* **modules:** seal lib/-&gt;internal/ and collapse CLI into root (§4+§1) ([d7580dd](https://github.com/pthm/melange/commit/d7580dd61640b82f070cf9d1d5f1929bd1ff638c))

## [0.8.6](https://github.com/pthm/melange/compare/v0.8.5...v0.8.6) (2026-07-16)


### Bug Fixes

* **openfgatests:** honor OpenFGA userset user-filters in ListUsers ([c264d51](https://github.com/pthm/melange/commit/c264d517cece811e136a728358b2e45bc154f08f))
* **sqlgen:** apply root exclusion to userset-expanded list_subjects ([b59a8f8](https://github.com/pthm/melange/commit/b59a8f81c01d79c504a23a09734ff20f38b20203))
* **sqlgen:** name-anchor the closure CTE hoist reference guard ([502d758](https://github.com/pthm/melange/commit/502d758a7593d8e9b950ddecd9539b18fc04a240))
* **sqlgen:** resolve userset assignments in intersection This part ([3a6dffc](https://github.com/pthm/melange/commit/3a6dffc975eb72b73a75455d5255442f5c9c9d5c))
* **sqlgen:** stop check_permission_bulk emitting duplicate deny rows ([5c97716](https://github.com/pthm/melange/commit/5c9771695b73b486bfe6cafb5085a3991a3b34ff))
* **sqlgen:** subtract exclusions in self-ref-userset list_subjects ([5f13db9](https://github.com/pthm/melange/commit/5f13db9bbbac1a7d2d24747a6e8a5c32d6ae09e5))
* **sqlgen:** subtract user:* under exclusion in list_subjects ([686c493](https://github.com/pthm/melange/commit/686c49335be18a4cffa55ceab76c8e386f64feb7))


### Performance

* **sqlgen:** add per-type sentinel to list dispatchers (Finding 3) ([9645ed1](https://github.com/pthm/melange/commit/9645ed1c510576b19c97a24e8c772e5ccca8eef2))
* **sqlgen:** canonicalize userset parsing, narrow + sargable Case-2 join ([1452f3a](https://github.com/pthm/melange/commit/1452f3ac333bd9cab94a2d54a301e5ca37d40855))
* **sqlgen:** compose cross-type TTU intersection parts as a semi-join ([78d37f4](https://github.com/pthm/melange/commit/78d37f446b89ee12aebff11bd75620140f2c031a))
* **sqlgen:** compose recursive/userset/wildcard intersection parts in list_objects ([ad3536a](https://github.com/pthm/melange/commit/ad3536a41f13febe26776b99ac3eaba2e9431787))
* **sqlgen:** compose wildcard-reaching targets in list_subjects subject-first ([189d378](https://github.com/pthm/melange/commit/189d3785f2bfe66e3ca0fed4f9885c15455443fb))
* **sqlgen:** compute the no-wildcard index once and thread it ([a745731](https://github.com/pthm/melange/commit/a7457310b3d4da6a9a3f2259ffbcf0fcbc3c3220))
* **sqlgen:** drop dead recursive scaffolding in non-recursive list_objects ([4789969](https://github.com/pthm/melange/commit/4789969653342d5e9010dfe28d5c3d07d4c6d396))
* **sqlgen:** drop dead SET search_path from expand leaf functions ([a8c3cbc](https://github.com/pthm/melange/commit/a8c3cbcdbe388ac1a0cd2ab4751c19255bea1fc4))
* **sqlgen:** drop LIMIT 1 inside EXISTS check subqueries (Finding 5) ([f79b65e](https://github.com/pthm/melange/commit/f79b65ec29ddfeda47b7a0a965cfa6c80c1bb158))
* **sqlgen:** drop per-arm exclusion in non-recursive composed list_objects ([a28c837](https://github.com/pthm/melange/commit/a28c837d84252b8fe8562115de63fe6d143ed123))
* **sqlgen:** drop redundant list_subjects arm filters under wildcard tail ([ffd8e03](https://github.com/pthm/melange/commit/ffd8e0320b981129f3ecb74196bd681f6cae958e))
* **sqlgen:** drop redundant per-arm DISTINCT under UNION ([13e4005](https://github.com/pthm/melange/commit/13e40058424a0228587ce6f1668e5d70f30479ac))
* **sqlgen:** drop the duplicate closure VALUES in check userset blocks ([34118b5](https://github.com/pthm/melange/commit/34118b52e9053407fc9dc98253d9fe8daff9c097))
* **sqlgen:** emit check _nw only when relation reaches a wildcard ([6792168](https://github.com/pthm/melange/commit/6792168aa96224865c559b6199c177bfded22f0a))
* **sqlgen:** emit intersection list_*_obj parts as direct sets ([d225b4d](https://github.com/pthm/melange/commit/d225b4d495dfb09a5943e64588bc30f0eeff7665))
* **sqlgen:** filter inline model VALUES in explain leaf functions ([95ea7bb](https://github.com/pthm/melange/commit/95ea7bbf7f7f786950d7edfefd422be5fa8493ec))
* **sqlgen:** fold composed list_objects self-candidate into union ([be4c248](https://github.com/pthm/melange/commit/be4c248c5869c12af1df3591afe189c58f8f0e0e))
* **sqlgen:** fold list_subjects self-candidate closure to an IN-list ([f7080eb](https://github.com/pthm/melange/commit/f7080eb95e40bf796b6017d435155aed83181ba8))
* **sqlgen:** gate check Case 2 per-relation, dropping dead blocks ([195daa3](https://github.com/pthm/melange/commit/195daa3676f9994c7f0e26ae95b2c3debeba3442))
* **sqlgen:** hoist closure VALUES to one CTE per list_subjects fn ([f5d989a](https://github.com/pthm/melange/commit/f5d989ab66e07394063c7a965b1ec5b2d64df366))
* **sqlgen:** hoist duplicate list_*_obj calls in recursive list_objects ([36b90a5](https://github.com/pthm/melange/commit/36b90a56e7053616f7d63daddbb03cdf809c85f5))
* **sqlgen:** mark generated functions PARALLEL RESTRICTED ([adbf975](https://github.com/pthm/melange/commit/adbf9750e4f00278475338688d43138040e28450))
* **sqlgen:** nest list dispatchers by object type then relation ([040e00c](https://github.com/pthm/melange/commit/040e00c06bda0772c7f137223c935640ddffdd35))
* **sqlgen:** stop emitting dead has_wildcard CTE in list_subjects ([6de08c6](https://github.com/pthm/melange/commit/6de08c6e3f111de23aa524075b6e85534bdf1072))

## [0.8.5](https://github.com/pthm/melange/compare/v0.8.4...v0.8.5) (2026-07-12)


### Bug Fixes

* **migrator:** guard version-column widen so dependent views don't break ([8d3cec2](https://github.com/pthm/melange/commit/8d3cec26aa446950c41d76900abfeab0cbff9437))
* **sqlgen:** list userset query subjects through complex-closure arm ([f6ccd36](https://github.com/pthm/melange/commit/f6ccd36a4e22e3d97a2907fd3d34255aad058389))
* **sqlgen:** make self-referential recursive TTU lists complete and sound ([#12](https://github.com/pthm/melange/issues/12)) ([bdd6c00](https://github.com/pthm/melange/commit/bdd6c006a153d061c87de19d4b5cb78fc7aa355a))
* **sqlgen:** qualify ambiguous subject_id in list_subjects wildcard+exclusion path ([43113c3](https://github.com/pthm/melange/commit/43113c39acda2bead80a2103b04998cc42f7edff))
* **sqlgen:** route self-referential recursive TTU to recursive list strategy ([c901401](https://github.com/pthm/melange/commit/c901401cc39869091ac3dcafa1300640216adcac))
* **sqlgen:** surface TTU-reachable wildcards in list_subjects ([1cb4001](https://github.com/pthm/melange/commit/1cb4001a155b6a7ec45991ad7505be61192d8d9f))
* widen migration version columns to TEXT for go-install pseudo-versions ([280ffe3](https://github.com/pthm/melange/commit/280ffe3e6a6410a6459c270672f6909a48c5cea0))


### Performance

* nested IF-chain dispatcher for schema-size-independent routing ([8b68aad](https://github.com/pthm/melange/commit/8b68aadbbdca801fc0a3546cbe40c6fcc0ba2a2e))
* schema-independent dispatch + set-oriented list composition ([#67](https://github.com/pthm/melange/issues/67)) ([25e13ca](https://github.com/pthm/melange/commit/25e13cad917c123d50c34aa17b6d626d69221f25))
* **sqlgen:** compose closure-source verification on subject-first TTU ([ff76c89](https://github.com/pthm/melange/commit/ff76c891c6a70760b74b5c3de3a4bfaeedd0c67d))
* **sqlgen:** compose complex-closure list_objects blocks with list functions ([f0fe5b9](https://github.com/pthm/melange/commit/f0fe5b91ec3735dbc3860b65883bc64694cce1dc))
* **sqlgen:** compose complex-closure list_subjects blocks with list functions ([b982f9a](https://github.com/pthm/melange/commit/b982f9a9b25094113a93b34900e7ebc156130c2b))
* **sqlgen:** compose complex-userset list_subjects block with list_subjects ([a6d14c4](https://github.com/pthm/melange/commit/a6d14c4c5b18a4f225966c4901f3b3d9c5d1bcfc))
* **sqlgen:** compose composed-strategy recursive TTU list_objects block ([e127d03](https://github.com/pthm/melange/commit/e127d03e8c91519dc9fd17815194cfe805dc8dab))
* **sqlgen:** compose list_objects arms with parent list functions when acyclic ([35e2111](https://github.com/pthm/melange/commit/35e2111a11771b29fb0112fc57be50ba7f79eccd))
* **sqlgen:** compose list_objects intersection group parts ([8f4796b](https://github.com/pthm/melange/commit/8f4796babbd7c1b11c7e6ab989455b6074bcae2b))
* **sqlgen:** drop search_path from dispatchers/wrappers and call internal directly in list_subjects ([5764322](https://github.com/pthm/melange/commit/5764322f1fe14b9099b66a42833c213b606e153f))
* **sqlgen:** filter inline closure/userset VALUES per list function ([5460360](https://github.com/pthm/melange/commit/546036000cc57b4095c2199266ba4647f172bf6e))
* **sqlgen:** filter inline VALUES per check function to referenced types ([9cecad2](https://github.com/pthm/melange/commit/9cecad2d8503e0e9df2224e56db8e92a7af6aa1f))
* **sqlgen:** fold userset self-check to compile-time IN-list ([25ecfab](https://github.com/pthm/melange/commit/25ecfabc21594ea693c0d4e10829b496387e16f7))
* **sqlgen:** guard userset-composition list_objects check to userset subjects ([ec8ed75](https://github.com/pthm/melange/commit/ec8ed750b317695c6604786fc2ec33c25489a00e))
* **sqlgen:** set-oriented anti-join for complex exclusions in list_objects ([f93ba37](https://github.com/pthm/melange/commit/f93ba37b5c09944b6b619cb04c949ce147a3474f))
* **sqlgen:** subject-first composition for cross-type TTU in list_subjects ([2882def](https://github.com/pthm/melange/commit/2882def29c326162fbbaa8270b1e5d65f5357a50))

## [0.8.4](https://github.com/pthm/melange/compare/v0.8.3...v0.8.4) (2026-07-01)


### Features

* add Explain and Expand APIs (OpenFGA UsersetTree parity) ([a2adff6](https://github.com/pthm/melange/commit/a2adff6e670fff81f30344762b5d00d5337367c7))
* add trace foundations for explain and expand apis ([d76f360](https://github.com/pthm/melange/commit/d76f360f5938c0d574c785f8ea1dbf3a8ee60690))
* **cache:** add ExplainCache / ExpandCache interfaces + wire into Checker ([be41a0e](https://github.com/pthm/melange/commit/be41a0e450d41717c3cad281ef6f74f5ddb62af7))
* **cli:** map explain/expand output to OpenFGA palette + header chip ([9258edb](https://github.com/pthm/melange/commit/9258edb860d39c69a10fa318f24de52636c186ac))
* **doctor:** add Expand fan-out advisory (Stage 3) ([5df3f5c](https://github.com/pthm/melange/commit/5df3f5c5c122a1a4c8373497fe479d541ee8d257))
* **expand:** add intersection support to the Expand renderer (slice 2.2c) ([1c0e46e](https://github.com/pthm/melange/commit/1c0e46e3c69e2626d86ddecdcbc715bfa4faf82a))
* **expand:** add p_max_leaf cap + users_truncated extension flag (slice 2.4) ([e284681](https://github.com/pthm/melange/commit/e284681ec96201bcc8120fb669a0c871bde395fc))
* **expand:** add TTU + simple exclusion to the Expand renderer (slice 2.2a/b) ([976d525](https://github.com/pthm/melange/commit/976d5256ec51e708f55b6ead17e92034095c797b))
* **expand:** inline wildcards + userset references in Leaf.Users (slice 2.3) ([6fc109b](https://github.com/pthm/melange/commit/6fc109b930398e6ee6ba77b19b5770325811118e))
* **expand:** ship Stage 2 slice 2.1 Expand MVP with OpenFGA UsersetTree parity ([f40d397](https://github.com/pthm/melange/commit/f40d3974373a966f44ebe81ca65b6619d60795fd))
* **expand:** support multi/TTU/intersection exclusion via nested Difference (slice 2.7) ([be42619](https://github.com/pthm/melange/commit/be42619eb1fc124ee9f1da533aead6e072a1c347))
* **expand:** TypeScript client + ExpandRecursive walker + OpenFGA listObjectsAssertions parity sweep (slice 2.5) ([aece636](https://github.com/pthm/melange/commit/aece6363206451852a6de4beee043991d48b14c7))
* **explain,expand:** drop HasComplexUsersetPatterns gate (slices 1.8 + 2.6) + sentinel report tooling ([b0ab602](https://github.com/pthm/melange/commit/b0ab60274da0b89a08dd5a19d76ea73dbcb45057))
* **explain,expand:** support IsThis / TTU / per-part-exclusion intersection parts (slice 1.9) ([6a553e6](https://github.com/pthm/melange/commit/6a553e60dc8d20169d2c9cbbb80b0289aac01e07))
* **explain:** drop conservative cross-type TTU eligibility (slice 1.10) ([d0e621f](https://github.com/pthm/melange/commit/d0e621f163d1f4e1dea340b94e15953ea19f9496))
* ship Explain MVP for direct-grant relations ([75c6132](https://github.com/pthm/melange/commit/75c6132a6036f86da04cbd4ce0b5d10b8facf84b))
* **sqlgen:** add intersection + exclusion support to Explain renderer ([2882c30](https://github.com/pthm/melange/commit/2882c30d0792b727c91ea4b3980005af3b659dbb))
* **sqlgen:** add transitive eligibility + implied recursion infrastructure ([037a461](https://github.com/pthm/melange/commit/037a4617aac23e33c5e1c62c7f5838c51f96ffa3))
* **sqlgen:** add TTU support to Explain renderer ([7f0f077](https://github.com/pthm/melange/commit/7f0f0772408473ab27dd73b7eeecd208d144d485))
* **sqlgen:** add userset reference support to Explain renderer ([5ec8b19](https://github.com/pthm/melange/commit/5ec8b1998965af198823f589c439ac5490e2d31c))
* **sqlgen:** add wildcard sentinels + p_max_nodes truncation to Explain ([c87dde1](https://github.com/pthm/melange/commit/c87dde1f8ca01e80994419d654b4a50d56fde97b))


### Bug Fixes

* **deps:** bump vite, esbuild, and openfga to patched versions ([f28ac45](https://github.com/pthm/melange/commit/f28ac45d2b66cc8680843e2163820df9d52c95c3))
* **deps:** bump vite, esbuild, and openfga to patched versions ([3d324c1](https://github.com/pthm/melange/commit/3d324c103c763ef560d261fdb6c137a6cc378313))


### Performance

* **sqlgen:** list cross-type TTU objects subject-first ([76212b0](https://github.com/pthm/melange/commit/76212b09b8e486b7aadecaca1356d26d860b6a76))
* **sqlgen:** list cross-type TTU objects subject-first ([6445bfc](https://github.com/pthm/melange/commit/6445bfc2573a4185553057bfa23465e92cf30a35))

## [0.8.3](https://github.com/pthm/melange/compare/v0.8.2...v0.8.3) (2026-06-16)


### Features

* **doctor:** surface schema-derived index recommendations ([39bdf19](https://github.com/pthm/melange/commit/39bdf198c5bc6847c239b7a252304f102612d351))
* **sqlgen:** emit recommended composite indexes as GeneratedSQL output ([3650a81](https://github.com/pthm/melange/commit/3650a81f1c3148d95ad600b0ada97ba8bcf5cb4d))
* **sqlgen:** opt-in AS MATERIALIZED hints for multi-referenced CTEs ([93d02ac](https://github.com/pthm/melange/commit/93d02acd399846676b8b308b66778190d1b9232e))


### Performance

* **sqlgen:** cheap-first branch ordering + schema-derived index recommendations ([67cd3b1](https://github.com/pthm/melange/commit/67cd3b1093ff22be49f6b4e521ef5cafe8c68972))
* **sqlgen:** order check-function branches cheap-first and hint recursive functions as expensive ([1c945e2](https://github.com/pthm/melange/commit/1c945e290dd6fb384e444975866f04b97454c3d7))

## [0.8.2](https://github.com/pthm/melange/compare/v0.8.1...v0.8.2) (2026-04-30)


### Features

* **explaintest:** walk all stages instead of just the first ([fb96895](https://github.com/pthm/melange/commit/fb96895e3c084341ec214eb9a57c255e4ffbeee3))


### Performance

* contextual-tuples plumbing and list_subjects fast path ([416a9fa](https://github.com/pthm/melange/commit/416a9fa891f4d4d74236005d81d2486e768fd08c))
* inline contextual tuples and cache base schema lookup ([4e5948f](https://github.com/pthm/melange/commit/4e5948f39329de40957ac69fc96b74d702cc2215))
* **sqlgen:** extend list_*_sub fast path to userset/wildcard parents ([9b42634](https://github.com/pthm/melange/commit/9b426340c8107dd418b20239f1da6f38d296a528))
