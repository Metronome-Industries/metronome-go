# Changelog

## [3.16.0](https://github.com/Metronome-Industries/metronome-go/compare/v3.15.0...v3.16.0) (2026-12-11)


### Features

* add fields and endpoint to support payment gated subscriptions ([2f2f4ff](https://github.com/Metronome-Industries/metronome-go/commit/2f2f4ff9c7448e43ec65d90432ab5b0964e69d59))


### Chores

* promote SDK changes from staging ([b2298a6](https://github.com/Metronome-Industries/metronome-go/commit/b2298a634ee7444441c92bc55c714397b4cdc03b))
* promote SDK changes from staging ([a217040](https://github.com/Metronome-Industries/metronome-go/commit/a2170406575144da01c1e28f130e1d1fecfc3ee1))

## [3.15.0](https://github.com/Metronome-Industries/metronome-go/compare/v3.14.0...v3.15.0) (2026-12-04)


### Features

* **api:** [ORCH-1956] AWS Concurrent Agreements: account ID and License ARN on contract CBPCs ([7f9322a](https://github.com/Metronome-Industries/metronome-go/commit/7f9322a9523794c8d7d43aa19110bdf27215b8da))


### Chores

* promote SDK changes from staging ([4428cff](https://github.com/Metronome-Industries/metronome-go/commit/4428cffa8ece582d7f79180e7d59f3a9a2504bf4))


### Documentation

* **api:** [ORCH-3407] show billing provider schedule in contract docs ([26c5325](https://github.com/Metronome-Industries/metronome-go/commit/26c5325d665f53d8c669091bf7b3da2fc8cd02d1))

## [3.14.0](https://github.com/Metronome-Industries/metronome-go/compare/v3.13.0...v3.14.0) (2026-11-13)


### Features

* **api:** add stripe_customer_id filter to list customers ([56044dc](https://github.com/Metronome-Industries/metronome-go/commit/56044dcbfc8b96fc4d81ab2ba70a91920dec7f28))
* **api:** add unbillable_invoices_configuration to create customer billing provider configurations ([1509f0e](https://github.com/Metronome-Industries/metronome-go/commit/1509f0e5d7eb14e439ac93f2fc05e3184e3bae53))
* **api:** add unbillable_invoices_configuration to customer billing provider configurations ([837ac6d](https://github.com/Metronome-Industries/metronome-go/commit/837ac6d8743c3ebe85ec5f6a4506c65180d2bb82))
* **sdk:** add billing controls and escape path parameters ([d98e7a2](https://github.com/Metronome-Industries/metronome-go/commit/d98e7a23601858d7413ba9076ae327282c332c7d))


### Bug Fixes

* **client:** percent-encode path parameters ([#10](https://github.com/Metronome-Industries/metronome-go/issues/10)) ([f282e1a](https://github.com/Metronome-Industries/metronome-go/commit/f282e1a75b9c1cbdb9d658577051490f3cd11dfa))
* **client:** preserve generated path parameter escaping ([#11](https://github.com/Metronome-Industries/metronome-go/issues/11)) ([d2c8a73](https://github.com/Metronome-Industries/metronome-go/commit/d2c8a73314f64df269d22cf87f99baf357826598))

## [3.13.0](https://github.com/Metronome-Industries/metronome-go/compare/v3.12.1...v3.13.0) (2026-10-27)

Adds quantity-based balances, pricing unit management, and cursor pagination for customer contracts.

### Features

* Support `SPEND` and `QUANTITY` access types for commit and credit schedules, balance queries, and threshold notifications, including combined remaining credit-and-commit percentage notifications. ([ee05e33](https://github.com/Metronome-Industries/metronome-go/commit/ee05e3300a39cc3656f3027ee0440ecee84fd44e))
* Create and archive custom pricing units with `V1.PricingUnits.New` and `V1.PricingUnits.Archive`. ([f3195c5](https://github.com/Metronome-Industries/metronome-go/commit/f3195c5b5453f07c4df5e14e91be7f82b397e09e))
* Accept `CUSTOM_DATE` for package usage statement schedule anchors. ([3df5e5f](https://github.com/Metronome-Industries/metronome-go/commit/3df5e5f42f71f4db67b131780f543f294a1ec830))
* Include historical commit invoices when listing invoices with `IncludeHistoricalCommitInvoices`. ([ee05e33](https://github.com/Metronome-Industries/metronome-go/commit/ee05e3300a39cc3656f3027ee0440ecee84fd44e))
* Expose credit and subscription creation timestamps in response models. ([95741e2](https://github.com/Metronome-Industries/metronome-go/commit/95741e2d4c6e5a950bbc8f342773528575a452e5), [5507118](https://github.com/Metronome-Industries/metronome-go/commit/5507118a596854698bd96f567047696ba8f541e9))

### Documentation

* Clarify that the notification edit API supports both offset and system notifications. ([52989c6](https://github.com/Metronome-Industries/metronome-go/commit/52989c69d2c9dbad2ee192611a3ade2d2b8e0c82))
* Document that archiving an already-archived threshold notification succeeds. ([bc2a7e6](https://github.com/Metronome-Industries/metronome-go/commit/bc2a7e64f468ef74c705d9ed375022b257476cd5))
* Clarify usage query UTC-midnight boundaries and the 200-value limit across group filters. ([06ea4d2](https://github.com/Metronome-Industries/metronome-go/commit/06ea4d26d76c48257bf4500c3ca67961ee6b5984), [5507118](https://github.com/Metronome-Industries/metronome-go/commit/5507118a596854698bd96f567047696ba8f541e9))
* Update the support portal link and explain that custom-field updates do not emit credit, commit, or contract edit events. ([8c61ec2](https://github.com/Metronome-Industries/metronome-go/commit/8c61ec206e4ecfeabe64c46ed302bfc5f6f9eefc))

### Breaking changes

* `V1.Contracts.List` and `V2.Contracts.List` now return cursor page types; `V1ContractListResponse` and `V2ContractListResponse` have been removed. A page contains at most 20 contracts. Replace explicit references to the removed response types with `pagination.BodyCursorPageCursorField[shared.Contract]` or `pagination.BodyCursorPageCursorField[shared.ContractV2]`. Use `ListAutoPaging` to process all contracts, or follow `GetNextPage` when fetching pages manually. ([52989c6](https://github.com/Metronome-Industries/metronome-go/commit/52989c69d2c9dbad2ee192611a3ade2d2b8e0c82))
* Recurring commit and credit access amounts now use `param.Opt[string]` for `CreditTypeID` in contract creation, contract editing, and package creation parameters. Wrap existing string values with `metronome.String(...)`; omit the field to use the API default. ([06ea4d2](https://github.com/Metronome-Industries/metronome-go/commit/06ea4d26d76c48257bf4500c3ca67961ee6b5984))

## [3.12.1](https://github.com/Metronome-Industries/metronome-go/compare/v3.12.0...v3.12.1) (2026-08-27)


### Features

* add Billable Metric Update method ([5c1883b](https://github.com/Metronome-Industries/metronome-go/commit/5c1883b9dda1a511718bf2aa45bbe17ed077cc22))
* allow edit subscription name via editContract ([bf6f50c](https://github.com/Metronome-Industries/metronome-go/commit/bf6f50c186d6586c4722d882ba37104b053e12b7))


## [3.12.0](https://github.com/Metronome-Industries/metronome-go/compare/v3.11.0...v3.12.0) (2026-08-25)


### Features

* Add `uniqueness_key` to manual balance entries
* Expose `include_composite_spend` on products
* Add unbillable invoice rules to billing provider configurations
* Add `anchor_date` to recurring commit and credit responses
* Add `duration`, `rate_type`, and `rollover_fraction` to prepaid balance threshold commits
* Add `quantity_consumed` to invoice line items
* Expose product custom fields on contract subscription terms

## [3.11.0](https://github.com/Metronome-Industries/metronome-go/compare/v3.10.0...v3.11.0) (2026-07-31)

### Features

* Add Lifecycle Notification APIs
## 3.10.0 (2026-07-23)

Full Changelog: [v3.9.0...v3.10.0](https://github.com/Metronome-Industries/metronome-go/compare/v3.9.0...v3.10.0)

### Features

* Add add_credit_type_conversions field to update_rate_card ([00ff945](https://github.com/Metronome-Industries/metronome-go/commit/00ff945aefac33f5abf58844b6a83c0a979ffceb))
* Add cost_basis to commits ([e3b6dd5](https://github.com/Metronome-Industries/metronome-go/commit/e3b6dd579eae7b0d86bed3b999e1297839411891))
* Add daily recurring commit description to docs ([6cc110f](https://github.com/Metronome-Industries/metronome-go/commit/6cc110f10d2f0695eb0db61796821fd50134fe3a))
* add stlc SDK generation workflow to api repo ([e787bae](https://github.com/Metronome-Industries/metronome-go/commit/e787bae74bf3786478218a4901326190cba64a17))
* Docs: embeddable dashboard doc updates ([d56b618](https://github.com/Metronome-Industries/metronome-go/commit/d56b61800b57a3883ef7cfcab7586056843685fe))
* Kmd/remove supersede from contract transition ([688932f](https://github.com/Metronome-Industries/metronome-go/commit/688932f06be936c9f01a9a998422cc390b5ab3ad))
* Plumb applicable_contract_ids in edit customer commit ([ede109b](https://github.com/Metronome-Industries/metronome-go/commit/ede109be6580a391e5e013accd6c6a9a5730f266))
* **stlc:** configurable CI runner and private-production-repo support in workflow templates ([1186df6](https://github.com/Metronome-Industries/metronome-go/commit/1186df69d0c4a8c2f7462b3e816832d136b302c0))


### Bug Fixes

* remove webhook config that overwrites custom code ([075b088](https://github.com/Metronome-Industries/metronome-go/commit/075b088ab6bd8bbb6e12e28aa612c23851e4c3df))


### Chores

* update tracking files for promote workflow ([b50104f](https://github.com/Metronome-Industries/metronome-go/commit/b50104fc8c8454623229e6f17b6584533d027481))

## 3.9.0 (2026-07-02)

Full Changelog: [v3.8.0...v3.9.0](https://github.com/Metronome-Industries/metronome-go/compare/v3.8.0...v3.9.0)

### Features

* [ORCH-1875] add billing config schedule to api ([f18b9e3](https://github.com/Metronome-Industries/metronome-go/commit/f18b9e3d43c027114e5b39a1c3907a9479c955ab))

## 3.8.0 (2026-06-26)

Full Changelog: [v3.7.0...v3.8.0](https://github.com/Metronome-Industries/metronome-go/compare/v3.7.0...v3.8.0)

### Features

* [🪿] Remove `allow-subscriptions-custom-billing-anchor` feature flag ([352e2a6](https://github.com/Metronome-Industries/metronome-go/commit/352e2a6234ab8d1f952c8c0976991b56892b9d51))
* Add `Action` and `Action_hover` theme color options to embeddable dashboard ([2bff626](https://github.com/Metronome-Industries/metronome-go/commit/2bff626d90bd66bd789bb768dd3afd2c0a088a2d))
* Add alert specifiers to  for `low_remaining_contract_credit_and_commit_balance_reached` threshold notification creation payload ([c6f5910](https://github.com/Metronome-Industries/metronome-go/commit/c6f5910c92d08b307a3036445fbc5d750d03d1b9))
* Add any_commit_and_credit_ids to override specifier fields ([d92c3c7](https://github.com/Metronome-Industries/metronome-go/commit/d92c3c7650dc845a4ac0b472dbbe91d08efb47eb))
* add getSubscriptionSeatsHistory to Node SDK ([f0fffda](https://github.com/Metronome-Industries/metronome-go/commit/f0fffda1542b531f9cc422f8faab2fe492b5737c))
* Add notification_metadata to four API endpoints (Anthropic-only) ([3ee2286](https://github.com/Metronome-Industries/metronome-go/commit/3ee228629e950adeaff648b12b4bff5f419bfa8c))
* added created by to commits ([bce361b](https://github.com/Metronome-Industries/metronome-go/commit/bce361b6ff40611c366575a545a61057026a7f2c))
* **CONN-980:** add contract_id, invoice_type, show_unbillable_invoices to embeddable dashboard API ([3fe2fcb](https://github.com/Metronome-Industries/metronome-go/commit/3fe2fcb487e7f1b90f59863700e5265449e3fe24))
* createdBy description specifies excluding system created commits ([8f520e1](https://github.com/Metronome-Industries/metronome-go/commit/8f520e12c7ec2c2e2ca60f5af5ce9274ce401f75))
* daily recurrence frequency for recurring commits ([8161b0f](https://github.com/Metronome-Industries/metronome-go/commit/8161b0fa5845caa52d7b25a29c0b2b0115e62294))
* Docs: Update v1.yml ([a28b38e](https://github.com/Metronome-Industries/metronome-go/commit/a28b38e0ed37fbef90e2b20c2cf6d5bbc21c247a))
* Revert "[pgs] Remove `allow-subscriptions-custom-billing-anchor` and proration rounding feature flags" ([ba198f2](https://github.com/Metronome-Industries/metronome-go/commit/ba198f2d3db8a618ab88f8497abb0d1f1eb69c3d))
* Revert "Revert "[pgs] Remove `allow-subscriptions-custom-billing-anchor` and proration rounding feature flags"" ([7242ab1](https://github.com/Metronome-Industries/metronome-go/commit/7242ab122bf749da15711d26ffb0efccbbef5506))
* skip seat IDs from balances ([c22d8f4](https://github.com/Metronome-Industries/metronome-go/commit/c22d8f4d1a7031ddcc0a2deff86f4f098b1c8310))
* Update copy ([b659f05](https://github.com/Metronome-Industries/metronome-go/commit/b659f0587a3b982e9e7e0bcb6ec9ef101600dff9))


### Chores

* (internal) Add description for threshold balance specifiers fields ([601507c](https://github.com/Metronome-Industries/metronome-go/commit/601507c8440210f179e03e2382737adea93d49cb))


### Documentation

* add RPS limit and batch recommendation to addRate endpoint ([3f94488](https://github.com/Metronome-Industries/metronome-go/commit/3f94488bc916d84094e76e3d421a623acf211905))

## 3.7.0 (2026-05-29)

Full Changelog: [v3.6.0...v3.7.0](https://github.com/Metronome-Industries/metronome-go/compare/v3.6.0...v3.7.0)

### Features

* [LAUNCH-2814] editContract returns full edit in the response ([b85073f](https://github.com/Metronome-Industries/metronome-go/commit/b85073f19b5eefc0753076424c62a68d7f5a6710))
* [orch-1860] remove all deprecated `/payments/*` endpoints from API ([d457444](https://github.com/Metronome-Industries/metronome-go/commit/d457444a74d0511509178b31f0fc9c3c166d7d2a))
* create contract returns contract data ([60746bd](https://github.com/Metronome-Industries/metronome-go/commit/60746bd5ae437b9281bae9817350f14fcbbb214b))
* nikku-orch-1723-update-create-contract ([6d956ad](https://github.com/Metronome-Industries/metronome-go/commit/6d956ad12928dcf8502085c302eb5d8a608d517d))


### Chores

* (internal) Add threshold balance specifier to contract create & edit, package create and both contract and package retrievals ([c24ebac](https://github.com/Metronome-Industries/metronome-go/commit/c24ebac6b402705e6017dfbbee9ef7ebe7677635))

## 3.6.0 (2026-05-18)

Full Changelog: [v3.5.0...v3.6.0](https://github.com/Metronome-Industries/metronome-go/compare/v3.5.0...v3.6.0)

### Features

* [docs] fix typo in "Create a Contract" [1] page ([ffa3dd8](https://github.com/Metronome-Industries/metronome-go/commit/ffa3dd8487ba3d9200f72a7a20ecfeb041ea6f97))
* [orch-383] fix API docs for one-off payment-gated commits ([51b3858](https://github.com/Metronome-Industries/metronome-go/commit/51b3858be76090eff8b6062caedc770d3a2ebead))
* Add alert specifiers to contract create API ([595d958](https://github.com/Metronome-Industries/metronome-go/commit/595d958fc509c6cbc400cd11684caac1ad376eb2))
* add contract_id filter to list invoices endpoint ([0a6727e](https://github.com/Metronome-Industries/metronome-go/commit/0a6727eb2e0d55db6f6213cb61bdb7ba35f493c8))
* add invoice type filter for list invoices api ([e4fc335](https://github.com/Metronome-Industries/metronome-go/commit/e4fc335ae4565570f63b65be362eb5c4f6c6d260))
* Add list seat balances API endpoint to SDK ([71924d0](https://github.com/Metronome-Industries/metronome-go/commit/71924d019c02e83e1c5c132d04322b9c25f12500))
* Add regenerated_from_invoice_id to getInvoice response ([6f2a0df](https://github.com/Metronome-Industries/metronome-go/commit/6f2a0df4a32614d882248c0d001cc8bbdd93193d))
* Add sql_breakdown_granularity flag to product create/edit ([2b6b1f1](https://github.com/Metronome-Industries/metronome-go/commit/2b6b1f17116edfccdeba3be3cc90c953d1570531))
* added custom fields to create contract with package ([c31b5ef](https://github.com/Metronome-Industries/metronome-go/commit/c31b5efe6bf72d1f8b92c32b7396f92220399141))
* **client:** optimize json encoder for internal types ([2b37b46](https://github.com/Metronome-Industries/metronome-go/commit/2b37b46d82d76a893ea8f4fb22498b14392e3499))
* doc updates ([c657bef](https://github.com/Metronome-Industries/metronome-go/commit/c657bef018afeb6d68fc99689a8208fdc7ec112f))
* **go:** add default http client with timeout ([be6190f](https://github.com/Metronome-Industries/metronome-go/commit/be6190f4440465466105d9978aceecf231849a0f))
* Limit spend breakdown/seat balances to 100 vals ([959fb40](https://github.com/Metronome-Industries/metronome-go/commit/959fb40ace3f1f19eef5fc5b194cb1903e1e0125))
* Pranadreddy/launch 2486 remove dead billing anchor date field from api ([e2a87f6](https://github.com/Metronome-Industries/metronome-go/commit/e2a87f66c77d5d3a4f23948dc533cf9f3adb9130))
* support setting headers via env ([cb8900b](https://github.com/Metronome-Industries/metronome-go/commit/cb8900b5bfb0b464f556fc39aaa4a64cc307dd85))
* Update stainless.yml to include Java configuration logic ([15f13da](https://github.com/Metronome-Industries/metronome-go/commit/15f13dabec6447c43579975aa3fe4da6863dc586))
* wip ([6d273c5](https://github.com/Metronome-Industries/metronome-go/commit/6d273c5c857526a68514fcf377afdda2c3ed39ae))


### Bug Fixes

* add archived_at to Credit schema (parity with Commit) ([03c75a1](https://github.com/Metronome-Industries/metronome-go/commit/03c75a12821320b0b4875724b71b7a2f337260c8))
* **go:** avoid panic when http.DefaultTransport is wrapped ([ca6088a](https://github.com/Metronome-Industries/metronome-go/commit/ca6088a6af40f737fbeeba55ae7dce34fb0d3bcb))


### Chores

* avoid embedding reflect.Type for dead code elimination ([d2891c3](https://github.com/Metronome-Industries/metronome-go/commit/d2891c3a7a43519dac173e4d93846e1685adecb2))
* configure new SDK language ([b805467](https://github.com/Metronome-Industries/metronome-go/commit/b805467d756ab668045a98a8faadc2f6b5b98364))
* configure new SDK language ([5f5c5e9](https://github.com/Metronome-Industries/metronome-go/commit/5f5c5e9483ef4a43f03fbe6487248f017e4b6c50))
* configure new SDK language ([21dd6a6](https://github.com/Metronome-Industries/metronome-go/commit/21dd6a6f8a237cc27f7537b0e6dc154eacbbbf21))
* configure new SDK language ([2fa92c2](https://github.com/Metronome-Industries/metronome-go/commit/2fa92c211c95d76de4967ab238178be946486d8b))
* **internal:** more robust bootstrap script ([15e8038](https://github.com/Metronome-Industries/metronome-go/commit/15e80382b668998a6b9e4b4308055c1f369185b4))
* redact api-key headers in debug logs ([30461db](https://github.com/Metronome-Industries/metronome-go/commit/30461db4f112969183edb1898f6aca25602fe8c6))

## 3.5.0 (2026-04-18)

Full Changelog: [v3.4.0...v3.5.0](https://github.com/Metronome-Industries/metronome-go/compare/v3.4.0...v3.5.0)

### Features

* add override created at in api responses ([63fd5e1](https://github.com/Metronome-Industries/metronome-go/commit/63fd5e1f80f7c9de31461c52a35afc2644ddad91))
* add override created at in api responses ([80125df](https://github.com/Metronome-Industries/metronome-go/commit/80125df8db3f434428a22e5d1db5874502076d3c))
* Add recurring_commit_ids and remove recurring_credit_ids from api ([d83ebe0](https://github.com/Metronome-Industries/metronome-go/commit/d83ebe04cd0ac70e6390cd13e9017241aab922a8))
* Docs: Dd/update balance guides ([56c8e8c](https://github.com/Metronome-Industries/metronome-go/commit/56c8e8c29f8e75ab3117d361cc69d3044dc75248))
* Enable OIDC auth for npm publisher ([14ce2d3](https://github.com/Metronome-Industries/metronome-go/commit/14ce2d33c0c4419df8bb113e4366503c0fa2e8ce))
* External fixes for rollover credits ([f216357](https://github.com/Metronome-Industries/metronome-go/commit/f216357cef812a47ec6c52863f0de14b735c5c7a))
* Fully document CreditAdd/CreditUpdate fields in API spec ([1eb4554](https://github.com/Metronome-Industries/metronome-go/commit/1eb4554aedd34369a1c9de83c05c10b2df916cb1))
* **internal:** support comma format in multipart form encoding ([8c29ce5](https://github.com/Metronome-Industries/metronome-go/commit/8c29ce5e151a72f0f354be4eaeac8fe5a740b52e))
* Map missing `contract_name` when returning Packages ([c8bd466](https://github.com/Metronome-Industries/metronome-go/commit/c8bd46642a39dea87820063db217d1f7804ba99c))
* **ORCH-1361:** add priority to threshold commit OpenAPI schemas ([f938913](https://github.com/Metronome-Industries/metronome-go/commit/f938913b982abd95efb095f188bb72a8751b0b43))
* ORCH-1410: Add discount_configuration to POST v2/contracts/edit ([2da9383](https://github.com/Metronome-Industries/metronome-go/commit/2da93834bc6c9dcfb6f9a0914a07019e7cfbaf09))
* remove dead field, pipe day through to MRI, return day when get package ([18ddc04](https://github.com/Metronome-Industries/metronome-go/commit/18ddc04a88100c67d564a33b32a1e7b22c775303))
* Support nullable discount fraction on contract update inputs ([5880125](https://github.com/Metronome-Industries/metronome-go/commit/58801251fe86bc23d6313ffabd90d72b7cfa5aa9))


### Bug Fixes

* fix issue with unmarshaling in some cases ([f41988a](https://github.com/Metronome-Industries/metronome-go/commit/f41988a5db0380a83848fbc0feeaccb94749e906))
* prevent duplicate ? in query params ([ed3c4ab](https://github.com/Metronome-Industries/metronome-go/commit/ed3c4abf627ee8f66acab6e4c835f936aa5d8021))


### Chores

* **ci:** skip lint on metadata-only changes ([ad29064](https://github.com/Metronome-Industries/metronome-go/commit/ad29064e4c3da56d32c68e13603f86a5386b96c4))
* **ci:** support opting out of skipping builds on metadata-only commits ([dd92c40](https://github.com/Metronome-Industries/metronome-go/commit/dd92c40d29f7ae7584e365b7b42a49402136cb7c))
* **client:** fix multipart serialisation of Default() fields ([6a261a7](https://github.com/Metronome-Industries/metronome-go/commit/6a261a71d33d6344ffae208e4273e2032371daf0))
* **internal:** support default value struct tag ([73e2af9](https://github.com/Metronome-Industries/metronome-go/commit/73e2af93b528ceba577778f02ebbf89b14a81c58))
* **internal:** tweak CI branches ([9cba72d](https://github.com/Metronome-Industries/metronome-go/commit/9cba72dd19199856a3f996b6cbe3b30bcc4428f4))
* **internal:** update gitignore ([cdd9101](https://github.com/Metronome-Industries/metronome-go/commit/cdd9101b19c689cb055d1ce514a0bf50c3a5bb2b))
* remove unnecessary error check for url parsing ([45bf968](https://github.com/Metronome-Industries/metronome-go/commit/45bf9680a247caf9f687c20a882b055170def9a5))
* **tests:** bump steady to v0.19.4 ([360824f](https://github.com/Metronome-Industries/metronome-go/commit/360824faa84531588792e4e76cec7a26fbccda9a))
* **tests:** bump steady to v0.19.5 ([81008a7](https://github.com/Metronome-Industries/metronome-go/commit/81008a7cd8dfb31c7870eaaff6803902a8bcf8a9))
* **tests:** bump steady to v0.19.6 ([96d7298](https://github.com/Metronome-Industries/metronome-go/commit/96d72982bccd9a4e94296c2c2f8930abd9f5486c))
* **tests:** bump steady to v0.19.7 ([85267de](https://github.com/Metronome-Industries/metronome-go/commit/85267defc2508f9eef698928205568b2f82c30ed))
* **tests:** bump steady to v0.20.1 ([2edfa64](https://github.com/Metronome-Industries/metronome-go/commit/2edfa64eb90d7d39ea5f757a11589976d0b868ca))
* **tests:** bump steady to v0.20.2 ([2e40bd9](https://github.com/Metronome-Industries/metronome-go/commit/2e40bd93d92a32eb963b87c8226bef38831c619e))
* **tests:** bump steady to v0.22.1 ([e001baa](https://github.com/Metronome-Industries/metronome-go/commit/e001baa3fcbeaa4bed94276cfbb2767f5d536359))
* update docs for api:"required" ([5cc02f8](https://github.com/Metronome-Industries/metronome-go/commit/5cc02f83d52806a4f65bc865d6d735999f2bb3ac))


### Refactors

* **tests:** switch from prism to steady ([cf7b341](https://github.com/Metronome-Industries/metronome-go/commit/cf7b34113266de47361a4efabfc9b3456e018b06))

## 3.4.0 (2026-03-10)

Full Changelog: [v3.3.0...v3.4.0](https://github.com/Metronome-Industries/metronome-go/compare/v3.3.0...v3.4.0)

### Features

* (docs): update documentation for /usage/groups ([d52bbb3](https://github.com/Metronome-Industries/metronome-go/commit/d52bbb34bb4f1c4ae44b12bbd4b6f4e6f6397d11))
* Add archive_billing_configurations endpoint ([2ea4324](https://github.com/Metronome-Industries/metronome-go/commit/2ea43249743f0feb914bba553e38c25f059df47c))
* Enable rollover fraction on credits ([b0f8c9f](https://github.com/Metronome-Industries/metronome-go/commit/b0f8c9f46a50c8526db50bb1b71114124df7de25))


### Bug Fixes

* fix request delays for retrying to be more respectful of high requested delays ([6cca086](https://github.com/Metronome-Industries/metronome-go/commit/6cca08669cf013cb0839b154f8d2b5f00699f66d))


### Chores

* **ci:** skip uploading artifacts on stainless-internal branches ([98f8f2f](https://github.com/Metronome-Industries/metronome-go/commit/98f8f2fbea212314a650c71ada697c567757336e))
* **internal:** minor cleanup ([eb19008](https://github.com/Metronome-Industries/metronome-go/commit/eb1900873974538a54895c02deaf048241057b7b))
* **internal:** use explicit returns ([cc43802](https://github.com/Metronome-Industries/metronome-go/commit/cc438023d3bd7ad26b03e1cbbcf386ff8500861f))
* **internal:** use explicit returns in more places ([dd3b1a4](https://github.com/Metronome-Industries/metronome-go/commit/dd3b1a40cfffab53e711f9ea6a714a8fccd1dc92))
* **test:** do not count install time for mock server timeout ([0da6667](https://github.com/Metronome-Industries/metronome-go/commit/0da6667d1b3296ff03c079235b65b661a83e7f8f))

## 3.3.0 (2026-03-03)

Full Changelog: [v3.2.0...v3.3.0](https://github.com/Metronome-Industries/metronome-go/compare/v3.2.0...v3.3.0)

### Features

* Skip stainless for non-GA's minimum config ([8bca505](https://github.com/Metronome-Industries/metronome-go/commit/8bca505a2ec7c9490944a77ccaa3cb54b96151a1))

## 3.2.0 (2026-03-02)

Full Changelog: [v3.1.0...v3.2.0](https://github.com/Metronome-Industries/metronome-go/compare/v3.1.0...v3.2.0)

### Features

* [ORCH-1333] removes AVALARA enum value from PaymetGateConfig ([91dcb08](https://github.com/Metronome-Industries/metronome-go/commit/91dcb088e6e38bcbf807506f74d778261fdbd3f1))
* Add minimum config to percentage and tiered percentage overwrites ([5a8e4ab](https://github.com/Metronome-Industries/metronome-go/commit/5a8e4ab76d6c1a502c25ee675aaf3b39708e80fb))
* **api:** add minimum_config to rates/commits, specialized override tier types ([0357182](https://github.com/Metronome-Industries/metronome-go/commit/03571829ebd36aa7741521a3d798051b0fe541bc))
* **api:** add subscription_id field to invoice line items ([d1f69ff](https://github.com/Metronome-Industries/metronome-go/commit/d1f69ff52ae701593ff67131eacf93a4d650dd8a))
* **api:** remove priority parameter and response field from contracts ([d51cdfd](https://github.com/Metronome-Industries/metronome-go/commit/d51cdfd4205ce5e6d85faf46b1a82c6569f094f9))
* **api:** support compound group keys in `v1/usage/groups` endpoint ([56e4cef](https://github.com/Metronome-Industries/metronome-go/commit/56e4cefbd7169ced14b35f3d2c8af11eb0b09bd1))
* update stainless sdk to include new package endpoints ([dcdbe81](https://github.com/Metronome-Industries/metronome-go/commit/dcdbe8190ad377f13af187bd4c51165f94935508))


### Bug Fixes

* allow canceling a request while it is waiting to retry ([d023bb1](https://github.com/Metronome-Industries/metronome-go/commit/d023bb1f02a858b832dd17f93f02c21f536d39c6))
* **encoder:** correctly serialize NullStruct ([ab630bc](https://github.com/Metronome-Industries/metronome-go/commit/ab630bccd55f4ff640dc3b64bc8f50fb6851f79e))


### Chores

* **ci:** add build step ([6bce6b4](https://github.com/Metronome-Industries/metronome-go/commit/6bce6b4149a9e3eb9fe79d2214eb33f93cb0962c))
* configure new SDK language ([3ff14f8](https://github.com/Metronome-Industries/metronome-go/commit/3ff14f8c916a53c30e591fbfba725ce3e56349a6))
* **docs:** add missing descriptions ([ba24ae9](https://github.com/Metronome-Industries/metronome-go/commit/ba24ae95b85aacee84e1db3a2c5c12e38fcb31a1))
* **internal:** move custom custom `json` tags to `api` ([766f7f9](https://github.com/Metronome-Industries/metronome-go/commit/766f7f968b6a9aebd198a205f9f6250760ca6a75))
* **internal:** regenerate SDK with no functional changes ([d37bacc](https://github.com/Metronome-Industries/metronome-go/commit/d37baccc13469e164195d03932c0f2a5f0c95e24))
* **tests:** add netsuite test case to customer billing configurations ([50cfb72](https://github.com/Metronome-Industries/metronome-go/commit/50cfb72f24257437b7b00f148e1fef13c61bf576))
* update mock server docs ([1d532f0](https://github.com/Metronome-Industries/metronome-go/commit/1d532f08029451ba1e8eeb3fce7dce7fe9ed7610))

## 3.1.0 (2026-02-04)

Full Changelog: [v3.0.0...v3.1.0](https://github.com/Metronome-Industries/metronome-go/compare/v3.0.0...v3.1.0)

### Features

* Add `exclude` field to commit and override specifiers shape in the API ([564e89c](https://github.com/Metronome-Industries/metronome-go/commit/564e89c40a390b402f3a63cf39a65d5f610a0685))
* **api:** Add getNetBalance endpoint ([fe64a3f](https://github.com/Metronome-Industries/metronome-go/commit/fe64a3ff3e21b875ab2ab9140e6499475c714bf6))
* bump schema version and update code to support TieredPercentage rate ([2efff39](https://github.com/Metronome-Industries/metronome-go/commit/2efff3942c7aa6b2c222a604bb13676c54b33353))
* **client:** add a convenient param.SetJSON helper ([787623d](https://github.com/Metronome-Industries/metronome-go/commit/787623d3b6ad217a83cc4d350d9cd21321ce1156))
* Expose add revenue config in edit contract api ([0b19f08](https://github.com/Metronome-Industries/metronome-go/commit/0b19f08b3988c00437892ea5299182509065313e))
* release account hierarchy ([2c58bc0](https://github.com/Metronome-Industries/metronome-go/commit/2c58bc04d11f5b8b16c666047b0f288f9cd43b2e))
* update api to allow editing net payment terms ([1345835](https://github.com/Metronome-Industries/metronome-go/commit/1345835f4b001e7101bd69a25a8ac35986852d6e))


### Bug Fixes

* **docs:** fix mcp installation instructions for remote servers ([17e0121](https://github.com/Metronome-Industries/metronome-go/commit/17e01210d8c6b0dd2cdc2226f8921a39c79b0cbf))


### Documentation

* Update package docs for GA ([154f298](https://github.com/Metronome-Industries/metronome-go/commit/154f298ee2a3d9faa616f6de367a50057fe5d4a4))

## 3.0.0 (2026-01-17)

Full Changelog: [v2.2.0...v3.0.0](https://github.com/Metronome-Industries/metronome-go/compare/v2.2.0...v3.0.0)

### Features

* [ORCH-739] expose rev rec data in api ([22167bf](https://github.com/Metronome-Industries/metronome-go/commit/22167bf12eaa17f39a6d87e2227a9daa5deaa73f))
* [ORCH-739] expose rev rec data in api ([56a9481](https://github.com/Metronome-Industries/metronome-go/commit/56a94814f366594e1d845d9f4a9b638e813e7f55))
* add recurring commit ID and subscription config to commit/credit response schema ([b0de9c2](https://github.com/Metronome-Industries/metronome-go/commit/b0de9c2df889154157b2493a71f4c4457862457a))
* Add support for custom fields on package terms ([701cba0](https://github.com/Metronome-Industries/metronome-go/commit/701cba015fa7783a17e94917270709015b6eab5b))
* remove use list prices config in requests and responses ([06478ba](https://github.com/Metronome-Industries/metronome-go/commit/06478ba7646d390c12c753fb2aa8781e331e5600))
* Revert [ORCH-739] expose rev rec data in api ([fb10c0d](https://github.com/Metronome-Industries/metronome-go/commit/fb10c0da3ab8bcc8bb49bad95cbe74a9a3ca5e29))


### Bug Fixes

* **client:** properly marshal embedded structs ([6128b68](https://github.com/Metronome-Industries/metronome-go/commit/6128b68fd00fc1e543b25567e75575e4bb79eeb8))
* **docs:** add missing pointer prefix to api.md return types ([88722d3](https://github.com/Metronome-Industries/metronome-go/commit/88722d3bed2f3a3c1d87db040220d48da1ef1262))


### Chores

* **internal:** codegen related update ([c716016](https://github.com/Metronome-Industries/metronome-go/commit/c71601666906633f65f0d136a75b102c39faa00c))
* **internal:** update `actions/checkout` version ([6043110](https://github.com/Metronome-Industries/metronome-go/commit/6043110bb5e77efc0e88eb37e10ca0d89cf527e4))


### Documentation

* prominently feature MCP server setup in root SDK readmes ([f6b16ba](https://github.com/Metronome-Industries/metronome-go/commit/f6b16bac76d86899f03dcf22aad488783a40e8a6))

## 2.2.0 (2025-12-18)

Full Changelog: [v2.1.0...v2.2.0](https://github.com/Metronome-Industries/metronome-go/compare/v2.1.0...v2.2.0)

### Features

* [ORCH-605] uses x-mint groups to enable conditional rendering of gated revenue system config apis ([ff6a8ae](https://github.com/Metronome-Industries/metronome-go/commit/ff6a8ae713463ce2acbb394af776151bed0fb694))
* [ORCH-752] Update contract creation endpoints to allow setting revenue system configuration ([3582322](https://github.com/Metronome-Industries/metronome-go/commit/35823220e6f1f67c338ef8d76c8ddac258c07178))
* Add `commit_transactions` to the body of `/upsertAvalaraCredentials` endpoint ([9073fb5](https://github.com/Metronome-Industries/metronome-go/commit/9073fb5dc241bc0f89ac929724457d3f47e0a0fe))
* Add `seat_filter` field to creation request and response parameters of the alert object ([42311d8](https://github.com/Metronome-Industries/metronome-go/commit/42311d819fdef7ae623d095b23cb3af0f388bb86))
* add quantity to plan pricing adjustment response ([f253c42](https://github.com/Metronome-Industries/metronome-go/commit/f253c427dad703c5a1f5f1afdac1ee246b851e27))
* adds external_payment_id to ExternalInvoice ([8c9b2ed](https://github.com/Metronome-Industries/metronome-go/commit/8c9b2ed4672473bed3136b980a6786e231cb2858))
* **encoder:** support bracket encoding form-data object members ([5ddf8da](https://github.com/Metronome-Industries/metronome-go/commit/5ddf8da62320048f7b5f057ae4451b11261fd517))
* everything ([14454e0](https://github.com/Metronome-Industries/metronome-go/commit/14454e0d904f9a0c5ed2f847dbda57a7440fda1b))
* GET-6845 get openapi specs ready for GA ([fb2d116](https://github.com/Metronome-Industries/metronome-go/commit/fb2d11643548c3be5b3147b662276a279ccc4547))
* include aggregation BM info from searchEvents ([f07324a](https://github.com/Metronome-Industries/metronome-go/commit/f07324abe2d79315f396146fe1d6490bc3edf541))
* ORCH-833/948/946/947 - updated the API to accept aws_customer_account_id all gated behind a feature flag ([f8e6340](https://github.com/Metronome-Industries/metronome-go/commit/f8e6340a080882d77ae7f531ff828ecd29b69a44))
* remove beta language, FF, stainless skip ([56b1795](https://github.com/Metronome-Industries/metronome-go/commit/56b1795099ddf0f1ae56b492310275496216ae98))
* Return values for set customer billing configuration endpoint ([26d5802](https://github.com/Metronome-Industries/metronome-go/commit/26d58021d59fa768a619f5edce41127cf0067351))
* update create alert api to allow LowRemainingSeatBalanceReached alert ([ad71080](https://github.com/Metronome-Industries/metronome-go/commit/ad71080e4e289f17e6ff42f9e0ae8855936dbce3))


### Bug Fixes

* **client:** correctly specify Accept header with */* instead of empty ([ff7698b](https://github.com/Metronome-Industries/metronome-go/commit/ff7698b7d24a85daa80c3b68e8cdd8b331cf8516))
* **mcp:** correct code tool API endpoint ([ecb92c5](https://github.com/Metronome-Industries/metronome-go/commit/ecb92c5fdaaded0539cc5bc3efcb368ac1303bdf))
* rename param to avoid collision ([d3a27cd](https://github.com/Metronome-Industries/metronome-go/commit/d3a27cd7013252584a70f8af3c08a9fce5f306ed))


### Chores

* add float64 to valid types for RegisterFieldValidator ([af1a7d8](https://github.com/Metronome-Industries/metronome-go/commit/af1a7d8e7d6d4590ff38f40dda255db52b6e3079))
* bump gjson version ([46e4868](https://github.com/Metronome-Industries/metronome-go/commit/46e4868d10829fa2e2735ad763bb9809140d6b5d))
* elide duplicate aliases ([4134c39](https://github.com/Metronome-Industries/metronome-go/commit/4134c39e8273d0f1b8509bbd9e634c972345cf0f))
* fix empty interfaces ([1e2502f](https://github.com/Metronome-Industries/metronome-go/commit/1e2502f0224493ff4c5b10fcd691f5ffcab538ba))
* **internal:** codegen related update ([40ff790](https://github.com/Metronome-Industries/metronome-go/commit/40ff7903d3f5fc72514c7120561b1cbcc13c3270))
* **internal:** grammar fix (it's -&gt; its) ([479312d](https://github.com/Metronome-Industries/metronome-go/commit/479312de554bdaea2ba5b64fa578dde17baf4e5c))


### Documentation

* document missing fields for schemas related to recurring credits and commits ([2dea15c](https://github.com/Metronome-Industries/metronome-go/commit/2dea15c761de5eee8087af0a2feb5b3b4ed9337e))

## 2.1.0 (2025-10-31)

Full Changelog: [v2.0.0...v2.1.0](https://github.com/Metronome-Industries/metronome-go/compare/v2.0.0...v2.1.0)

### Features

* [ORCH-282] plumb `payment_method_id` to the payment gateway object ([a0e3d05](https://github.com/Metronome-Industries/metronome-go/commit/a0e3d057e81046bfdb25dca6f0606a16be2a1045))
* [ORCH-797] add billing_provider_error to invoice.external_invoice ([1912d1c](https://github.com/Metronome-Industries/metronome-go/commit/1912d1c206d2be8f2ecd0a5a6c8967b38e992f07))
* Add avalara creds + billing provider APIs to SDK. Add avalara creds API to docs. ([d418a60](https://github.com/Metronome-Industries/metronome-go/commit/d418a60052ba82cf9def540485d0d6c61c0845ca))
* add beta tag to stripe auto charge items ([7d5f632](https://github.com/Metronome-Industries/metronome-go/commit/7d5f632c0d85ca0bb487edfd18acfaea78598a51))
* add exclude_zero_balances field behind a FF for anthropic ([54db2b5](https://github.com/Metronome-Industries/metronome-go/commit/54db2b5ca3d2b13df8867e7a4be163f56528fbb5))
* add METRONOME to BillingProvider type ([b7d50fb](https://github.com/Metronome-Industries/metronome-go/commit/b7d50fb5fc1f044f5695f0a7ebdaa8c61f185694))
* docs(api) Documentation for seat-based subscription linked recurring commits beta release ([0511bc4](https://github.com/Metronome-Industries/metronome-go/commit/0511bc4acf8e9cfdc271f52e6571567143af853a))
* ignore_duplicates ([1c418c0](https://github.com/Metronome-Industries/metronome-go/commit/1c418c0f2d749930104972b9203878ff2c4c57ba))
* internal: moving plans docs to deprecated section of new docs site ([2d4bde1](https://github.com/Metronome-Industries/metronome-go/commit/2d4bde1bc61b962f51fb1f3f9ed081956dedb927))
* not ready for review ([12ced9f](https://github.com/Metronome-Industries/metronome-go/commit/12ced9f98d31bf9d5414d038148b9d21193bb811))
* not ready for review ([8ca4e8c](https://github.com/Metronome-Industries/metronome-go/commit/8ca4e8c4cf7e7106eef8072d0139f012b5ac8698))
* Relax requirement on customer level commits for invoice_contract_id if do_not_invoice is set to true ([c56d159](https://github.com/Metronome-Industries/metronome-go/commit/c56d159cab9959c96490ca83d173c694881f5b6d))
* update get customer alerts api to include low seat balance type ([f19970a](https://github.com/Metronome-Industries/metronome-go/commit/f19970a1216b8edced6c5b4fff8c185763877cba))


### Bug Fixes

* **api:** Make id field required in /v2/notifications/edit ([5d66e21](https://github.com/Metronome-Industries/metronome-go/commit/5d66e21bbd891cdcd382e2fb55d6e50f52bdb13c))


### Chores

* **api:** Note SQL BM is not supported in previewCustomerEvents description ([48942d0](https://github.com/Metronome-Industries/metronome-go/commit/48942d046bc05aaeb3ff8755504b557b0afc0f6d))


### Documentation

* add migrate amendments to edits page ([56f0192](https://github.com/Metronome-Industries/metronome-go/commit/56f01928cf922e71444dd9c0869821370e47c78c))

## 2.0.0 (2025-10-16)

Full Changelog: [v1.0.0...v2.0.0](https://github.com/Metronome-Industries/metronome-go/compare/v1.0.0...v2.0.0)

### ⚠ BREAKING CHANGES

* **api:** Remove customer_id from preview events payload
* **api:** in getEditHistory endpoint, commit invoice schedule amount, unit price, and quantity are now optional values
* **api:** Added optional archive_filter param to /notifications/offset/list endpoint

### Features

* Add empty handler for cancelPayment ([1834ac9](https://github.com/Metronome-Industries/metronome-go/commit/1834ac98562bfafc6eccf6f4f791a76aaa810b73))
* Add payment + billing invoice APIs to the API reference docs ([fb13dc3](https://github.com/Metronome-Industries/metronome-go/commit/fb13dc37da99261ae231ec58ffaf733ce4732cbf))
* Add payment APIs to the SDK ([647ae25](https://github.com/Metronome-Industries/metronome-go/commit/647ae25a09610df7eea5db4f185ce8493f29d62d))
* **api:** add billing_periods to Subscription ([80bd971](https://github.com/Metronome-Industries/metronome-go/commit/80bd971036161ab8bb6e6bf088d94d747ac87f48))
* **api:** add new payments/attempt v1 api endpoint ([6c97f01](https://github.com/Metronome-Industries/metronome-go/commit/6c97f01f81336fb2182407e782044fe10642aeb7))
* **api:** Added optional archive_filter param to /notifications/offset/list endpoint ([2db1f6d](https://github.com/Metronome-Industries/metronome-go/commit/2db1f6d204620ad0126a3f4e60dc9a4fa6d21fd8))
* **api:** Remove customer_id from preview events payload ([2ff7b35](https://github.com/Metronome-Industries/metronome-go/commit/2ff7b35911be9f088a3359168c43b89f802cf617))
* Bump graphql version and fix type errors ([c7bbcf9](https://github.com/Metronome-Industries/metronome-go/commit/c7bbcf961a1b77b0c3012199a88dbf46eb0f06a2))
* elia/orch 128 add external apis for payments ([884fa27](https://github.com/Metronome-Industries/metronome-go/commit/884fa2772ef56f6f31bc7fbf31372fdef3fe66c4))
* feat(api):Allow clients retrieve archived config via `/notifications/get` ([bb1bffa](https://github.com/Metronome-Industries/metronome-go/commit/bb1bffa5bf8081a0dd15dbb8701f548044b44fca))
* internal: releasing x-mint ([aa02da7](https://github.com/Metronome-Industries/metronome-go/commit/aa02da7cfaaecb71aba019c0e513f9d89347921d))
* internal: Skip retrieve_pdf API SDK tests ([a201c80](https://github.com/Metronome-Industries/metronome-go/commit/a201c80a4152b5a0a7b6bf38ccdc2858f4cd04ec))
* internal(docs): adding confluent endpoints ([9ed243a](https://github.com/Metronome-Industries/metronome-go/commit/9ed243a03ff5bd6497496e696a99ae768a860283))
* LAUNCH-516 add getSubscriptionSeatsScheduleHistory api ([d4f435f](https://github.com/Metronome-Industries/metronome-go/commit/d4f435fd70b1d20d79b41f75ed4629d62488ec45))
* rename getSubscriptionSeatsScheduleHistory to getSubscriptionSeatsHistory ([491fe0f](https://github.com/Metronome-Industries/metronome-go/commit/491fe0f2e32f13e454321a08a056165ce9bf223f))
* Return array of invoices instead of single invoice and handle multipl… ([bc0f5e2](https://github.com/Metronome-Industries/metronome-go/commit/bc0f5e21e88f905e3a3185bcca9abfb3608b6183))
* Set up contract get and create with new AH info ([5b01c73](https://github.com/Metronome-Industries/metronome-go/commit/5b01c73254003e7761d115369bbee69dba3809e6))
* update api docs ([af71781](https://github.com/Metronome-Industries/metronome-go/commit/af71781945d44bbfe911492ccab8e95c880188c0))


### Bug Fixes

* **api:** in getEditHistory endpoint, commit invoice schedule amount, unit price, and quantity are now optional values ([1768ad4](https://github.com/Metronome-Industries/metronome-go/commit/1768ad4120f8439f4762833aeda31a93ef9cd891))
* bugfix for setting JSON keys with special characters ([4d23ab2](https://github.com/Metronome-Industries/metronome-go/commit/4d23ab2de34f833cf346f37ddb57fb7f29f5e9b1))
* LAUNCH-1130 remove min and max in api spec for better valiation error message ([1744183](https://github.com/Metronome-Industries/metronome-go/commit/1744183e88c697165f820df0dee5913f43844f5f))
* use slices.Concat instead of sometimes modifying r.Options ([a7a98fd](https://github.com/Metronome-Industries/metronome-go/commit/a7a98fd2bc7038683b60247d6c0cc0a26451183f))


### Chores

* bump minimum go version to 1.22 ([ecf5220](https://github.com/Metronome-Industries/metronome-go/commit/ecf522089b64aade1c708be90f7edc3728afaf83))
* do not install brew dependencies in ./scripts/bootstrap by default ([cf01d47](https://github.com/Metronome-Industries/metronome-go/commit/cf01d4722bbe3547eafdf8d915a2ba8f761ca9ed))
* update more docs for 1.22 ([df56a50](https://github.com/Metronome-Industries/metronome-go/commit/df56a50627ba190d00aee601123d5b720bfd2d29))

## 1.0.0 (2025-09-15)

Full Changelog: [v0.3.0...v1.0.0](https://github.com/Metronome-Industries/metronome-go/compare/v0.3.0...v1.0.0)

### ⚠ BREAKING CHANGES

* **api:** add pagination support to multiple endpoints - Added pagination to CustomerList, AlertList, InvoiceList, CommitList, CreditList, CreditGrantList, CustomerAlerts, UsageList, CustomFields list, and ContractListBalances endpoints.
* **api:** enhance subscriptions and commits/credits - Added Individual enum to SubscriptionConfig and rate_type enums to UpdateCredit/UpdateCommit.
* **go-sdk:** migrate to V2 code generator - Migrated Go SDK to V2 code generator with improved type safety, better error handling, and enhanced struct generation. Existing Go SDK integrations will require updates to new method signatures and package structure. See our Migration Guide for detailed step-by-step instructions.
* **api:** add comprehensive shared types to SDK - Added 34 new shared types including BaseThresholdCommit, BaseUsageFilter, Commit, CommitHierarchyConfiguration, CommitRate, CommitSpecifier, CommitSpecifierInput, Contract, ContractV2, ContractWithoutAmendments, Credit, CreditTypeData, Discount, EventTypeFilter, HierarchyConfiguration, ID, Override, OverrideTier, OverwriteRate, PaymentGateConfig, PaymentGateConfigV2, PrepaidBalanceThresholdConfiguration, PrepaidBalanceThresholdConfigurationV2, PropertyFilter, ProService, Rate, RecurringCommitSubscriptionConfig, ScheduledCharge, ScheduleDuration, SchedulePointInTime, SpendThresholdConfiguration, SpendThresholdConfigurationV2, Subscription, Tier, and UpdateBaseThresholdCommit.

### Features

* **api:** add archived_at field to CustomerBillingConfiguration ([c9e9fc1](https://github.com/Metronome-Industries/metronome-go/commit/c9e9fc1eb9a16656fb423fa81abc6e34b63bece5))
* **api:** add comprehensive shared types to SDK - Added 34 new shared types including BaseThresholdCommit, BaseUsageFilter, Commit, CommitHierarchyConfiguration, CommitRate, CommitSpecifier, CommitSpecifierInput, Contract, ContractV2, ContractWithoutAmendments, Credit, CreditTypeData, Discount, EventTypeFilter, HierarchyConfiguration, ID, Override, OverrideTier, OverwriteRate, PaymentGateConfig, PaymentGateConfigV2, PrepaidBalanceThresholdConfiguration, PrepaidBalanceThresholdConfigurationV2, PropertyFilter, ProService, Rate, RecurringCommitSubscriptionConfig, ScheduledCharge, ScheduleDuration, SchedulePointInTime, SpendThresholdConfiguration, SpendThresholdConfigurationV2, Subscription, Tier, and UpdateBaseThresholdCommit. ([c9e9fc1](https://github.com/Metronome-Industries/metronome-go/commit/c9e9fc1eb9a16656fb423fa81abc6e34b63bece5))
* **api:** add created_at field to Commit ([c9e9fc1](https://github.com/Metronome-Industries/metronome-go/commit/c9e9fc1eb9a16656fb423fa81abc6e34b63bece5))
* **api:** add customer billing configuration endpoints - Added set and retrieve endpoints for customer billing configurations. ([c9e9fc1](https://github.com/Metronome-Industries/metronome-go/commit/c9e9fc1eb9a16656fb423fa81abc6e34b63bece5))
* **api:** add pagination support to multiple endpoints - Added pagination to CustomerList, AlertList, InvoiceList, CommitList, CreditList, CreditGrantList, CustomerAlerts, UsageList, CustomFields list, and ContractListBalances endpoints. ([c9e9fc1](https://github.com/Metronome-Industries/metronome-go/commit/c9e9fc1eb9a16656fb423fa81abc6e34b63bece5))
* **api:** Add support for granular spend threshold alerts with group key filters. ([c9e9fc1](https://github.com/Metronome-Industries/metronome-go/commit/c9e9fc1eb9a16656fb423fa81abc6e34b63bece5))
* **api:** enhance subscriptions and commits/credits - Added Individual enum to SubscriptionConfig and rate_type enums to UpdateCredit/UpdateCommit. ([c9e9fc1](https://github.com/Metronome-Industries/metronome-go/commit/c9e9fc1eb9a16656fb423fa81abc6e34b63bece5))
* **go-sdk:** migrate to V2 code generator - Migrated Go SDK to V2 code generator with improved type safety, better error handling, and enhanced struct generation. Existing Go SDK integrations will require updates to new method signatures and package structure. See our Migration Guide for detailed step-by-step instructions. ([c9e9fc1](https://github.com/Metronome-Industries/metronome-go/commit/c9e9fc1eb9a16656fb423fa81abc6e34b63bece5))


### Bug Fixes

* close body before retrying ([c9e9fc1](https://github.com/Metronome-Industries/metronome-go/commit/c9e9fc1eb9a16656fb423fa81abc6e34b63bece5))


### Chores

* revert version bump ([1b6a079](https://github.com/Metronome-Industries/metronome-go/commit/1b6a079925f74d8c09f69f09d0ec1383c723583e))


### Documentation

* enhance API documentation - Added more detailed descriptions and styling improvements, and enhanced usage filter documentation with additional context. ([c9e9fc1](https://github.com/Metronome-Industries/metronome-go/commit/c9e9fc1eb9a16656fb423fa81abc6e34b63bece5))

## 0.3.0 (2025-08-15)

Full Changelog: [v0.2.0...v0.3.0](https://github.com/Metronome-Industries/metronome-go/compare/v0.2.0...v0.3.0)

### Features

* **api:** api update ([d30c144](https://github.com/Metronome-Industries/metronome-go/commit/d30c144e779a8bc7407a591b2a1e810af069ef69))
* **api:** api update ([a904d9b](https://github.com/Metronome-Industries/metronome-go/commit/a904d9b10def255f94a14e64942789b86da3adda))
* **api:** api update ([4379ffe](https://github.com/Metronome-Industries/metronome-go/commit/4379ffe729e150e5aa36fb4f1ece0f55e5ff0a43))
* **api:** api update ([7ccfa1e](https://github.com/Metronome-Industries/metronome-go/commit/7ccfa1e006cff51dcb9b901f9115c880e6f011ee))
* **api:** api update ([6798f94](https://github.com/Metronome-Industries/metronome-go/commit/6798f943df21319885d8ac5086a7693d6fad4915))
* **api:** api update ([3eb0762](https://github.com/Metronome-Industries/metronome-go/commit/3eb07629e2d510a1ddb3d25dccd9208e99dfe581))
* **api:** api update ([2de2d64](https://github.com/Metronome-Industries/metronome-go/commit/2de2d647abb73ea6717bdcbe0bb83fa98d19be8e))
* **api:** api update ([3fe3f12](https://github.com/Metronome-Industries/metronome-go/commit/3fe3f1233eb65546d34b5b02e777d80fe541df8c))
* **api:** api update ([975d16e](https://github.com/Metronome-Industries/metronome-go/commit/975d16eacd59efb6c190554f776381e85f6f61bf))
* **api:** api update ([2295bb0](https://github.com/Metronome-Industries/metronome-go/commit/2295bb01b55ce6f63cb20bd300d6a928764cc597))
* **api:** api update ([4546915](https://github.com/Metronome-Industries/metronome-go/commit/45469153a90e95b0b2fb7b31bed1c640dff29746))
* **client:** support optional json html escaping ([426d574](https://github.com/Metronome-Industries/metronome-go/commit/426d574f53b801db32918a754e0e4f552e2fc652))


### Chores

* **internal:** update comment in script ([81a55cf](https://github.com/Metronome-Industries/metronome-go/commit/81a55cf9239a18076ddf6e63b90ec9df490bb081))
* update @stainless-api/prism-cli to v5.15.0 ([5c0e8ce](https://github.com/Metronome-Industries/metronome-go/commit/5c0e8ce448842208ed2685fc6948fc7a4dcd83ac))

## 0.2.0 (2025-07-30)

Full Changelog: [v0.1.0...v0.2.0](https://github.com/Metronome-Industries/metronome-go/compare/v0.1.0...v0.2.0)

### Features
* **api:** Add support for spend threshold alerts for specific group keys. See [updated alert documentation](https://docs.metronome.com/manage-product-access/create-manage-alerts/#spend-alerts).
* **api:** Add support for recurring commits linked to subscriptions. See documentation for [hybrid billing models](https://docs.metronome.com/launch-guides/hybrid-business/#implement-a-hybrid-model-for-a-customer).
* **api:** Add support for new styles in embeddable dashboards.
* **api:** Add reference to contract on commit objects.

### Chores

* **docs:** Improved documentation.

## 0.1.0 (2025-07-24)

Full Changelog: [v0.1.0-beta.10...v0.1.0](https://github.com/Metronome-Industries/metronome-go/compare/v0.1.0-beta.10...v0.1.0)

### Features

* **api:** Allow for Pagination past empty pages ([dfff94d](https://github.com/Metronome-Industries/metronome-go/commit/dfff94dc6e5c630df25cf9a731dbaeac4acdd3b1))
* **api:** api update ([b19a2eb](https://github.com/Metronome-Industries/metronome-go/commit/b19a2ebc38deb5b44e09b7cc6185c610328be775))
* **api:** api update ([d2cbcc4](https://github.com/Metronome-Industries/metronome-go/commit/d2cbcc4445bc4a1fad5298b693ff455d9606c2fe))
* **api:** api update ([5e1d838](https://github.com/Metronome-Industries/metronome-go/commit/5e1d838dddee7780448312a27d40667dcfd13c90))
* **api:** api update ([40960be](https://github.com/Metronome-Industries/metronome-go/commit/40960be01fa60c5004ef175eb95c248f43fa163e))


### Bug Fixes

* **client:** process custom base url ahead of time ([f5b1bfc](https://github.com/Metronome-Industries/metronome-go/commit/f5b1bfc46f7a051a8e2c0ab58cc7ebe848021228))

## 0.1.0-beta.10 (2025-07-15)

Full Changelog: [v0.1.0-beta.9...v0.1.0-beta.10](https://github.com/Metronome-Industries/metronome-go/compare/v0.1.0-beta.9...v0.1.0-beta.10)

### Features

* **api:** Add Event Search API for finding events to match to customers and billable metrics ([25c419f](https://github.com/Metronome-Industries/metronome-go/commit/25c419f98a132a86d3231305d01e05b8283f2be2))
* **api:** add previewEvents API for generating draft invoices with provided events ([fe1821e](https://github.com/Metronome-Industries/metronome-go/commit/fe1821ef081398fcabf045d49f8118c8d5010a91))
* **api:** add support for Anrok and Precalculated tax types in payment gateway configuration ([64985e8](https://github.com/Metronome-Industries/metronome-go/commit/64985e8288143e110a600fb44a3662202f94bd20))
* **api:** add UUID format annotations to credit type IDs ([7697c03](https://github.com/Metronome-Industries/metronome-go/commit/7697c03b0d64bb0059808c7b1856bd4da7f04dac))
* **api:** add custom credit type support to prepaid balance thresholds ([4c11f2f](https://github.com/Metronome-Industries/metronome-go/commit/4c11f2fdb146d17523fc3997d0745f3c79af2abb))
* **api:** add contract priority field ([e62737e](https://github.com/Metronome-Industries/metronome-go/commit/e62737eadd941e1718a58f915bd3087715c40771))
* **api:** remove previewEvents API ([c959e5c](https://github.com/Metronome-Industries/metronome-go/commit/c959e5c6a2ea1b6bb2aa096c65b96449bf17d85b))
* **api:** add contract name update functionality to v2 contracts ([2e728fe](https://github.com/Metronome-Industries/metronome-go/commit/2e728fe262aa17188a99ac7a41d1dab8697ca58e))
* **api:** add hierarchy configuration to v1 contracts ([af56da3](https://github.com/Metronome-Industries/metronome-go/commit/af56da3d7231fe7cffb76b2048cf1ee84c947c3a))
* **api:** add hierarchy configuration to v2 contracts ([21433c2](https://github.com/Metronome-Industries/metronome-go/commit/21433c2f88155d470180c0f0126351f00e37142e))
* **api:** add shared type aliases for commit/credit types ([cfc1d4d](https://github.com/Metronome-Industries/metronome-go/commit/cfc1d4db02ff32e650b52382ec0911987a5e8051))
* **api:** remove shared type aliases for commit/credit types ([3019739](https://github.com/Metronome-Industries/metronome-go/commit/3019739253ba835e81e9c77bf39d4db031a73e9e))
* **api:** add contract hierarchy configuration to shared types ([d18807f](https://github.com/Metronome-Industries/metronome-go/commit/d18807f041b837a1afd9c1fb184ea48e1adfbc89))
* **api:** change recurring commit/credit access amount quantity field from required to optional ([1553750](https://github.com/Metronome-Industries/metronome-go/commit/1553750f458e67088a73c2f04453e49b9b5b8eb5))
* **api:** add sort parameter to credit grant list entries API ([7793347](https://github.com/Metronome-Industries/metronome-go/commit/77933470076683148375ee38bfd939875c411448))
* **client:** add debug log helper ([971b349](https://github.com/Metronome-Industries/metronome-go/commit/971b349c13b3876439f8e2e6bd5223b297223bee))


### Bug Fixes

* don't try to deserialize as json when ResponseBodyInto is []byte ([210d41d](https://github.com/Metronome-Industries/metronome-go/commit/210d41db721dc29e54a56566f3c3b839241de1a4))
* **pagination:** check if page data is empty in GetNextPage ([c9d18f6](https://github.com/Metronome-Industries/metronome-go/commit/c9d18f68935a58f68d2f6729a7502ed01740abd0))


### Chores

* **ci:** enable for pull requests ([3c45346](https://github.com/Metronome-Industries/metronome-go/commit/3c453464e971438bf4fa1b8d195656210fb230e7))
* **ci:** only run for pushes and fork pull requests ([3816420](https://github.com/Metronome-Industries/metronome-go/commit/3816420c2b5d9812ed3825c2639a93b38f769aa6))
* **internal:** fix lint script for tests ([1c082d2](https://github.com/Metronome-Industries/metronome-go/commit/1c082d27d54ee5bf85ec26c28759087cd4a4e551))
* lint tests ([6ffa076](https://github.com/Metronome-Industries/metronome-go/commit/6ffa0760ae9826b305a6d18d9f610767d7f41c55))
* lint tests in subpackages ([c53ee94](https://github.com/Metronome-Industries/metronome-go/commit/c53ee941bc29e4db429c3fa2117e8263eb9ca305))
* make go mod tidy continue on error ([6b9c643](https://github.com/Metronome-Industries/metronome-go/commit/6b9c64342d35d360bfe63c00fc53fe0a8ceb166d))

## 0.1.0-beta.9 (2025-05-30)

Full Changelog: [v0.1.0-beta.8...v0.1.0-beta.9](https://github.com/Metronome-Industries/metronome-go/compare/v0.1.0-beta.8...v0.1.0-beta.9)

### Features

* **api:** add subscription quantity history endpoint ([4f398e4](https://github.com/Metronome-Industries/metronome-go/commit/4f398e435024aa47ed9995adca9cd839efdd6631))
* **api:** api update ([8744d14](https://github.com/Metronome-Industries/metronome-go/commit/8744d14df97f945fc0bbf91d9d2bca361ec7ac6a))
* **api:** api update ([291390f](https://github.com/Metronome-Industries/metronome-go/commit/291390f64fe72cbb9360fcdefd5af271885aa776))
* **api:** api update ([2632d65](https://github.com/Metronome-Industries/metronome-go/commit/2632d6525af825275c4c73378332c0c46df90c22))
* **api:** api update ([aab00d9](https://github.com/Metronome-Industries/metronome-go/commit/aab00d979454d1c1125d4f853f7dccf7f0f7beed))
* **api:** api update ([753d192](https://github.com/Metronome-Industries/metronome-go/commit/753d192e78f89341cbbd08de5ffd9f1543feaab3))
* **api:** api update ([ef24354](https://github.com/Metronome-Industries/metronome-go/commit/ef24354543134ab6a34700ff16d0207d93f203b9))
* **api:** api update ([dfe0cd4](https://github.com/Metronome-Industries/metronome-go/commit/dfe0cd44cb6aefb76ba85e8300dcf65d7b4d1fed))
* **api:** api update ([63e0dd7](https://github.com/Metronome-Industries/metronome-go/commit/63e0dd739537d0bc3c2c505e3760a9dce3fbbd19))
* **api:** api update ([8965d2e](https://github.com/Metronome-Industries/metronome-go/commit/8965d2e53a8db7f456704442e1b359bd7f147d22))
* **api:** api update ([eb5afc5](https://github.com/Metronome-Industries/metronome-go/commit/eb5afc57b137b7bd0d77dc942b9b1beacf92e10b))
* **api:** rename get subscription quantity history to retrieve ([9a6896c](https://github.com/Metronome-Industries/metronome-go/commit/9a6896c948bb0af86432cc36e9d717cfe9877dac))


### Chores

* configure new SDK language ([244732e](https://github.com/Metronome-Industries/metronome-go/commit/244732e251e59ecf27317f3c63a9267746ef7fdb))
* **docs:** grammar improvements ([b64995d](https://github.com/Metronome-Industries/metronome-go/commit/b64995d32091dc9959f9aa59fa4f8e49ae3f0edc))
* improve devcontainer setup ([963976d](https://github.com/Metronome-Industries/metronome-go/commit/963976d16bc2994bc5f7df1ef22582fbc6015682))

## 0.1.0-beta.8 (2025-05-14)

Full Changelog: [v0.1.0-beta.7...v0.1.0-beta.8](https://github.com/Metronome-Industries/metronome-go/compare/v0.1.0-beta.7...v0.1.0-beta.8)

### Features

* **api:** api update ([237acdf](https://github.com/Metronome-Industries/metronome-go/commit/237acdfb7d104ab1df76c3f35affc33089155228))
* **api:** api update ([c265c6e](https://github.com/Metronome-Industries/metronome-go/commit/c265c6e41c305b471a29f4c72429f0d86970f126))
* **api:** api update ([96624bf](https://github.com/Metronome-Industries/metronome-go/commit/96624bfcc9715b8a03e761df86e826a76810f43e))
* **api:** api update ([7d059bd](https://github.com/Metronome-Industries/metronome-go/commit/7d059bdef3f3692392a2f16b98b7b686c07f5d67))
* **api:** api update ([161c51a](https://github.com/Metronome-Industries/metronome-go/commit/161c51aa7b5ffcbd4023787a07aa48e88a2e8c13))
* **api:** api update ([2aaaed3](https://github.com/Metronome-Industries/metronome-go/commit/2aaaed3a5a9066fce49577cc66229dbc785d0975))
* **api:** api update ([7610d3f](https://github.com/Metronome-Industries/metronome-go/commit/7610d3f2e0140f2eec6f62c3276680228b9a3d40))
* **api:** api update ([91e6fe3](https://github.com/Metronome-Industries/metronome-go/commit/91e6fe3a7071977e3435cf5453560aa0e5d6f079))
* **api:** api update ([c7a0d40](https://github.com/Metronome-Industries/metronome-go/commit/c7a0d40b1aed31ea50d99d2b1298316ee7d691dc))
* **api:** api update ([504217c](https://github.com/Metronome-Industries/metronome-go/commit/504217c2ebe69bd37ba69afe798662af3d4246c3))
* **api:** api update ([6459095](https://github.com/Metronome-Industries/metronome-go/commit/64590953e64532d3068ff4c2bc0ec06c65c807ee))
* **api:** api update ([82cee24](https://github.com/Metronome-Industries/metronome-go/commit/82cee243d1f5c4d6e93fdb24203e3337cd03ea86))
* **api:** api update ([40def26](https://github.com/Metronome-Industries/metronome-go/commit/40def26db845393adbda9b4e4c2d2c96bcdd7bb1))
* **api:** api update ([c5e5024](https://github.com/Metronome-Industries/metronome-go/commit/c5e5024c538a9fa99eee4c300270460cfbdf9be0))
* **api:** api update ([e548d33](https://github.com/Metronome-Industries/metronome-go/commit/e548d3387e3fe28b00a7f9b73e1616ffe2d33e80))
* **api:** api update ([3a62bdd](https://github.com/Metronome-Industries/metronome-go/commit/3a62bdd3b1a312d350b47508a48ce1a883af659f))
* **api:** api update ([44cd998](https://github.com/Metronome-Industries/metronome-go/commit/44cd998a317e963682d4bb8bf2915f39140efc59))
* **api:** api update ([0330991](https://github.com/Metronome-Industries/metronome-go/commit/0330991688d52cf88cdc675d6a3028a8ae841bd3))
* **api:** api update ([c3a647d](https://github.com/Metronome-Industries/metronome-go/commit/c3a647d2826f2124904812ee5e94e891a544ec16))
* **api:** api update ([535e457](https://github.com/Metronome-Industries/metronome-go/commit/535e457f3d4b76086828df5dbeb70afffa1ebd6f))
* **api:** api update ([dad1905](https://github.com/Metronome-Industries/metronome-go/commit/dad1905f5a0e7aa53148571aff6cd01fed8c641b))
* **api:** api update ([693927e](https://github.com/Metronome-Industries/metronome-go/commit/693927e243c567ed1c73847cc210f9790eea4099))
* **api:** api update ([ad242de](https://github.com/Metronome-Industries/metronome-go/commit/ad242de053224ff9e917e311e4955086874c1c29))
* **api:** api update ([874eea8](https://github.com/Metronome-Industries/metronome-go/commit/874eea879a263a4060d94432346b76b88020ab5b))
* **api:** api update ([8ecca4b](https://github.com/Metronome-Industries/metronome-go/commit/8ecca4ba3f1c6a1ebd285487a48dfbd4b79ed389))
* **api:** api update ([a57ab20](https://github.com/Metronome-Industries/metronome-go/commit/a57ab20fc573ccc785d3f2c2e0060d2b72a2db89))
* **api:** api update ([246ab5c](https://github.com/Metronome-Industries/metronome-go/commit/246ab5ce82c6166e745d23da9893fe5b83f33593))
* **api:** api update ([43bd823](https://github.com/Metronome-Industries/metronome-go/commit/43bd823e08ccd341e7154e80bd5692c148720d81))
* **api:** api update ([#134](https://github.com/Metronome-Industries/metronome-go/issues/134)) ([bd922a6](https://github.com/Metronome-Industries/metronome-go/commit/bd922a6ab29e18bac0a9fab4e29d7ee64f4b9edc))
* **api:** api update ([#135](https://github.com/Metronome-Industries/metronome-go/issues/135)) ([177d7bd](https://github.com/Metronome-Industries/metronome-go/commit/177d7bd933bd0e1c4178236cee271539cd6ecef4))
* **api:** api update ([#136](https://github.com/Metronome-Industries/metronome-go/issues/136)) ([32b5638](https://github.com/Metronome-Industries/metronome-go/commit/32b5638574bb951ff3c107f46f48b51fefb21fa1))
* **api:** api update ([#138](https://github.com/Metronome-Industries/metronome-go/issues/138)) ([142bc8c](https://github.com/Metronome-Industries/metronome-go/commit/142bc8cf15d8545c64026e49ca4c0c3dbd374ae2))
* **api:** api update ([#139](https://github.com/Metronome-Industries/metronome-go/issues/139)) ([5de8e33](https://github.com/Metronome-Industries/metronome-go/commit/5de8e33b92a8ede2962ed28db9967925e02bad86))
* **api:** api update ([#140](https://github.com/Metronome-Industries/metronome-go/issues/140)) ([057168a](https://github.com/Metronome-Industries/metronome-go/commit/057168a4f74f5833bf895e96ba01f139837e930b))
* **api:** api update ([#141](https://github.com/Metronome-Industries/metronome-go/issues/141)) ([62649be](https://github.com/Metronome-Industries/metronome-go/commit/62649be0500c203e7fd88e0f42a5b308f8517337))
* **api:** api update ([#142](https://github.com/Metronome-Industries/metronome-go/issues/142)) ([0a06354](https://github.com/Metronome-Industries/metronome-go/commit/0a063546ab907075e2c941a0276aaf9f8f9baf90))
* **client:** add support for endpoint-specific base URLs in python ([80e5e68](https://github.com/Metronome-Industries/metronome-go/commit/80e5e68daa38d01422191a3139167a154567ef93))
* **client:** add support for reading base URL from environment variable ([7726b26](https://github.com/Metronome-Industries/metronome-go/commit/7726b26dcddb07344c590f2644ff7489ff253d17))
* **client:** support custom http clients ([#143](https://github.com/Metronome-Industries/metronome-go/issues/143)) ([7b55bac](https://github.com/Metronome-Industries/metronome-go/commit/7b55bac50662b73355f44dc8991ee8d771bdd200))


### Bug Fixes

* **client:** clean up reader resources ([b060354](https://github.com/Metronome-Industries/metronome-go/commit/b0603547e5bf08156e4f72b9a5f199d4e0d66c2e))
* **client:** correctly update body in WithJSONSet ([e5165b7](https://github.com/Metronome-Industries/metronome-go/commit/e5165b7202d121ec6c2cac31857da37dc5ba3281))
* **client:** remove shared import ([768905a](https://github.com/Metronome-Industries/metronome-go/commit/768905ac12298c3977697482185af37abd89ad5b))
* **client:** return error on bad custom url instead of panic ([#137](https://github.com/Metronome-Industries/metronome-go/issues/137)) ([1d7ba55](https://github.com/Metronome-Industries/metronome-go/commit/1d7ba55238fe77722088340bcee972373d066fe1))
* handle empty bodies in WithJSONSet ([36af9fb](https://github.com/Metronome-Industries/metronome-go/commit/36af9fbdd46c3c987816b22bfd0528415cf2bb9b))
* **pagination:** handle errors when applying options ([d2f35b8](https://github.com/Metronome-Industries/metronome-go/commit/d2f35b8ee7772fe11e91ae35726d1e27d341f390))
* **test:** return early after test failure ([#132](https://github.com/Metronome-Industries/metronome-go/issues/132)) ([bb506e2](https://github.com/Metronome-Industries/metronome-go/commit/bb506e27de70e499c47928adbd7f086d4a50df2b))


### Chores

* add hash of OpenAPI spec/config inputs to .stats.yml ([86cb546](https://github.com/Metronome-Industries/metronome-go/commit/86cb546b4319e6e9fbee655765557cef7aa7ba48))
* add request options to client tests ([#130](https://github.com/Metronome-Industries/metronome-go/issues/130)) ([5cd4972](https://github.com/Metronome-Industries/metronome-go/commit/5cd4972ec2fda03bd0df230016360135b7c86b20))
* **ci:** add timeout thresholds for CI jobs ([3115e56](https://github.com/Metronome-Industries/metronome-go/commit/3115e56a08141816b397b548988b7c20f0aee7bb))
* **ci:** only use depot for staging repos ([3c5fcca](https://github.com/Metronome-Industries/metronome-go/commit/3c5fccac6b16845422bd891919bcd2075621237c))
* **ci:** run on more branches and use depot runners ([8de681a](https://github.com/Metronome-Industries/metronome-go/commit/8de681adf6dbf7ec82ee561f289fd7697045eba1))
* **docs:** document pre-request options ([3d4508f](https://github.com/Metronome-Industries/metronome-go/commit/3d4508fee99409192ab6990448cf99825dd66b1e))
* fix typos ([#133](https://github.com/Metronome-Industries/metronome-go/issues/133)) ([a065ae8](https://github.com/Metronome-Industries/metronome-go/commit/a065ae8f12640d39b91add6b43c7c62831b64152))
* **internal:** expand CI branch coverage ([#145](https://github.com/Metronome-Industries/metronome-go/issues/145)) ([a78fd34](https://github.com/Metronome-Industries/metronome-go/commit/a78fd344bc4fba68dac1ae721b9d377014752b5c))
* **internal:** reduce CI branch coverage ([367bdbe](https://github.com/Metronome-Industries/metronome-go/commit/367bdbe5971595fe54d090eb6ff4a78023a53b82))
* **tests:** improve enum examples ([#144](https://github.com/Metronome-Industries/metronome-go/issues/144)) ([2464011](https://github.com/Metronome-Industries/metronome-go/commit/246401105fea3038acfe254128e222ed7ed79e27))


### Documentation

* update documentation links to be more uniform ([4ad686b](https://github.com/Metronome-Industries/metronome-go/commit/4ad686b78dab2c1e097427f7661154840a4ae008))

## 0.1.0-beta.7 (2025-03-25)

Full Changelog: [v0.1.0-beta.6...v0.1.0-beta.7](https://github.com/Metronome-Industries/metronome-go/compare/v0.1.0-beta.6...v0.1.0-beta.7)

### Features

* add SKIP_BREW env var to ./scripts/bootstrap ([#115](https://github.com/Metronome-Industries/metronome-go/issues/115)) ([e5f9734](https://github.com/Metronome-Industries/metronome-go/commit/e5f97349e1e2333f2bb5ea1b3a082b8a9c5f7925))
* **api:** api update ([#102](https://github.com/Metronome-Industries/metronome-go/issues/102)) ([3e8e693](https://github.com/Metronome-Industries/metronome-go/commit/3e8e6932c3e7fb7e2cd50c9f0567f3a1a162d928))
* **api:** api update ([#106](https://github.com/Metronome-Industries/metronome-go/issues/106)) ([9a11e13](https://github.com/Metronome-Industries/metronome-go/commit/9a11e13212095a391ee9725b482a489271288b6c))
* **api:** api update ([#109](https://github.com/Metronome-Industries/metronome-go/issues/109)) ([4ace27b](https://github.com/Metronome-Industries/metronome-go/commit/4ace27b31626f42e47d6be1cb281c97ff7a45e06))
* **api:** api update ([#110](https://github.com/Metronome-Industries/metronome-go/issues/110)) ([f24de52](https://github.com/Metronome-Industries/metronome-go/commit/f24de52dc2e6234f9f8333b2a1fd13c0794917f0))
* **api:** api update ([#111](https://github.com/Metronome-Industries/metronome-go/issues/111)) ([76f6bd5](https://github.com/Metronome-Industries/metronome-go/commit/76f6bd58e504f3fb31af576935ed05fbd1951476))
* **api:** api update ([#112](https://github.com/Metronome-Industries/metronome-go/issues/112)) ([484ae8e](https://github.com/Metronome-Industries/metronome-go/commit/484ae8e52b11faac6780ca5c113c70f4997e66f8))
* **api:** api update ([#114](https://github.com/Metronome-Industries/metronome-go/issues/114)) ([36a532e](https://github.com/Metronome-Industries/metronome-go/commit/36a532eb6c029d09ccc76191ac2d6793a747f078))
* **api:** api update ([#116](https://github.com/Metronome-Industries/metronome-go/issues/116)) ([5e15632](https://github.com/Metronome-Industries/metronome-go/commit/5e15632f59347f2684593de38b2ccd8ab8e21c0d))
* **api:** api update ([#119](https://github.com/Metronome-Industries/metronome-go/issues/119)) ([28d9f95](https://github.com/Metronome-Industries/metronome-go/commit/28d9f95aae696a8de990e5031b9a00552c3290c3))
* **api:** api update ([#121](https://github.com/Metronome-Industries/metronome-go/issues/121)) ([5a0d35d](https://github.com/Metronome-Industries/metronome-go/commit/5a0d35d9b65e84e0737ef55e02aa623893b261bf))
* **api:** api update ([#122](https://github.com/Metronome-Industries/metronome-go/issues/122)) ([841346d](https://github.com/Metronome-Industries/metronome-go/commit/841346d1e5eabe910b5b4f70abfa3b34730fde4a))
* **api:** api update ([#123](https://github.com/Metronome-Industries/metronome-go/issues/123)) ([72358f4](https://github.com/Metronome-Industries/metronome-go/commit/72358f4bb1a124987d2cfb5a3b0ab25c1f368f2d))
* **api:** api update ([#124](https://github.com/Metronome-Industries/metronome-go/issues/124)) ([886a4e3](https://github.com/Metronome-Industries/metronome-go/commit/886a4e32c575d3d7a1b22a433b8261c502834a0d))
* **api:** api update ([#125](https://github.com/Metronome-Industries/metronome-go/issues/125)) ([4f07fd1](https://github.com/Metronome-Industries/metronome-go/commit/4f07fd16de65f37ea1d5ad079bc8f2ebe5da3686))
* **api:** api update ([#126](https://github.com/Metronome-Industries/metronome-go/issues/126)) ([3534d5e](https://github.com/Metronome-Industries/metronome-go/commit/3534d5e26653d7d32fe69e50d6f99862ed43600d))
* **api:** api update ([#99](https://github.com/Metronome-Industries/metronome-go/issues/99)) ([77501b9](https://github.com/Metronome-Industries/metronome-go/commit/77501b9fae5c10b234484cff2b386caa23412bdb))
* **api:** manual updates ([#128](https://github.com/Metronome-Industries/metronome-go/issues/128)) ([67fd18b](https://github.com/Metronome-Industries/metronome-go/commit/67fd18bebe80bca264aeca58491ac69940cfb4c5))
* **client:** accept RFC6838 JSON content types ([#117](https://github.com/Metronome-Industries/metronome-go/issues/117)) ([ede6acb](https://github.com/Metronome-Industries/metronome-go/commit/ede6acbaa5405a02c685450d40412c5b024d2050))
* **client:** allow custom baseurls without trailing slash ([#113](https://github.com/Metronome-Industries/metronome-go/issues/113)) ([25f2f2a](https://github.com/Metronome-Industries/metronome-go/commit/25f2f2af712054da97fc1eeb8a9e7a1d689ede21))
* **client:** improve default client options support ([f8f0d87](https://github.com/Metronome-Industries/metronome-go/commit/f8f0d87c1c447101a1247e8a8135f1b1276a6e94))


### Bug Fixes

* **client:** mark some request bodies as optional ([#104](https://github.com/Metronome-Industries/metronome-go/issues/104)) ([d3f0fb7](https://github.com/Metronome-Industries/metronome-go/commit/d3f0fb782965ec42ef8839ea07ad0544053d5f39))
* do not call path.Base on ContentType ([#101](https://github.com/Metronome-Industries/metronome-go/issues/101)) ([3d3080a](https://github.com/Metronome-Industries/metronome-go/commit/3d3080adb6dcdebc3711c4a7ac0391f6cecf372f))


### Chores

* **docs:** improve security documentation ([#127](https://github.com/Metronome-Industries/metronome-go/issues/127)) ([bb0ef17](https://github.com/Metronome-Industries/metronome-go/commit/bb0ef176db0b7551d86f76c608d070bf1f7a8a53))
* **internal:** codegen related update ([f9f7b20](https://github.com/Metronome-Industries/metronome-go/commit/f9f7b2072ca62d0123d018bbf474f7eb04a3fefd))
* **internal:** codegen related update ([6c6e2d7](https://github.com/Metronome-Industries/metronome-go/commit/6c6e2d74fa2fe4ba8e184ed0880b598061eb81fb))
* **internal:** codegen related update ([#103](https://github.com/Metronome-Industries/metronome-go/issues/103)) ([c526ef0](https://github.com/Metronome-Industries/metronome-go/commit/c526ef0b24c18bb04538bd97bce15a98d90ad4e0))
* **internal:** codegen related update ([#120](https://github.com/Metronome-Industries/metronome-go/issues/120)) ([70b4a1f](https://github.com/Metronome-Industries/metronome-go/commit/70b4a1ff4492a15777286f86e7c190db562f7f1d))
* **internal:** fix devcontainers setup ([#105](https://github.com/Metronome-Industries/metronome-go/issues/105)) ([ccb394d](https://github.com/Metronome-Industries/metronome-go/commit/ccb394db66a3ebec8d9831c6998521e67454db0b))
* **internal:** remove extra empty newlines ([8fa03df](https://github.com/Metronome-Industries/metronome-go/commit/8fa03dfce30513587e04c4fd5590216e66c086d4))


### Documentation

* update URLs from stainlessapi.com to stainless.com ([#107](https://github.com/Metronome-Industries/metronome-go/issues/107)) ([3710894](https://github.com/Metronome-Industries/metronome-go/commit/3710894c323c610f64fa0bed0daac193a35ad9a4))


### Refactors

* tidy up dependencies ([#118](https://github.com/Metronome-Industries/metronome-go/issues/118)) ([484473f](https://github.com/Metronome-Industries/metronome-go/commit/484473f97a5eadeff22de5dceda7ac2f983b6b49))

## 0.1.0-beta.6 (2025-02-07)

Full Changelog: [v0.1.0-beta.5...v0.1.0-beta.6](https://github.com/Metronome-Industries/metronome-go/compare/v0.1.0-beta.5...v0.1.0-beta.6)

### Features

* **api:** api update ([#82](https://github.com/Metronome-Industries/metronome-go/issues/82)) ([e595dba](https://github.com/Metronome-Industries/metronome-go/commit/e595dba88231c9d1ad1c2b58c738c9a622244ae6))
* **api:** api update ([#86](https://github.com/Metronome-Industries/metronome-go/issues/86)) ([828fa6d](https://github.com/Metronome-Industries/metronome-go/commit/828fa6d228275a6f0005cf518ec21782ca7703d0))
* **api:** api update ([#91](https://github.com/Metronome-Industries/metronome-go/issues/91)) ([b39ccb5](https://github.com/Metronome-Industries/metronome-go/commit/b39ccb5b5fb34dbb7892a6b8a404cd4bca55774b))
* **api:** api update ([#94](https://github.com/Metronome-Industries/metronome-go/issues/94)) ([98bbde2](https://github.com/Metronome-Industries/metronome-go/commit/98bbde2443092f178f7645641f17ecee381a7384))
* **api:** api update ([#95](https://github.com/Metronome-Industries/metronome-go/issues/95)) ([caa1afc](https://github.com/Metronome-Industries/metronome-go/commit/caa1afc3fdb245a7963ba18cc895e1c1df5d2b23))
* **api:** api update ([#96](https://github.com/Metronome-Industries/metronome-go/issues/96)) ([49136e0](https://github.com/Metronome-Industries/metronome-go/commit/49136e0ca20df8e7cdeeb1c1b0ad102f3e00b327))
* **client:** send `X-Stainless-Timeout` header ([#92](https://github.com/Metronome-Industries/metronome-go/issues/92)) ([2a829ce](https://github.com/Metronome-Industries/metronome-go/commit/2a829ce54058c0321f334e6c384662cf7b0d63c2))


### Bug Fixes

* fix early cancel when RequestTimeout is provided for streaming requests ([#97](https://github.com/Metronome-Industries/metronome-go/issues/97)) ([a6f23da](https://github.com/Metronome-Industries/metronome-go/commit/a6f23da9199737dcddeb991555bb05beec6b8241))
* fix interface implementation stub names for unions ([#84](https://github.com/Metronome-Industries/metronome-go/issues/84)) ([c6124ab](https://github.com/Metronome-Industries/metronome-go/commit/c6124ab96197bc00d6014a381406bbb07a0eedb4))
* fix unicode encoding for json ([#89](https://github.com/Metronome-Industries/metronome-go/issues/89)) ([655c9d5](https://github.com/Metronome-Industries/metronome-go/commit/655c9d51ce948b06fadacb255ca54ee98e2a8192))


### Chores

* add UnionUnmarshaler for responses that are interfaces ([#93](https://github.com/Metronome-Industries/metronome-go/issues/93)) ([6f9193d](https://github.com/Metronome-Industries/metronome-go/commit/6f9193db34ad3858fbfe2e857adfce4648b1aa8e))
* **internal:** codegen related update ([#85](https://github.com/Metronome-Industries/metronome-go/issues/85)) ([1c9cd5e](https://github.com/Metronome-Industries/metronome-go/commit/1c9cd5eddb7d6cd8e9634fb2ea4fadf6f5a119de))
* **internal:** codegen related update ([#87](https://github.com/Metronome-Industries/metronome-go/issues/87)) ([bda1654](https://github.com/Metronome-Industries/metronome-go/commit/bda16540ec2dd5395563efebb1c2d555562267a6))
* **internal:** codegen related update ([#88](https://github.com/Metronome-Industries/metronome-go/issues/88)) ([09a4fe2](https://github.com/Metronome-Industries/metronome-go/commit/09a4fe21ea8fbfd2503c63125c9bf1012543328f))


### Documentation

* document raw responses ([#90](https://github.com/Metronome-Industries/metronome-go/issues/90)) ([7422f4f](https://github.com/Metronome-Industries/metronome-go/commit/7422f4fce6db256370dca28aa6b9c6bf46516c33))

## 0.1.0-beta.5 (2025-01-27)

Full Changelog: [v0.1.0-beta.4...v0.1.0-beta.5](https://github.com/Metronome-Industries/metronome-go/compare/v0.1.0-beta.4...v0.1.0-beta.5)

### Features

* **api:** api update ([#79](https://github.com/Metronome-Industries/metronome-go/issues/79)) ([7621828](https://github.com/Metronome-Industries/metronome-go/commit/76218287c7cbade20256607f667e2b4edc22da39))

## 0.1.0-beta.4 (2025-01-23)

Full Changelog: [v0.1.0-beta.3...v0.1.0-beta.4](https://github.com/Metronome-Industries/metronome-go/compare/v0.1.0-beta.3...v0.1.0-beta.4)

### Features

* **api:** api update ([#35](https://github.com/Metronome-Industries/metronome-go/issues/35)) ([10d6376](https://github.com/Metronome-Industries/metronome-go/commit/10d637675b897ac77f592646ac7a4d2dada9da70))
* **api:** api update ([#36](https://github.com/Metronome-Industries/metronome-go/issues/36)) ([3acd4c0](https://github.com/Metronome-Industries/metronome-go/commit/3acd4c0a30ae31634e50ef237d7a4b80237f6183))
* **api:** api update ([#37](https://github.com/Metronome-Industries/metronome-go/issues/37)) ([0b966c4](https://github.com/Metronome-Industries/metronome-go/commit/0b966c4dff82ce422020aab5718cbcdfadae2c49))
* **api:** api update ([#39](https://github.com/Metronome-Industries/metronome-go/issues/39)) ([0e7bec3](https://github.com/Metronome-Industries/metronome-go/commit/0e7bec38766346ec8f7e98d4312f4d778d8ca342))
* **api:** api update ([#41](https://github.com/Metronome-Industries/metronome-go/issues/41)) ([306626e](https://github.com/Metronome-Industries/metronome-go/commit/306626e7a4181b09ccec699cd75941823d43eff9))
* **api:** api update ([#43](https://github.com/Metronome-Industries/metronome-go/issues/43)) ([6e0b1a6](https://github.com/Metronome-Industries/metronome-go/commit/6e0b1a6528182d034cc31da1e4d32fec8d9ca48b))
* **api:** api update ([#45](https://github.com/Metronome-Industries/metronome-go/issues/45)) ([4f67b04](https://github.com/Metronome-Industries/metronome-go/commit/4f67b0413755d9f6d8b639652ed81586b01d2b81))
* **api:** api update ([#46](https://github.com/Metronome-Industries/metronome-go/issues/46)) ([e3396a6](https://github.com/Metronome-Industries/metronome-go/commit/e3396a6ec8ad361d6dce18270349fe2c8e7b67d8))
* **api:** api update ([#47](https://github.com/Metronome-Industries/metronome-go/issues/47)) ([b188565](https://github.com/Metronome-Industries/metronome-go/commit/b188565eb98210cfbefc1ea534f007a3e71196a2))
* **api:** api update ([#49](https://github.com/Metronome-Industries/metronome-go/issues/49)) ([bbbbd49](https://github.com/Metronome-Industries/metronome-go/commit/bbbbd49114607c3fa5d7aecf094b131ebae6921e))
* **api:** api update ([#51](https://github.com/Metronome-Industries/metronome-go/issues/51)) ([2408198](https://github.com/Metronome-Industries/metronome-go/commit/24081989f54e4dbf69c7ddd0070b841016608f13))
* **api:** api update ([#52](https://github.com/Metronome-Industries/metronome-go/issues/52)) ([291a96a](https://github.com/Metronome-Industries/metronome-go/commit/291a96a154eab86454437d6bd3f6f748757ba1dd))
* **api:** api update ([#55](https://github.com/Metronome-Industries/metronome-go/issues/55)) ([ef76201](https://github.com/Metronome-Industries/metronome-go/commit/ef76201f363d5737418358348872810f50245039))
* **api:** api update ([#56](https://github.com/Metronome-Industries/metronome-go/issues/56)) ([192039d](https://github.com/Metronome-Industries/metronome-go/commit/192039dae7a966eee237033bc55c8cf3c34504f8))
* **api:** api update ([#57](https://github.com/Metronome-Industries/metronome-go/issues/57)) ([59454cb](https://github.com/Metronome-Industries/metronome-go/commit/59454cb90fd9d6534bda63a08ccae9fcf66065cc))
* **api:** api update ([#58](https://github.com/Metronome-Industries/metronome-go/issues/58)) ([ca0e98b](https://github.com/Metronome-Industries/metronome-go/commit/ca0e98b86365465625ef1dc9751e800f7fc6bd1e))
* **api:** api update ([#59](https://github.com/Metronome-Industries/metronome-go/issues/59)) ([f8d9d01](https://github.com/Metronome-Industries/metronome-go/commit/f8d9d012baa2fafa72da54ac9b437568d43b31fb))
* **api:** api update ([#60](https://github.com/Metronome-Industries/metronome-go/issues/60)) ([68baad4](https://github.com/Metronome-Industries/metronome-go/commit/68baad42fef69291dc2d8a14559e1f4987437c23))
* **api:** api update ([#62](https://github.com/Metronome-Industries/metronome-go/issues/62)) ([cdad0ef](https://github.com/Metronome-Industries/metronome-go/commit/cdad0ef362cccf52e180013a51605455e2a227f4))
* **api:** api update ([#64](https://github.com/Metronome-Industries/metronome-go/issues/64)) ([d4be26a](https://github.com/Metronome-Industries/metronome-go/commit/d4be26a32b3e22d0156bb7cd33fc52e8f9d57694))
* **api:** api update ([#66](https://github.com/Metronome-Industries/metronome-go/issues/66)) ([401e9f3](https://github.com/Metronome-Industries/metronome-go/commit/401e9f365f1e8ea7e5514b06c52dcfbc0df62138))
* **api:** api update ([#67](https://github.com/Metronome-Industries/metronome-go/issues/67)) ([2ed6aac](https://github.com/Metronome-Industries/metronome-go/commit/2ed6aacee3d731e4f5806cca43151b8edd872b0b))
* **api:** api update ([#68](https://github.com/Metronome-Industries/metronome-go/issues/68)) ([e8fbde7](https://github.com/Metronome-Industries/metronome-go/commit/e8fbde79b08afeb854ec6694dbd2fa7a63da37b5))
* **api:** api update ([#69](https://github.com/Metronome-Industries/metronome-go/issues/69)) ([23d8111](https://github.com/Metronome-Industries/metronome-go/commit/23d81115518aa0cb24658c485e307c87a195d88d))
* **api:** api update ([#70](https://github.com/Metronome-Industries/metronome-go/issues/70)) ([7dfe29e](https://github.com/Metronome-Industries/metronome-go/commit/7dfe29e4993aad57d7cb50d662b4d68bb88412c5))
* **api:** api update ([#71](https://github.com/Metronome-Industries/metronome-go/issues/71)) ([ee17a91](https://github.com/Metronome-Industries/metronome-go/commit/ee17a9124828da3b0559bf23a74704db1b8d90b4))
* **api:** api update ([#72](https://github.com/Metronome-Industries/metronome-go/issues/72)) ([cb2cd03](https://github.com/Metronome-Industries/metronome-go/commit/cb2cd034749e27bcf25116c653b1d67571d42ebe))
* **api:** api update ([#73](https://github.com/Metronome-Industries/metronome-go/issues/73)) ([51e1e44](https://github.com/Metronome-Industries/metronome-go/commit/51e1e4496a510e069f09f45e96af696c8b81ba20))
* **api:** api update ([#76](https://github.com/Metronome-Industries/metronome-go/issues/76)) ([1483246](https://github.com/Metronome-Industries/metronome-go/commit/148324689958d60f45884ab17a859149402752af))
* **api:** OpenAPI spec update via Stainless API ([#26](https://github.com/Metronome-Industries/metronome-go/issues/26)) ([541211f](https://github.com/Metronome-Industries/metronome-go/commit/541211f4f43fab71ae4dc87ce001e90a7ca2284e))
* **api:** OpenAPI spec update via Stainless API ([#30](https://github.com/Metronome-Industries/metronome-go/issues/30)) ([f0c2c67](https://github.com/Metronome-Industries/metronome-go/commit/f0c2c6789d1efd54a1b0c1f29c0d89d4c1bbaf28))
* **api:** OpenAPI spec update via Stainless API ([#33](https://github.com/Metronome-Industries/metronome-go/issues/33)) ([eb465ba](https://github.com/Metronome-Industries/metronome-go/commit/eb465ba57ea0a060927d29d3b3c73143e649b66b))


### Bug Fixes

* fix apijson.Port for embedded structs ([#74](https://github.com/Metronome-Industries/metronome-go/issues/74)) ([8818285](https://github.com/Metronome-Industries/metronome-go/commit/88182853b02c29992ed6b9f408d542b48c77730c))
* fix apijson.Port for embedded structs ([#75](https://github.com/Metronome-Industries/metronome-go/issues/75)) ([2acbd14](https://github.com/Metronome-Industries/metronome-go/commit/2acbd14d85cc30333c36dd470b95116acfa7f491))
* prevent niche naming conflicts for string enums with different casing ([#77](https://github.com/Metronome-Industries/metronome-go/issues/77)) ([1cb9dd6](https://github.com/Metronome-Industries/metronome-go/commit/1cb9dd646c7e601a20bc9b10570d63f1fecb3292))


### Chores

* **internal:** codegen related update ([#27](https://github.com/Metronome-Industries/metronome-go/issues/27)) ([e520581](https://github.com/Metronome-Industries/metronome-go/commit/e520581c40181d2b0c0c5d1936b85553bdff8673))
* **internal:** codegen related update ([#31](https://github.com/Metronome-Industries/metronome-go/issues/31)) ([48db3fc](https://github.com/Metronome-Industries/metronome-go/commit/48db3fc98901fc9fa967fffaa2d891175e5ef6cf))
* **internal:** codegen related update ([#32](https://github.com/Metronome-Industries/metronome-go/issues/32)) ([799e8c3](https://github.com/Metronome-Industries/metronome-go/commit/799e8c379cfee51a748fd2b1ff6276088ca56413))
* **internal:** codegen related update ([#61](https://github.com/Metronome-Industries/metronome-go/issues/61)) ([3a0ef7c](https://github.com/Metronome-Industries/metronome-go/commit/3a0ef7c5b9270506b643127088639e1412c6af07))
* **internal:** codegen related update ([#63](https://github.com/Metronome-Industries/metronome-go/issues/63)) ([5a14051](https://github.com/Metronome-Industries/metronome-go/commit/5a14051400fb8688e319abe83d6a1793e76d5328))
* **internal:** codegen related update ([#65](https://github.com/Metronome-Industries/metronome-go/issues/65)) ([5e23c3a](https://github.com/Metronome-Industries/metronome-go/commit/5e23c3a882e2526515a00c0ae87e3927fa405c50))
* rebuild project due to codegen change ([#40](https://github.com/Metronome-Industries/metronome-go/issues/40)) ([5ee5774](https://github.com/Metronome-Industries/metronome-go/commit/5ee5774bad7eeaabbbd3f0242f39ac903d47cda0))
* rebuild project due to codegen change ([#42](https://github.com/Metronome-Industries/metronome-go/issues/42)) ([bf8db73](https://github.com/Metronome-Industries/metronome-go/commit/bf8db7314f7c7eecac4b41d8f46bed17c3f98b76))
* rebuild project due to codegen change ([#44](https://github.com/Metronome-Industries/metronome-go/issues/44)) ([0b179d8](https://github.com/Metronome-Industries/metronome-go/commit/0b179d84d0b401fef4c5389e45a6ab83b936a631))
* rebuild project due to codegen change ([#50](https://github.com/Metronome-Industries/metronome-go/issues/50)) ([91315a9](https://github.com/Metronome-Industries/metronome-go/commit/91315a9a1a0d4a00fc6dded1661fab5f5ffe8362))
* rebuild project due to codegen change ([#53](https://github.com/Metronome-Industries/metronome-go/issues/53)) ([0d48ba6](https://github.com/Metronome-Industries/metronome-go/commit/0d48ba60f0919e73116ff47265893cc08e62b75e))

## 0.1.0-beta.3 (2024-09-20)

Full Changelog: [v0.1.0-beta.2...v0.1.0-beta.3](https://github.com/Metronome-Industries/metronome-go/compare/v0.1.0-beta.2...v0.1.0-beta.3)

### Features

* **api:** OpenAPI spec update via Stainless API ([#18](https://github.com/Metronome-Industries/metronome-go/issues/18)) ([e12bb3d](https://github.com/Metronome-Industries/metronome-go/commit/e12bb3d7cc27a9644f8ac46773db3ac830cec5db))
* **api:** OpenAPI spec update via Stainless API ([#23](https://github.com/Metronome-Industries/metronome-go/issues/23)) ([a1d3ef4](https://github.com/Metronome-Industries/metronome-go/commit/a1d3ef41588d5d7d5c8b59d366ef47350278a567))
* **api:** OpenAPI spec update via Stainless API ([#24](https://github.com/Metronome-Industries/metronome-go/issues/24)) ([a79cfcd](https://github.com/Metronome-Industries/metronome-go/commit/a79cfcd74bbf56742a248775035602b9d100b477))


### Bug Fixes

* **requestconfig:** copy over more fields when cloning ([#20](https://github.com/Metronome-Industries/metronome-go/issues/20)) ([0d3fe8a](https://github.com/Metronome-Industries/metronome-go/commit/0d3fe8a93ba7b054492022dd965eeca1179ef859))


### Chores

* **internal:** codegen related update ([#21](https://github.com/Metronome-Industries/metronome-go/issues/21)) ([9aa4a07](https://github.com/Metronome-Industries/metronome-go/commit/9aa4a0797c1e030edf64cb0a09635d395490cc73))


### Documentation

* update CONTRIBUTING.md ([#22](https://github.com/Metronome-Industries/metronome-go/issues/22)) ([49ac4b9](https://github.com/Metronome-Industries/metronome-go/commit/49ac4b9e2a5e0b17ea2657d15f6289d713c89e58))

## 0.1.0-beta.2 (2024-09-05)

Full Changelog: [v0.1.0-beta.1...v0.1.0-beta.2](https://github.com/Metronome-Industries/metronome-go/compare/v0.1.0-beta.1...v0.1.0-beta.2)

### Features

* **api:** OpenAPI spec update via Stainless API ([#13](https://github.com/Metronome-Industries/metronome-go/issues/13)) ([ac9dca1](https://github.com/Metronome-Industries/metronome-go/commit/ac9dca1e425ee5f44c172ac4a01fb31848b35091))
* **api:** OpenAPI spec update via Stainless API ([#15](https://github.com/Metronome-Industries/metronome-go/issues/15)) ([7a51725](https://github.com/Metronome-Industries/metronome-go/commit/7a5172522c02383b92fc306ced2b59dde8e3f2ad))
* **api:** OpenAPI spec update via Stainless API ([#16](https://github.com/Metronome-Industries/metronome-go/issues/16)) ([d6ffbc1](https://github.com/Metronome-Industries/metronome-go/commit/d6ffbc10f2f38a95af617b357e0d1bef8270d18c))

## 0.1.0-beta.1 (2024-08-23)

Full Changelog: [v0.1.0-beta.0...v0.1.0-beta.1](https://github.com/Metronome-Industries/metronome-go/compare/v0.1.0-beta.0...v0.1.0-beta.1)

### Features

* **api:** OpenAPI spec update via Stainless API ([#10](https://github.com/Metronome-Industries/metronome-go/issues/10)) ([1c29212](https://github.com/Metronome-Industries/metronome-go/commit/1c29212bba0d3cf7cdc657902c4b4bc5708a59df))
* **api:** OpenAPI spec update via Stainless API ([#11](https://github.com/Metronome-Industries/metronome-go/issues/11)) ([f78620b](https://github.com/Metronome-Industries/metronome-go/commit/f78620b6958ee234080c2e2fcccc1a5755c77177))
* **api:** OpenAPI spec update via Stainless API ([#8](https://github.com/Metronome-Industries/metronome-go/issues/8)) ([98ea36a](https://github.com/Metronome-Industries/metronome-go/commit/98ea36ad633db24e118b29c385d051c38bfa5467))

## 0.1.0-beta.0 (2024-08-22)

Full Changelog: [v0.1.0-alpha.0...v0.1.0-beta.0](https://github.com/Metronome-Industries/metronome-go/compare/v0.1.0-alpha.0...v0.1.0-beta.0)

### Features

* **api:** OpenAPI spec update via Stainless API ([#5](https://github.com/Metronome-Industries/metronome-go/issues/5)) ([52c9726](https://github.com/Metronome-Industries/metronome-go/commit/52c9726cddde6e84336ca0ec6f84a2a0d09341c8))

## 0.1.0-alpha.0 (2024-08-22)

Full Changelog: [v0.0.1...v0.1.0-alpha.0](https://github.com/Metronome-Industries/metronome-go/compare/v0.0.1...v0.1.0-alpha.0)

### Features

* **api:** OpenAPI spec update ([590b2c5](https://github.com/Metronome-Industries/metronome-go/commit/590b2c5dba6d34d1416d63c5b2e8941ce11ba77f))
* **api:** OpenAPI spec update ([542ec9a](https://github.com/Metronome-Industries/metronome-go/commit/542ec9a59ca4bde891b8416be0bf647ad03822a4))
* **api:** OpenAPI spec update ([33f2c56](https://github.com/Metronome-Industries/metronome-go/commit/33f2c56b67078a0aac36ec85a57fd25af8e3616e))
* **api:** OpenAPI spec update via Stainless API ([65376fe](https://github.com/Metronome-Industries/metronome-go/commit/65376fe851f48355e1c71cdd88f6366e105c8c47))
* **api:** OpenAPI spec update via Stainless API ([22d3d57](https://github.com/Metronome-Industries/metronome-go/commit/22d3d574a729ff184078a1871fbbd67c74e775dc))
* **api:** OpenAPI spec update via Stainless API ([71e5f6f](https://github.com/Metronome-Industries/metronome-go/commit/71e5f6fa4520f562d11e07bb23918c6c1bfe2bd1))
* **api:** OpenAPI spec update via Stainless API ([1ce858e](https://github.com/Metronome-Industries/metronome-go/commit/1ce858e767af0051e0ce8e36f5e13f890bce1ea6))
* **api:** OpenAPI spec update via Stainless API ([232c0a9](https://github.com/Metronome-Industries/metronome-go/commit/232c0a9c80cd75192ff1a08a31600b453c7ed676))
* **api:** OpenAPI spec update via Stainless API ([149a72a](https://github.com/Metronome-Industries/metronome-go/commit/149a72a5103330a5028af456a3216e8592e023b5))
* **api:** OpenAPI spec update via Stainless API ([1dd6f4b](https://github.com/Metronome-Industries/metronome-go/commit/1dd6f4b2302c18723f8704e5dd45972ed733b545))
* **api:** OpenAPI spec update via Stainless API ([6aa7698](https://github.com/Metronome-Industries/metronome-go/commit/6aa769858766850662124297907c3cc3ab704507))
* **api:** OpenAPI spec update via Stainless API ([73c6b7c](https://github.com/Metronome-Industries/metronome-go/commit/73c6b7c3a414470f717fe69b30eee3c877f95330))
* **api:** OpenAPI spec update via Stainless API ([e210b9c](https://github.com/Metronome-Industries/metronome-go/commit/e210b9cbd921a51f57c3934c47e8caf3bf8fc57e))
* **api:** OpenAPI spec update via Stainless API ([305bb48](https://github.com/Metronome-Industries/metronome-go/commit/305bb482893a6f8ef72c1f52aa6845bd7c756dfd))
* **api:** OpenAPI spec update via Stainless API ([8818517](https://github.com/Metronome-Industries/metronome-go/commit/8818517e1d5bcc96ccbef9e179d33fe680790dfa))
* **api:** OpenAPI spec update via Stainless API ([ff2e8fb](https://github.com/Metronome-Industries/metronome-go/commit/ff2e8fb1c9b9b9df52c5e4681a1c0d707bdebc5a))
* **api:** OpenAPI spec update via Stainless API ([4361dd7](https://github.com/Metronome-Industries/metronome-go/commit/4361dd7d67893fb81dbc30acb948e5f8c1e5875e))
* **api:** OpenAPI spec update via Stainless API ([d8f4eb2](https://github.com/Metronome-Industries/metronome-go/commit/d8f4eb277c7d5649ca83a16d58dae2f3d98ba365))
* **api:** OpenAPI spec update via Stainless API ([0b84402](https://github.com/Metronome-Industries/metronome-go/commit/0b844023d720b3b9d2dd241d7a61d04157186da8))
* **api:** OpenAPI spec update via Stainless API ([e5b5a6d](https://github.com/Metronome-Industries/metronome-go/commit/e5b5a6dcf91e17af8752e0e8d26ac26047e63687))
* **api:** OpenAPI spec update via Stainless API ([833a640](https://github.com/Metronome-Industries/metronome-go/commit/833a640179c5aceb0ba3cf504e21ec308dd39275))
* **api:** OpenAPI spec update via Stainless API ([bf336bf](https://github.com/Metronome-Industries/metronome-go/commit/bf336bf9b21e02493681e30d07df89250a0bcb45))
* **api:** OpenAPI spec update via Stainless API ([6d5e039](https://github.com/Metronome-Industries/metronome-go/commit/6d5e0394b3124063ac3798973c388180549f42c0))
* **api:** OpenAPI spec update via Stainless API ([2906da5](https://github.com/Metronome-Industries/metronome-go/commit/2906da5a767410aff8f33a9ad7a17be320626357))
* **api:** OpenAPI spec update via Stainless API ([bf2b8bc](https://github.com/Metronome-Industries/metronome-go/commit/bf2b8bc2d7b7dafd3c900ef5bf5d82610e257643))
* **api:** OpenAPI spec update via Stainless API ([847c716](https://github.com/Metronome-Industries/metronome-go/commit/847c716060ec39b8cd1d84ff60a7761031be3ae8))
* **api:** OpenAPI spec update via Stainless API ([72c8a74](https://github.com/Metronome-Industries/metronome-go/commit/72c8a74039a595f00e5262d29b6100c3c19564b1))
* **api:** OpenAPI spec update via Stainless API ([2f2918d](https://github.com/Metronome-Industries/metronome-go/commit/2f2918dc0d023f11c0f437015684aaf11df2ccfe))
* **api:** OpenAPI spec update via Stainless API ([5de53d0](https://github.com/Metronome-Industries/metronome-go/commit/5de53d06289cfe64dbd280816159332b5d99f08e))
* **api:** OpenAPI spec update via Stainless API ([a89b39f](https://github.com/Metronome-Industries/metronome-go/commit/a89b39f801ae38b200e0932b7be07b31ae0050ce))
* **api:** OpenAPI spec update via Stainless API ([470df50](https://github.com/Metronome-Industries/metronome-go/commit/470df508aa5330bc4934584dc2cf65060fbabd65))
* **api:** OpenAPI spec update via Stainless API ([4c746ae](https://github.com/Metronome-Industries/metronome-go/commit/4c746ae6702e5a5dc037dcd481d92ab50327a1e4))
* **api:** OpenAPI spec update via Stainless API ([a85463c](https://github.com/Metronome-Industries/metronome-go/commit/a85463ce248419c0e9eea1453927644c9da72743))
* **api:** OpenAPI spec update via Stainless API ([#3](https://github.com/Metronome-Industries/metronome-go/issues/3)) ([97be77e](https://github.com/Metronome-Industries/metronome-go/commit/97be77e32f35a7bc5eb6563c73f359999876ca8d))
* **api:** update via SDK Studio ([b3a869b](https://github.com/Metronome-Industries/metronome-go/commit/b3a869bcb7a6ff4b52e44d8a6dc576d04ff5a152))
* **api:** update via SDK Studio ([b8474dd](https://github.com/Metronome-Industries/metronome-go/commit/b8474ddb7c5698ec902542856e98c25d75b251ba))
* **api:** update via SDK Studio ([6e1a350](https://github.com/Metronome-Industries/metronome-go/commit/6e1a350a36b0033f910adb715ba5b200516daa78))
* **api:** update via SDK Studio ([157e156](https://github.com/Metronome-Industries/metronome-go/commit/157e156453189534fd93b34b044a60feb879a364))
* generated ([4d76f82](https://github.com/Metronome-Industries/metronome-go/commit/4d76f82e2ca6967c55fb20fc23985c43ef508cd7))
* generated ([69cd8b9](https://github.com/Metronome-Industries/metronome-go/commit/69cd8b92c888a8eb057746b441de23919ff83483))
* generated ([b5adee1](https://github.com/Metronome-Industries/metronome-go/commit/b5adee15deda91aee39f1c5a3d94535ca8c77e66))
* generated ([4535477](https://github.com/Metronome-Industries/metronome-go/commit/45354776a5f726a7ac2ad397e4aeb216c2485072))
* generated ([d0ca149](https://github.com/Metronome-Industries/metronome-go/commit/d0ca14994c932d1f769bd6669a754ba31905c3a5))
* generated ([ad7f210](https://github.com/Metronome-Industries/metronome-go/commit/ad7f2101edcdbedd98682bb8f88eb754607ae07b))
* generated ([2a8e3c4](https://github.com/Metronome-Industries/metronome-go/commit/2a8e3c403ed19008735a290f971b187259c386e5))
* generated ([beaf3cc](https://github.com/Metronome-Industries/metronome-go/commit/beaf3cc422a456ae37e900bc3ae1d0a6dcb528d8))
* generated ([1576c9d](https://github.com/Metronome-Industries/metronome-go/commit/1576c9da7a004e2eca1b5b248f0571dfc9cdc9c6))
* generated ([33abc50](https://github.com/Metronome-Industries/metronome-go/commit/33abc50f9e8ed21918f4df89433c878c29770c90))
* generated ([55ec49a](https://github.com/Metronome-Industries/metronome-go/commit/55ec49ae4e8a03e08f8b1c61bcf12765231f9905))
* generated ([1982fd7](https://github.com/Metronome-Industries/metronome-go/commit/1982fd786a28b33f6fa793003e5bd716dee72ded))
* generated ([a662cd5](https://github.com/Metronome-Industries/metronome-go/commit/a662cd598626594600d9b512c48ca22222c26725))
* generated ([4a92821](https://github.com/Metronome-Industries/metronome-go/commit/4a928218b6f4820c15afd74af815c33ebc2b5b96))


### Bug Fixes

* deserialization of struct unions that implement json.Unmarshaler ([e820b96](https://github.com/Metronome-Industries/metronome-go/commit/e820b96fae7aff2d018dd4a80a206064f8509e31))


### Chores

* bump Go to v1.21 ([8a78759](https://github.com/Metronome-Industries/metronome-go/commit/8a78759b04c6b1ee18da0cc41a088756bbfdf896))
* **ci:** bump prism mock server version ([9b00352](https://github.com/Metronome-Industries/metronome-go/commit/9b0035276b9e565a0d5371a0d6378b16bd401fe8))
* **ci:** limit release doctor target branches ([6c83ac5](https://github.com/Metronome-Industries/metronome-go/commit/6c83ac5ca309878273251583f217eac7743f91d0))
* **ci:** limit release doctor target branches ([d64bb18](https://github.com/Metronome-Industries/metronome-go/commit/d64bb18f478ee18d61041ef3347c662c0abe170a))
* **ci:** remove unused release doctor ([a422aed](https://github.com/Metronome-Industries/metronome-go/commit/a422aed68b4ad8756f21ddf162b3f45adec9f231))
* **ci:** remove unused release doctor ([fcb76c5](https://github.com/Metronome-Industries/metronome-go/commit/fcb76c59ec2de0d9d239796c33a564e0e640b509))
* **examples:** minor formatting changes ([f0041fb](https://github.com/Metronome-Industries/metronome-go/commit/f0041fb732e95ce8811bef5ad5d2cd81b1f74297))
* go live ([#1](https://github.com/Metronome-Industries/metronome-go/issues/1)) ([39329ad](https://github.com/Metronome-Industries/metronome-go/commit/39329add8fd3e204dc4e12fc3383a99fd5578652))
* **internal:** codegen related update ([d27a28a](https://github.com/Metronome-Industries/metronome-go/commit/d27a28ad48e82010f05621406bae57363e7502fd))
* **tests:** update prism version ([3b84c3c](https://github.com/Metronome-Industries/metronome-go/commit/3b84c3cc693a439c87d9cb6eb7658dc0fc828151))
* **tests:** update prism version ([c0f434d](https://github.com/Metronome-Industries/metronome-go/commit/c0f434d768a1b410aef479858ef98f975d18b0db))
