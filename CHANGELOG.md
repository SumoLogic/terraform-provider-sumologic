## X.Y.Z (Unreleased)
* Add new change notes here

FEATURES:
* **New Resource:** `sumologic_dojo_agent` manages a Dojo AI agent profile.
* **New Resource:** `sumologic_dojo_agent_instruction` manages the instruction of an agent.
* **New Resource:** `sumologic_dojo_agent_skill` manages a skill of an agent.
* **New Resource:** `sumologic_dojo_agent_knowledge_source` manages a knowledge source of an agent (synchronous).
* **New Resource:** `sumologic_dojo_agent_knowledge_document` manages a knowledge document of an agent.
* **New Resource:** `sumologic_dojo_agent_task` manages a task of an agent, with its triggers.
* **New Resource:** `sumologic_dojo_agent_integration` connects an integration to an agent and sets its tool policies.

ENHANCEMENTS:
* Added `ProviderWithOptions`, and `NewClient` now accepts options; `WithHTTPClient` / `WithClientHTTPClient` inject a custom `HttpClient` used for all Sumo Logic API requests, including the region lookup.

BUG FIXES:
* The provider no longer panics when every retry of a Sumo Logic API request fails without a response (for example connection refused, DNS failure or timeout); the underlying error is returned instead.

## 3.5.2 (December 16, 2026)
BUG FIXES:
* `sumologic_kinesis_log_source`: the `path` and `authentication` blocks are now read back from Sumo Logic into the state. Previously they were only ever taken from the configuration, so a change made outside Terraform (for example turning S3 replay off) was not detected, and an imported source had neither block. `access_key` and `secret_key` are not read back, and a source without S3 replay does not get new blocks in the state.

## 3.5.1 (December 8, 2026)
BUG FIXES:
* `sumologic_lookup_table`: renaming a field or changing its `field_type` now forces replacement of the table. Previously it was planned as an in-place update that the API ignores, leaving the table unchanged.

ENHANCEMENTS:
* `sumologic_field_extraction_rule`: Added computed `field_names` attribute listing the fields extracted by `parse_expression`.
* Bump actions/setup-go from 6 to 7 ([#1003](https://github.com/SumoLogic/terraform-provider-sumologic/pull/1003))
* Bump actions/stale from 9 to 11 ([#1005](https://github.com/SumoLogic/terraform-provider-sumologic/pull/1005))
* Update Go dependencies ([#1000](https://github.com/SumoLogic/terraform-provider-sumologic/pull/1000))

## 3.5.0 (November 30, 2026)
FEATURES:
* **New Resource:** `sumologic_service_account` manages service accounts.
* **New Data Source:** `sumologic_service_account` looks up a service account by `id` or `email`.
* **New Resource:** `sumologic_service_account_access_key` manages access keys of a service account, including rotating the secret with `rotation_trigger`.

DOCS:
* `sumologic_content`: Added an example that manages a dashboard (`DashboardV2SyncDefinition`) with the `content` resource, and a pointer to `sumologic_dashboard` for new dashboards.
ENHANCEMENTS:
* Update Go dependencies ([#1000](https://github.com/SumoLogic/terraform-provider-sumologic/pull/1000))

## 3.4.1 (November 23, 2026)
BUG FIXES:
* `sumologic_role_v2`: `selected_views` is now a set instead of a list, so the order the API returns the views in no longer causes a perpetual plan diff. Closes #858.

DOCS:
* `sumologic_field`: Fixed the example that declared the same resource name twice, split it into titled examples, and documented `data_type`, `field_id`, allowed values, side effects, import and destroy behavior.

BUILD:
* Bump Go to 1.27.4, since Go 1.25 reached end of life on August 19, 2026. Go 1.27 no longer supports `windows/arm` or `darwin/arm`, so release binaries are no longer built for those two platforms.
ENHANCEMENTS:
* Bump actions/checkout from 2 to 7 ([#981](https://github.com/SumoLogic/terraform-provider-sumologic/pull/981))
* Bump hashicorp/setup-terraform from 3 to 4 ([#979](https://github.com/SumoLogic/terraform-provider-sumologic/pull/979))
* Bump actions/setup-go from 5 to 6 ([#980](https://github.com/SumoLogic/terraform-provider-sumologic/pull/980))
* Bump actions/create-github-app-token from 2 to 3 ([#967](https://github.com/SumoLogic/terraform-provider-sumologic/pull/967))
* Bump actions/github-script from 7 to 9 ([#966](https://github.com/SumoLogic/terraform-provider-sumologic/pull/966))
* Bump dorny/paths-filter from 3 to 4 ([#968](https://github.com/SumoLogic/terraform-provider-sumologic/pull/968))

## 3.4.0 (November 19, 2026)
BUG FIXES:
* `sumologic_role_v2`: `selection_type` is now validated at plan time and must be one of `All`, `Allow` or `Deny` (an empty value still defaults to `All`). Previously an invalid value such as `AllViews` reached the API and failed with an opaque HTTP 500.

DOCS:
* Data collection source resources: fixed the examples of `sumologic_http_source`, `sumologic_metadata_source`, `sumologic_local_windows_event_log_source`, `sumologic_o365_audit_source`, `sumologic_gcp_metrics_source` and `sumologic_azure_metrics_source` so each is valid and self-contained (collector and variables declared). Added examples to `sumologic_azure_event_hub_log_source`, `sumologic_kinesis_log_source` and `sumologic_s3_audit_source`, documented every source-specific argument (defaults, allowed values, forces-new), and linked the matching Sumo Logic help pages.
* `sumologic_muting_schedule`: Fixed the examples, which used a `start_date` in the past that the schema rejects, and documented that `start_date` must not be earlier than yesterday.
* `sumologic_slo`, `sumologic_slo_folder`, `sumologic_monitor_folder`: Fixed examples that were incomplete or referenced resources they did not declare.
* `sumologic_muting_schedule`, `sumologic_slo`, `sumologic_slo_folder`, `sumologic_monitor_folder`: Documented every remaining argument and exported attribute, including `parent_id`, `content_type`, `type`, `version` and the created/modified fields.
* `sumologic_cse_automation`, `sumologic_cse_insights_resolution`, `sumologic_cse_inventory_entity_group_configuration`: Fixed the examples (added the required `enabled`, used the allowed `NoAction` parent and `user` inventory type), fixed the `playbook_id` and `suppressed` argument names, corrected which arguments are required, and documented every argument and exported attribute, including allowed values and server-side validation.
* `sumologic_user`: Fixed the example, which referenced an attribute that `sumologic_role` does not have, added examples for a deactivated user and for transferring content on deletion, and documented limits and `transfer_to` behavior.
* `sumologic_data_forwarding_rule`: Made both examples self-contained (they now declare the destination and Scheduled View they reference), and documented allowed values, defaults and destroy behavior.
* `sumologic_parser`: Fixed the second example (it was missing the required `stanzas`), gave each example a title and a self-contained config, and documented defaults, whitespace handling, move-on-change of `parent_id`, locked and system parser behaviour, and destroy behaviour.

FEATURES:
* New resource `sumologic_usage_attribution_config`: turn usage attribution (Granular Usage Visibility) on or off and set its custom tags.
* New data source `sumologic_usage_attribution_config`: read the usage attribution configuration, including the custom tags, breakdown options and dashboard ID.
* **New Data Source:** `sumologic_data_pipeline` - Retrieve details of a Sumo Logic data pipeline, including its full routing/processing node graph.
* **New Resource:** `sumologic_data_pipeline` - Manage a Sumo Logic data pipeline's metadata, routing/processing node graph, and enabled state.
* **New Data Source:** `sumologic_data_pipeline_test` - Run sample data through an inline data pipeline definition and inspect how each message is transformed at every node and processor.

ENHANCEMENTS:
* `sumologic_data_pipeline`: `name` and `description` can now be updated in place instead of forcing a destroy and recreate.
* `sumologic_data_pipeline`: Added support for `processing_group` nodes and their `processor` list, including a `filter_expression` and `is_enabled` on `node`.

## 3.3.8 (November 11, 2026)
DOCS:
* `sumologic_policies`: Added one example per use case, allowed values and limits for every argument, and destroy and side-effect notes.
* `sumologic_policies`: Clarified that `access_keys_lifetime_in_days` applies to all access keys in the organization, including deactivated ones and keys created later.
* `sumologic_content`: Added an example of a scheduled search with multiple notifications using the `notifications` array in `searchSchedule`.

ENHANCEMENTS:
* `sumologic_dashboard`: Added `traces_query_data` to panel `query` blocks, so `traces_list_panel` filters (application, service, deployment.environment, etc.) are deployed and exported.

BUG FIXES:
* `sumologic_dashboard`: Fixed a panic when creating or updating a `traces_list_panel` with `queries`. `query_type` now accepts `Traces`, `query_string` is optional (trace queries send an empty string), and exporting a `traces_list_panel` no longer drops `visual_settings`.
* `sumologic_policies`: Add optional `oauth_cimd_policy`, `unused_access_keys_disable_after_in_days` and `access_keys_lifetime_in_days` to configure the OAuth Clients (CIMD), Unused Access Keys Deactivation and Access Keys Expiration policies.

## 3.3.7 (November 9, 2026)
DOCS:
* Added  missing `admin_mode` and `base_url` entries to the provider Argument Reference.
* Added documentation for the `sumologic_monitor_folder` data source, which was added in 3.1.2 without a docs page.
FEATURES:
* **New Resource:** `sumologic_parser` - Manage parsers in the Parsers library (`/v1/parsers`).
* **New Resource:** `sumologic_parser_folder` - Manage folders in the Parsers library, for organizing `sumologic_parser` resources.
* `sumologic_cse_sigma_rule`: Creates a Cloud SIEM match rule from a Sigma rule ID. The converted fields are copied into the new rule, which is marked as originating from Sigma.
ENHANCEMENTS:
* `sumologic_monitor`: `time_range` in logs/metrics static, missing data and anomaly trigger conditions now also accepts 3 days (`72h`, `3d`, `4320m` and their negative forms), for orgs that have had their time range limit raised.
BUG FIXES:
* `sumologic_dashboard`: Exporting a `service_map_panel` no longer drops `visual_settings` and `show_remote_services`.

## 3.3.6 (October 22, 2026)
BUG FIXES:
* `sumologic_monitor`, `sumologic_monitor_folder`, `sumologic_slo`, `sumologic_slo_folder`, `sumologic_muting_schedule`, `sumologic_token`: Server-managed fields (`version`, `created_at`, `created_by`, `modified_at`, `modified_by`, `is_mutable`, `is_system`, plus `is_locked` on monitors and monitor folders) are now `Computed` only instead of `Optional` and `Computed`. Setting them in configuration was never meaningful and is now rejected.

## 3.3.5 (October 13, 2026)
ENHANCEMENTS:
* `sumologic_scan_budget`: Added `caller_modules` field to specify which caller modules the budget applies to.

## 3.3.4 (October 6, 2026)
ENHANCEMENTS:
* `sumologic_http_source`: Added `json_unrolling` and `json_unroll_settings` fields. When enabled, log messages containing a JSON array at the specified `path` are split into individual log messages per array element, with each element optionally nested under a `field_name` key.
* `sumologic_data_archiving_destination`: Added `Ec2Credential` as an `authentication_mode` for `S3` destinations. The Installed Collector uses the IAM instance profile of its EC2 host, so no credential arguments are needed.

## 3.3.3 (September 23, 2026)
ENHANCEMENTS:
* `sumologic_monitor`: Added `query_time_type` argument to support searchable time for Logs monitors. Valid values are `searchableTime` and `messageTime`. Only applicable when `monitor_type` is `Logs`.

## 3.3.2 (Sep 2, 2026)
ENHANCEMENTS:
* `sumologic_lookup_table`: Added `content` argument to populate a lookup table's rows with CSV data (e.g. via `file()`), addressing [#202](https://github.com/SumoLogic/terraform-provider-sumologic/issues/202).

BUG FIXES:
* Fixed `sumologic_source_template` acceptance tests failing with `SchemaBaseNotFoundException` by adding the required `version` field to `schema_ref` in test configurations.

## 3.3.1 (Aug 20, 2026)
FEATURES:
* **New Resource:** `sumologic_data_archiving_destination` - Manage data archiving destinations for `S3`, `Syslog`, `Hitachi`, and `RestAPI` targets.

## 3.3.0 (Aug 11, 2026)
FEATURES:
* **New Resource:** `sumologic_async_aws_lambda_invocation` - Asynchronously invoke an AWS Lambda function with support for AWS named profiles, enabling multi-account deployments.

ENHANCEMENTS:
* `sumologic_s3_logging_lambda_enable` (renamed from `sumologic_lambda_invoke_action`): Added `region` and `aws_profile` arguments to support explicit AWS region configuration and named AWS credential profiles, enabling multi-account deployments.

BUG FIXES:
* Updated `sumologic_cse_match_list` to handle cases where case differences in values and empty expirations resulted in plan diffs with no functional changes. These will no longer result in a plan diff.

ENHANCEMENTS:
* `sumologic_log_search`: Added support for multiple notifications in a schedule via the new `notifications` block. The existing singular `notification` block remains supported for backward compatibility.

## 3.2.10 (Jul 15, 2026)
FEATURES:
* **New Resource:** `sumologic_data_mask_rule` - Manage data mask rules for masking sensitive data in search results at query time using regex patterns.
* **New Data Source:** `sumologic_data_mask_rule` - Look up an existing data mask rule by its ID.
* **New Data Source:** `sumologic_data_mask_rules` - List all data mask rules.

ENHANCEMENTS:
* Added `collapsible_panel` support to `sumologic_dashboard` resource, allowing panels to be grouped into collapsible sections with configurable `collapsed` state and `collapsible_panel_child_keys`.
* `sumologic_cse_match_list`: use bulk delete API for match list items instead of individual deletes, batching in groups of 1000.

BUG FIXES:
* Fixed `sumologic_cse_match_list` producing a non-empty plan on every apply by excluding the computed `id` from the items set
  hash.

DOCS:
* Added documentation for `collapsible_panel` block in `sumologic_dashboard` resource, including argument descriptions and example usage.

## 3.2.9 (Jun 30, 2026)
FEATURES:
* **New Resource:** `sumologic_lambda_invoke_action` - Invoke AWS Lambda functions for enabling S3 logging and auto-enable operations.

BUG FIXES:
* Fixed `sumologic_source_template` deletion failing with "Enabled source template cannot be deleted" by disabling the template before issuing the delete call.
* Fixed `resource_sumologic_cse_aggregation_rule` and `resource_sumologic_cse_outlier_rule` so that they don't see a perpetual plan diff when Sumo internally updates a non-overridable field. The fix adjusts non-overrideable fields to be Optional & Computed, which allows those fields to be read from the API during an override instead of asserting a hardcoded value. Logic has been added to ensure these fields are still required during a create.

DOCS:
* Fixed documentation for `sumologic_s3_archive_source` to clarify it creates a source for ingesting from an S3 archive bucket (not an Archive Destination). Added a note pointing to the Archive Management UI for creating archive destinations. Fixed incorrect `content_type` value in example usage (`AwsS3Bucket` → `AwsS3ArchiveBucket`).
* Added documentation for `sumologic_data_mask_rule` resource and data sources.

## 3.2.8 (May 11, 2026)

ENHANCEMENTS:
* Added `disallow_weak_passwords` field to `sumologic_password_policy` resource to support the Disallow Weak Passwords setting introduced in the Sumo Logic password policy API.

## 3.2.7 (April 29, 2026)

ENHANCEMENTS:
* Added `region` field to `authentication` block of `sumologic_kinesis_log_source` to support non-standard AWS partitions such as EU Sovereign Cloud (`eusc-de-east-1`).

## 3.2.6 (April 28, 2026)
* Add support for EU Sovereign Cloud region

DOCS:
* Added documentation for `direction` field in `logs_anomaly_condition` and `metrics_anomaly_condition` for `sumologic_monitor` resource
* Added Sumo help docs link for `sumologic_event_extraction_rule` resource documentation.

BUG FIXES:
* Bumped `hc-install` (transitive dependency from `terraform-plugin-sdk/v2`) from v0.9.3 to v0.9.4 to fix acceptance test failures caused by an expired HashiCorp GPG key

## 3.2.5 (March 25, 2026)

FEATURES:
* **New Resource:** sumologic_o365_audit_source - Collect Office 365 audit logs using Azure AD App Registration authentication
* **New Resource:** sumologic_event_extraction_rule (GH-840) [Beta]

BUG FIXES:
* Fixed `base_url` provider configuration to properly read from `SUMOLOGIC_BASE_URL` environment variable at runtime

## 3.2.4 (February 18, 2026)

DOCS:
* Updated description for intervalTimeType in create log search parameters after searchable time GA

ENHANCEMENTS:
* Updated sumologic_http_source resource and data source:** Added `token` and `base_url` computed attributes to expose use in authentication via header

## 3.2.3 (January 28, 2026)
ENHANCEMENTS:
* Added update support for `sumologic_ot_collector` resource.
* Suppressed system-managed `sumo.disco.*` tags so they no longer appear in Terraform plans or state when reading OT Collectors.
* Added IsEnabled field in `sumologic_source_template` resource.
* Added enable/disable support to the `sumologic_source_template` resource.
* Updated endpoint for `sumologic_source_template` resource to use the open API standard.

BUG FIXES:
* Fix for failing content test case for scheduled searches

BUG FIXES:
* Fixed collector creation error by including all fields in initial create request.

## 3.2.2 (January 6, 2026)
DOCS:
* Added searchableTime description for intervalTimeType in create log search parameters

## 3.2.1 (December 4, 2025)
DOCS:
* Fixed a typo in the resource documentation for sumologic_cse_tag_schema
BUG FIXES:
* Fixed sumologic_cse_match_list to support more than 10000 match list items

ENHANCEMENTS:
* Document scan_interval parameter for Azure Metrics source

## 3.2.0 (November 21, 2025)
* Add support for Zurich region

## 3.1.8 (November 11, 2025)
BUG FIXES:
* Fixed validation error when updating roles with selection_type="Deny" 

## 3.1.7 (October 31, 2025)

ENHANCEMENTS:
* Add auto_pause_enabled support for scheduled_view

## 3.1.6 (October 10, 2025)

DOCS:
* Updated monitor documentation with a few trigger condition fields that were missing.
* Added support to manage CSOAR playbooks.
FEATURES:
* **New Resource:** sumologic_azure_metrics_source (GH-710), macros (SUMO-260843), sumologic_csoar_playbook (CSOAR-3990)

## 3.1.5 (September 9, 2025)

ENHANCEMENTS:
* Moved Capabilities from List to Set in Roles V2 API

## 3.1.4 (August 26, 2025)

ENHANCEMENTS:
* Added support for overriding sumo built-in rules
* Updated Terraform version in GitHub Actions tests to 1.7.5

BUG FIXES:
* Add region filter support to sumologic_azure_metrics_source

## 3.1.3 (August 6, 2025)

BUG FIXES:
* Corrected selection_type configuration in RolesV2 resources.

FEATURES:
* The **sumologic_role_v2** resource has been promoted from Beta to General Availability (GA).
*  **New Resource:** sumologic_local_windows_event_log_source (GH-785)

MAINTENANCE:
* Removed obsolete comments about auto-generated code. All code in this repo is eligible for by-hand modification.
* Add a [guide for contributors](CONTRIBUTING.md)

## 3.1.2 (July 24, 2025)

ENHANCEMENTS:
* **Updated sumologic_monitor resource:** Added support for automated playbooks in monitors
* **New Data Source:** sumologic_monitor_folder

BUG FIXES:
* Corrected example usage in documentation for sumologic_cse_outlier_rule

## 3.1.1 (July 8, 2025)

ENHANCEMENTS:
* Added IntervalTimeType Field to configure time types for Log_Search resource
* Add timezone support for scheduled_view

BUG FIXES:
* Corrected capabilities documentation for role_v2

## 3.1.0 (May 28, 2025)

ENHANCEMENTS:
* Upgrade to [v2 of the Terraform Plugin SDK Go module](https://developer.hashicorp.com/terraform/plugin/sdkv2/guides/v2-upgrade-guide#version-2-of-the-module)

BUG FIXES:
* Fix a typo when reading a sumologic_cse_entity_normalization_configuration
* Fix a type conversion error in the log mapping resource

## 3.0.12 (May 21, 2025)

## 3.0.11 (May 20, 2025)

FEATURES:
* **New Data Source:** sumologic_partition
* **New Data Source:** sumologic_partitions

ENHANCEMENTS:
* Add support for searchable time for dashboard field time_source

BUG FIXES:
* When the email of a sumologic_user is changed, instead of silently doing nothing, an error will be raised to the user

DOCS:
* Updated content docs to include examples of different alerts

## 3.0.10 (May 6, 2025)

BUG FIXES:
* Fix the log mapping resource to no longer error out when empty strings are included in skipped_values
* Fix the log mapping resource to no longer default to a skipped_index of 0 when no skipped_index is specified

## 3.0.9 (April 28, 2025)

FEATURES:
* **New Data Source:** sumologic_apps

BUG FIXES:
* Prevent user-initiated updates to the analytics_tier field in the partition resource, while allowing Terraform to reconcile state changes resulting from backend-driven updates (e.g., Flex migrations).

ENHANCEMENTS:
* Improve error message when an API URL is constructed with missing parameters
* sumologic_ingest_budget_v2 can be imported by ID or by name

## 3.0.8 (April 1, 2025)

BUG FIXES:
* Properly send optional webhook notification payload value
* RoleV2 creation will no longer time out when selection_type is not specified
* RoleV2 update will not remove all assigned users
* Removed reference of Realtime in scheduled search documentation page

MAINTENANCE:
* Bump version of golang.org/x/net to v0.35.0
* Bump version of google.golang.org/grpc to v1.67.0

## 3.0.7 (March 20, 2025)

FEATURES:
* **New Resource:** sumologic_source_template (GH-708)
* **New Resource:** sumologic_ot_collector (GH-708)

MAINTENANCE:
* If a PR author forgets to update this change log, then a comment will be automatically added to the PR to remind them

## 3.0.6 (March 10, 2025)

FEATURES:
* Add support for CSE strict custom insights

## 3.0.5 (March 3, 2025)

ENHANCEMENTS:
* Add support for monitor frequency configurability

BUG FIXES:
* Polling source paths without `use_versioned_api` will not show an incorrect diff in the `terraform plan`

## 3.0.4 (February 4, 2025)
BUG FIXES:
* Fixed issue with release artifacts

## 3.0.3 (January 31, 2025)
FEATURES:
* **New Resource:** sumologic_metrics_search_v2

## 3.0.2 (January 29, 2025)
FEATURES:
* **New Resource:** sumologic_scan_budget

## 3.0.1 (January 17, 2025)
ENHANCEMENTS:
* Add support for update method to change state of the fields resource

## 3.0.0 (December 09, 2024)
REMOVALS:
* resource_sumologic_ingest_budget : remove deprecated resource.
* resource_sumologic_collector_ingest_budget_assignment: remove deprecated resource. 

ENHANCEMENTS:
* Add support for MetricsAnomalyCondition to Monitor resource (GH-698)

BUG FIXES:
* Fixed typo in connection.html.markdown documentation

## 2.31.5 (October 04, 2024)
ENHANCEMENTS:
* Added *index_id* attribute to sumologic_scheduled_view. (GH-691)
* Added support for configuring sumologic_data_forwarding_rule for sumologic_scheduled_view. (GH-691)

BUG FIXES:
* Fix analytics_tier case sensitivity in resource_sumologic_partition (GH-692)
* Remove regex match in resource_sumologic_log_search (GH-693) 

## 2.31.4 (September 19, 2024)
* **New Resource:** sumologic_data_forwarding_destination (GH-678)
* **New Resource:** sumologic_data_forwarding_rule (GH-688)

## 2.31.3 (August 28, 2024)
ENHANCEMENTS:
* Add time source and parse mode to dashboard search panel query (GH-679)

## 2.31.2 (August 2, 2024)
ENHANCEMENTS:
* Add IsIncludedInDefaultSearch field to partition resource (GH-674)

BUG FIXES:
* Fix cse_log_mappings resource conversion affecting import (GH-675)

## 2.31.1 (July 2, 2024)
BUG FIXES:
* Fix use_versioned_api default value discrepancy (GH-650)

## 2.31.0 (June 28, 2024)
ENHANCEMENTS:
* Add support for AnomalyLogCondition to Monitor resource (GH-653)

BUG FIXES:
* Upgrade GoLang to handle new module versions and prevent future CVE (GH-666)
* Upgrade GoLang modules (x/net, protobuf, go-retryablehttp, go-getter) to address CVE (GH-667)

## 2.30.1 (June 6, 2024)
BUG FIXES:
* Corrected examples and removed dataType in the Fields terraform documentation (GH-648)

## 2.30.0 (May 21, 2024)
FEATURES:
* resource/sumologic_muting_schedule: Added support for Muting Schedule for an alert group (GH-601)
* **New Resource:** sumologic_role_v2 (GH-651)
* **New Data Source:** sumologic_role_v2 (GH-651)
* **New Resource:** sumologic_azure_event_hub_log_source (GH-626)

BUG FIXES:
* Speed up match list updates. (GH-645)

## 2.29.0 (April 9, 2024)

FEATURES:
* Added support for signal suppression window size in CSE Rules. (GH-641)

ENHANCEMENTS:
* Added support for custom window sizes for the CSE Rules (Aggregation, Chain, Threshold). (GH-623)

BUG FIXES:
* Fix error while importing monitor having timeZone as `null` in the Email notification object. (GH-637)
* Fix perpetual diff in Extraction Rules by normalizing the parse expression.
* Fix `resource_sumologic_cse_match_list` timing out when updating match list items (GH-640)

## 2.28.3 (March 5, 2024)

BUG FIXES:
* Update module dependencies to pick up security fixes. (GH-602)

## 2.28.2 (February 1, 2024)

BUG FIXES:
* Uses the recently added API support for `rule_ids` for CSE Rule Tuning Expressions to fix the resource import functionality. (GH-612)
* Updated logging of Response to print Status instead of Status code. (GH-610)
* Added error handler to log failed request with correct Error code in response. (GH-610)

## 2.28.1 (January 19, 2024)

ENHANCEMENTS:
* Added support for `dynamic_severity` for the CSE Custom Insight. (GH-607)

BUG FIXES:
* Minor fixes enabling proper resource import for CSE Rules (`severity`, `severity_mapping`, `aggregation_functions`). (GH-606)

## 2.28.0 (November 23, 2023)
FEATURES:
* resource/sumologic_monitor: Added support for setting `time_zone` at Monitor level for notifications content (GH-586)

BUG FIXES:
* Fixes `resource_sumologic_cse_match_list` constant change when defining a match list containing a custom column using the custom columns name instead of ID (GH-591)

## 2.27.0 (September 28, 2023)
FEATURES:
* **New Resource:** sumologic_cse_tag_schema (GH-575)
* **New Resource:** sumologic_cse_context_action (GH-573)

ENHANCEMENTS:
* resource/sumologic_cse_inventory_entity_group_configuration: Add new fields to support enhanced functionality. (GH-495)

DEPRECATIONS:
* resource/sumologic_cse_inventory_entity_group_configuration: Deprecated `groups` in favor of `inventory_key`, `inventory_value`. (GH-495)

BUG FIXES:
* Fixes `resource_sumologic_cse_match_list` Unable to add new items to match list (GH-579)

## 2.26.0 (September 7, 2023)
FEATURES:
* **New Resource:** sumologic_muting_schedule (GH-569)
* resource/sumologic_monitor: Added support for associating tags with a Monitor.

## 2.25.0 (August 8, 2023)
FEATURES:
* **New Resource:** sumologic_metrics_search (GH-528)
* **New Resource:** sumologic_rum_source (GH-547)
* Add `budgetType` support for sumologic_ingest_budget_v2 (GH-549)

BUG FIXES:
* Enforce non-empty string validation of `default_normalized_domain` and `domain_mappings` in cse_entity_normalization resource. (GH-540)
* Fixes `sumologic_s3_source` to allow setting `use_versioned_api` parameter to `false`. (GH-555)

DEPRECATIONS:
* resource_sumologic_ingest_budget : Deprecated in favour of `resource_sumologic_ingest_budget_v2`.

## 2.24.0 (June 22, 2023)
FEATURES:
* **New Resource:** sumologic_cse_outlier_rule (GH-532)
* Add new optional `global_signal_suppression_window` field to sumologic_cse_insights_configuration (GH-533)

BUG FIXES:
* Enforce validation of `group_by_fields` in cse_*_rule resources, on non empty string elements. (GH-535)
* Fixes `resource_sumologic_cse_match_list` to allow for match lists with more than 1000 items to be created. (GH-536)

## 2.23.0 (May 24, 2023)
FEATURES:
* **New Resource:** sumologic_log_search (GH-432)
* **New Resource:** sumologic_s3_archive_source (GH-524)

BUG FIXES:
* Enforce validation of `inventory_type` for sumologic_cse_inventory_entity_group_configuration ( fix documentation too ) (GH-521)

## 2.22.1 (May 15, 2023)
FEATURES:
* resource/sumologic_slo: Added support for associating tags with an SLO

## 2.22.0 (March 23, 2023)
FEATURES:
* resource/sumologic_monitor: Added support for creating SLO Monitors with multiple burn rates (GH-499)
* Add new optional `resolution_payload` field to connection resource and `resolution_payload_override` field to notifications section of monitor resource (GH-482)
* **New Resource:** sumologic_local_file_source (GH-477)

BUG FIXES:
* Remove thresholdType field under searchSchedule in content resource (GH-483)

DEPRECATIONS:

* resource/sumologic_monitor: Deprecated `burn_rate_threshold` and `time_range` in favor of `burn_rate` inside `slo_burn_rate_condition` block (GH-499)

## 2.21.0 (February 27, 2023)
FEATURES:
* **New Resource:** sumologic_cse_first_seen_rule (GH-476)
* **New Resource:** sumologic_cse_automation (GH-467)
* Add new optional `min_data_points` field to metrics monitor trigger_conditions (GH-464)
* Added support to manage monitor based SLOs (GH-480)

BUG FIXES:
* Added validations to fail if no trigger conditions defined in monitor resource (GH-463)
* Fixed validation on connection name to match with UI/API (GH-478)
* Corrected SLO examples in the SLO terraform documentation (GH-481)
* Fixed Sumo help docs link in SLO documentation (GH-481)

## 2.20.0 (December 15, 2022)
FEATURES:
* **New Resource:** sumologic_cse_custom_match_list_column (GH-462)

BUG FIXES:
* Fix typo on cse_match_list documentation (GH-461)

## 2.19.2 (November 4, 2022)
ENHANCEMENTS:
* Suppress diffs for equivalent values of some time attributes. This should reduce output of `terraform plan` that didn't disappear after running `terraform apply`. (GH-442)
* Add better validation and documentation for some time attributes (GH-443)

## 2.19.1 (October 6, 2022)
FEATURES:
* Add new optional `resolution_window` field to resource/sumologic_monitor (GH-418)

BUG FIXES:
* CSE rules hard failing if passing tags with empty strings. (GH-445)
* Return error when unable to read collectors. (GH-446)

## 2.19.0 (September 20, 2022)
FEATURES:
* **New Resource:** sumologic_cse_entity_normalization_configuration (GH-430)

ENHANCEMENTS:
* Updated maxdepth level for hierarchy resource (GH-433)

## 2.18.2 (September 1, 2022)
BUG FIXES:
* Fix bug for validation for monitor name and description regex (GH-428)

## 2.18.1 (August 31, 2022)

BUG FIXES:
* Fix compliance period validation for SLOs (GH-424)
* Adding validations for name, description and payload_override in monitors (GH-420)

## 2.18.0 (August 8, 2022)

FEATURES:
* **New Resource:** sumologic_installed_collector (GH-182)

ENHANCEMENTS:
* Upgraded dependencies (GH-393)

## 2.17.0 (July 28, 2022)
FEATURES:
* **New Resource:** sumologic_cse_entity_entity_group_configuration (GH-376)
* **New Resource:** sumologic_cse_inventory_entity_group_configuration (GH-376)
* Add new optional `notification_group_fields` field to resource/sumologic_monitor (GH-403)
* Add new optional `obj_permission` set to resource/sumologic_monitor for Fine Grain Permission (FGP) support (GH-397)
* Add use_versioned_api parameter for s3 source (GH-401)

BUG FIXES:
* Default to NIL for optional timezome field in SumoLogic source (GH-392)
* Allow Monitor move between Monitor folders (GH-405)

## 2.16.2 (June 12, 2022)

BUG FIXES:
* Monitor Folder provider now handles more error codes: "api_not_enabled", in addition to: "not_implemented_yet" (GH-389)

## 2.16.1 (June 6, 2022)

BUG FIXES:
* Allow locator field in DefaultDateFormat to be empty (GH-384)

## 2.16.0 (May 20, 2022)

FEATURES:
* Add new optional `obj_permission` set to resource/sumologic_monitor_folder for Fine Grain Permission (FGP) support (GH-373)

BUG FIXES:
* Fix bug in cse match list items creation (was timing out due to StateChangeConf on an infinite loop) (GH-377)

## 2.15.0 (May 13, 2022)

FEATURES:
* **New Data Source:** `sumologic_folder` (GH-374)
* **New Resource:** `sumologic_slo` (GH-362)
* **New Resource:** `sumologic_slo_folder` (GH-362)
* Add support for slo based monitors (GH-363)
* Add new optional `alert_name` field to resource/sumologic_monitor (GH-359)


BUG FIXES:
* Add CRITICAL as a valid value for cse_custom_insight severity field (GH-367)
* Fix bug preventing to create more than 100 cse match list items within a cs_match_list (GH-368)

## 2.14.0 (March 30, 2022)

FEATURES:
* **New Resource:** sumologic_cse_match_list (GH-353)

ENHANCEMENTS:
* Add support for SumoCloudSOAR webhook connection (GH-352)

## 2.13.0 (February 24, 2022)

FEATURES:
* **New Resource:** sumologic_content_permission (GH-340)

ENHANCEMENTS:
* Add support for importing folder resource (GH-345)
* Allow AtLeastOnce resolution conditions for Metrics monitors  (GH-346)

## 2.12.0 (February 7, 2022)

FEATURES:
* **New Resource:** Gcp Metrics Source `sumologic_gcp_metrics_source` (GH-329, 332)

ENHANCEMENTS:
* Add support for OTLP in HTTP source resource (GH-335)
* Add backoff on http 429s (GH-338)
* Add `domain` field to the dashboard resource (GH-341)

BUG FIXES:
* Fix to allow more than one topology_label for Dashboard resource (GH-336)
* sumologic_cse_log_mapping split_index as int (GH-333)

## 2.11.5 (December 14, 2021)

BUG FIXES:

* Set admin mode in PostRawPayload method (GH-322)

## 2.11.4 (November 19, 2021)

BUG FIXES:

* Fix unexpected end of JSON input error in folder and dashboard resources (GH-319)

## 2.11.3 (November 17, 2021)

BUG FIXES:

* Fix provider crash when user / role data source is declared with a non-existent identifier (GH-316)

## 2.11.2 (November 11, 2021)

ENHANCEMENTS:

* Add support for SNS subscription in polling sources (GH-311)

## 2.11.1 (November 8, 2021)

FEATURES:

* **New Datasource:** sumologic_user (GH-299)

BUG FIXES:

* Fix occurrence_type for metrics resolution conditions (GH-297)
* Relaxed validation for monitor time range (GH-306)

## 2.11.0 (October 19, 2021)

FEATURES:

* **New Resource:** sumologic_cse_rule_tuning_expression (GH-281)
* **New Resource:** sumologic_cse_entity_criticality_config (GH-275)
* **New Resource:** sumologic_cse_custom_entity_type (GH-275)
* **New Resource:** sumologic_cse_insights_resolution (GH-274)
* **New Resource:** sumologic_cse_insights_status (GH-274)
* **New Resource:** sumologic_cse_insights_configuration (GH-274)
* **New Resource:** sumologic_cse_log_mapping (GH-284)
* **New Datasource:** sumologic_cse_log_mapping_vendor_product (GH-284)
* **New Resource:** sumologic_cse_aggregation_rule (GH-290)
* **New Resource:** sumologic_cse_chain_rule (GH-290)
* **New Resource:** sumologic_cse_match_rule (GH-287)
* **New Resource:** sumologic_cse_threshold_rule (GH-287)
* **New Resource:** sumologic_cse_custom_insight (GH-289)

BUG FIXES:

* Fix hierarchy without a filter not being accepted

## 2.10.0 (September 22, 2021)

* Add a provider option `admin_mode`

FEATURES:

* **New Resource:** sumologic_hierarchy (GH-260)
* **New Resource:** sumologic_cse_network_block (GH-271)

POTENTIALLY BREAKING CHANGES:

* resource/sumologic_policies: Changed all policies to be required. Configurations might need to be updated in
  case some policies were not specified previously. (GH-279)

DEPRECATIONS:

* resource/sumologic_monitor: Deprecated `triggers` in favor of `trigger_conditions` (GH-267)

## 2.9.10 (August 24, 2021)

FEATURES:

* **New Resource:** sumologic_policies (GH-248)
* Add a new optional field `playbook` to resource/sumologic_monitor.
* Add a new optional field `evaluation_delay` to resource/sumologic_monitor.

## 2.9.9 (August 12, 2021)

BUG FIXES:

* resource/sumologic_monitor: Removed deprecation warning for `triggers`.
* seperated docs for sumologic_monitor_folder from docs for sumologic_monitor.
* resource/sumologic_monitor: Fixed docs for `trigger_conditions`.

FEATURES:

* Adding "entityId" as part of SAML API response object.

## 2.9.8 (July 30, 2021)

FEATURES:

* Add support for ServiceNow Incident and Event webhook connection (GH-250)
* Add support for new detection methods to sumologic_monitor (GH-239)

DEPRECATIONS:

* resource/sumologic_monitor: Deprecated `triggers` in favor of `trigger_conditions` (GH-239)

BUG FIXES:

* datasource/sumologic_http_source: fix int64 conversion for `collector_id` (GH-251)

## 2.9.7 (July 22, 2021)

ENHANCEMENTS:

* Upgrade GoLang to support arm_64 (GH-241)

## 2.9.6 (July 9, 2021)

BUF FIXES:

* Allow negative terse values for monitor threshold (GH-230)

## 2.9.5 (July 8, 2021)

ENHANCEMENTS:

* Add validation for monitor resource (GH-223)

BUG FIXES:

* Set error message on failure for content resource (GH-224)

## 2.9.4 (June 24, 2021)

FEATURES:

* **New Resource:** sumologic_token (GH-203)
* **New Datasource:** sumologic_admin_recommended_folder (GH-215)

ENHANCEMENTS:

* Remove requirement of placeholder values for `path` and `authentication` for `sumologic_gcp_source` resource (GH-205)
* Add assertion consumer url to terraform saml configuration (GH-200)

## 2.9.3 (April 26, 2021)

FEATURES:

* Add support Microsoft Teams as Connection Type (GH-186)

## 2.9.2 (April 13, 2021)

FEATURES:

* Kinesis Metrics Source (GH-176)

BUG FIXES:

* Handle optional time range in Panel (GH-175)

## 2.9.1 (March 19, 2021)

BUG FIXES:

* Role Data Source now supports names with spaces (GH-172)

ENHANCEMENTS:

* Trace Source Docs (GH-170)

## 2.9.0 (March 9, 2021)

FEATURES:

* Password Policy Resource (GH-161)
* SAML Resource (GH-163)

## 2.8.0 (February 19, 2021)

FEATURES:

* Dashboard (New) Native Terraform Support (GH-146)

## 2.7.1 (Febuary 11, 2021)

FEATURES:

* Import Scheduled Views (GH-152)
* Partitions now use `continuous` as default value for `analytics_tier` (GH-154)

## 2.7.0 (Febuary 5, 2021)

BUG FIXES:

* is_active is now required in sumologic_user, doc fixes
* monitor doc fixes and improvements

## 2.6.3 (January 15, 2021)

FEATURES:

* Roles Data Source (GH-136)

## 2.6.2 (December 23, 2020)

ENHANCEMENTS:

* Partitions now use isActive field to handle decommissioned partitions (GH-131)

## 2.6.1 (December 14, 2020)

ENHANCEMENTS:

* partitions now support import (GH-126)
* adds a new GCP source (GH-120)

## 2.6.0 (November 23, 2020)

FEATURES:

* **New Resource:** sumologic_subdomain (GH-114)

## 2.5.0 (November 13, 2020)

FEATURES:

* **New Resource:** sumologic_lookup_table (GH-87)

## 2.4.1 (November 5, 2020)

BUG FIXES:

* Updated docs for sumologic_cloud_to_cloud_source (GH-111)
* Monitors moving between folders (GH-107)

## 2.4.0 (November 3, 2020)

FEATURES:

* **New Resource:** sumologic_cloud_to_cloud_source (GH-93)

## 2.3.3 (October 16, 2020)

BUG FIXES:

* resource/sumologic_collector: Log when collector is nil. (GH-99)

## 2.3.2 (October 15, 2020)

DEPRECATIONS:

* resource/sumologic_monitor: Deprecated `action_type` in notifications in favor of `connection_type`. (GH-94)

DOCS:

* Improved docs for sumologic_monitor resources with webhook connection example

## 2.3.1 (October 15, 2020)

ENHANCEMENTS:

* Added `in` and `fed` to `environment` section (GH-96)

BUG FIXES:

* Fix a bug where `parse_expression` would present a diff without any changes (GH-95)
* Check for erros when getting collector from client (GF-92)

## 2.3.0 (September 29, 2020)

FEATURES:

* **New Resource:** sumologic_field (GH-82)

## 2.2.2 (September 11, 2020)

FEATURES:

* **New Resource:** sumologic_ingest_budget_v2 (GH-78)

## 2.2.1 (September 8, 2020)

FEATURES:

* **New Resource:** sumologic_monitor (GH-74)
* **New Resource:** sumologic_monitor_folder (GH-74)

## 2.2.0 (September 1, 2020)
DEPRECATIONS:

* resource/sumologic_polling_source: Deprecated in faovur of having individul sources for each content type currently supported. (GH-64)

FEATURES:

* **New Resource:** sumologic_aws_inventory_source (GH-69)
* **New Resource:** sumologic_aws_xray_source (GH-68)
* **New Resource:** sumologic_s3_source (GH-64)
* **New Resource:** sumologic_s3_audit_source (GH-64)
* **New Resource:** sumologic_cloudwatch_source (GH-64)
* **New Resource:** sumologic_cloudtrail_source (GH-64)
* **New Resource:** sumologic_elb_source (GH-64)
* **New Resource:** sumologic_cloudfront_source (GH-64)
* **New Resource:** sumologic_metadata_source (GH-61)

## 2.1.3 (July 30, 2020)
ENHANCEMENTS:
* Allow updates to content resources so that dashboard links do not exprie. This creates a known bug - do not update the name of a resource.

## 2.1.2 (July 24, 2020)
ENHANCEMENTS:
* Now parrt of the Terraform Registry - compatible with Terraform 0.13

## 2.1.1 (July 17, 2020)

DOCS:
* Add docs for common source properties ([#50](https://github.com/SumoLogic/terraform-provider-sumologic/pull/50))

BUG FIXES:
* Fix bug for detecting polling source path type changes on polling source ([#44](https://github.com/SumoLogic/terraform-provider-sumologic/pull/44))

## 2.1.0 (June 22, 2020)

ENHANCEMENTS:
* Add support for cloud watch metrics in the sumologic polling source ([#24](https://github.com/SumoLogic/terraform-provider-sumologic/pull/24))

DOCS:
* Fixed usage example for sumologic_content resource.

DEPRECATIONS:
* resource/sumologic_collector: Remove deprecated attributes `lookup_by_name` and `destroy` ([#32](https://github.com/SumoLogic/terraform-provider-sumologic/pull/32))
* resource/sumologic_sources: Remove deprecated attributes `lookup_by_name` and `destroy` ([#32](https://github.com/SumoLogic/terraform-provider-sumologic/pull/32))


## 2.0.3 (June 02, 2020)

BUG FIXES:

* Fix URL redirection to prod when no base url or deployment is provided ([#20](https://github.com/terraform-providers/terraform-provider-github/issues/20))

## 2.0.2 (May 29, 2020)

ENHANCEMENTS:

* Check for errors when setting aggregate values on read ([#8](https://github.com/terraform-providers/terraform-provider-github/issues/8))

BUG FIXES:

* Fixes updates to content items not being recognized ([#11](https://github.com/terraform-providers/terraform-provider-github/issues/11))

## 2.0.1 (April 30, 2020)

FEATURES:

* **New Resource:** `sumologic_connection` ([#3](https://github.com/terraform-providers/terraform-provider-github/issues/3))

## 2.0.0 (April 09, 2020)

FEATURES:

* **New Resource:** `sumologic_partition` ([#79](https://github.com/terraform-providers/terraform-provider-github/issues/79))
* **New Resource:** `sumologic_field_extraction_rule` ([#83](https://github.com/terraform-providers/terraform-provider-github/issues/83))
* **New Resource:** `sumologic_content` ([#85](https://github.com/terraform-providers/terraform-provider-github/issues/85))

ENHANCEMENTS:

* Travis running acceptance tests ([#92](https://github.com/terraform-providers/terraform-provider-github/issues/92))

BUG FIXES:

* resource/sumologic_partition: Fixes decomissioning of partitions ([#86](https://github.com/terraform-providers/terraform-provider-github/issues/86))

DEPRECATIONS:

* resource/sumologic_collector_ingest_budget_assignment: Deprecated in favor of assigning ingest budgets through the _budget field attribute of collectors ([#135](https://github.com/terraform-providers/terraform-provider-github/issues/135))
* resource/sumologic_collector: Deprecated `lookup_by_name` and `destroy` attributes ([#136](https://github.com/terraform-providers/terraform-provider-github/issues/136))
* resource/sumologic_sources: Deprecated `lookup_by_name` and `destroy` attributes ([#137](https://github.com/terraform-providers/terraform-provider-github/issues/137))
