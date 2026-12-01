# Changelog

## 0.16.1

- Set `behavior = "allowed"` on a TimeSlot to restrict rotation or task execution to allowed windows. Existing TimeSlots default to `freeze`.
- Override the behavior for an individual application, task or certificate template through its assignment. Change the override in place or use `default` to follow the shared definition.

## 0.16.0

- Create and import personal, team, or tenant-wide freeze periods with `azexecute_time_slot`. Look up an existing TimeSlot by UUID or exact name with the matching data source.
- Apply the same freeze period to applications, automation tasks, and certificate templates with `azexecute_time_slot_assignment`. Each assignment can be imported or removed independently.

## 0.15.0

- Set `token_scope = "full_account"` on a Vercel integration to use a Full Account token. Existing team connections keep their team scope.
- Configure Vercel delivery for rotated application secrets with `azexecute_application_vercel_delivery`. Choose projects, custom environments and which hosted environments to rebuild.
- Add variable updates, redeployment and access-token rotation to existing tasks with `azexecute_vercel_task_step`.
- Editing integration metadata preserves access tokens rotated by AZExecute.

## 0.14.1

- Configure group membership claims and optional claims for access, ID, and SAML tokens on `azexecute_application_request` and `azexecute_application`. Changes apply in place.

## 0.14.0

- Schedule automatic client secret rotation with `azexecute_application_secret_rotation`. Set the secret lifetime and renewal lead time. To configure rotation in the same apply as a new application request, set `wait_for_completion = true` and reference the request’s `application_entity_id`.
- Request initial Microsoft Entra group app-role assignments with `initial_group_role_assignments` on the application request. Use `azexecute_application_group_role_assignment` to manage, import, or remove an individual assignment.

## 0.13.8

- small bug fixes

## 0.13.7

- Correct documentation for in-place permission changes, confirmed deletion, and recovery after failed creation or timeouts.
- Document supported lifecycle boundaries, retained approved permissions, and differences between Terraform and portal workflows.
- Complete the provider navigation for all resources and data sources, and fix text encoding in integration references.
- No provider runtime behavior changes from 0.13.6.

## 0.13.6

- Update `api_permission_request` in place on both application resources, preserving resource, request, client and object IDs. Permission changes no longer replace the application.
- Submit added permissions through tenant approval policies. Cancel affected pending requests when removing permissions; retain already approved access and report that it must be revoked separately if required.
- Preserve creation approval history, recover current permission configuration on import and refresh, and reject unsupported edits on older APIs before writing.
- Recover interrupted permission updates in place, including after reverting configuration. Reject unexpected identity changes during refresh or update while retaining the existing state. Normal destroy and failed-creation cleanup remain supported.
- Retain group, membership, and event-listener state on ambiguous 404 responses or lost access. Older APIs without explicit absence responses now report an error instead of assuming deletion.
- Require confirmed deletion before releasing state, and reject missing or changed listener, group, and integration identities during refresh or update.

## 0.13.5

- Add AWS, Vercel, and GitHub integration resources and data sources, with friendly names, import, updates, and credential rotation.
- Add AWS federation settings lookup and complete setup examples linking application requests and integrations to new or existing groups.
- Allow group owners to assign their own AWS, Vercel, and GitHub integrations.

## 0.13.0

- Add `azexecute_azgroup` for local groups and Entra groups created under tenant group policy, with import, metadata updates, and drift reads.
- Retain Entra groups by default on destroy. Allow explicit deletion of Terraform-created Entra groups by a tenant administrator.
- Add `azexecute_azgroup_membership` for individual user, application, integration, and machine assignments without replacing other memberships.
- Add `azexecute_azgroup` and `azexecute_group_capabilities` data sources for existing groups and caller-specific creation policy.
- Preserve recovery identities and Terraform state when directory operations are unconfirmed or access is revoked.

## 0.12.5

- Expose `auto_approve_delegated_permissions` and `grant_admin_consent_for_delegated_permissions` through `azexecute_capabilities`, so modules can inspect delegated approval and tenant-wide consent policies independently.
- Return null for these capabilities when connected to an older server that does not expose them, rather than assuming a policy value.
- Clarify which permission types use the Terraform approval-flow setting, how administrators can resume eligible requests waiting for consent, and how registration preauthorization differs from outgoing permission requests.

## 0.12.4

- Remove enabled app roles and exposed scopes in one in-place apply, automatically disabling definitions before removal and preserving the application identity.
- Edit enabled role and scope definitions without a separate disable-and-save step, retaining their IDs and applying the requested enabled state.
- Remove obsolete pre-authorizations before deleting scopes, and retire old definitions before publishing replacement IDs that reuse their permission values.
- Retry confirmed permission transitions when directory propagation delays subsequent writes. Interrupted updates provide guidance to refresh and resume without replacing the application.

## 0.12.3

- Wait up to five minutes when application deletion is explicitly reported as unconfirmed or another application operation is still running. Resume cleanup of the same resource instead of failing the apply immediately.
- Retain Terraform state on deletion timeout or cancellation and provide guidance for resuming cleanup. Permission failures and unrelated conflicts still stop immediately.
- Clarify recovery of tainted resources after failed applies and partial deletion.

## 0.12.2

- Preserve generated identifier URIs and registration defaults when enabling waiting on an existing pending request.
- Expose `preserves_hidden_metadata` through the capabilities data source.
- Defer tenant-required metadata and app-role IDs supplied by other Terraform resources until apply, while still rejecting known missing required fields during plan.
- Preserve equivalent UUID casing, normalized text, and explicit empty optional strings; keep empty identifier-URI sets stable across refresh and apply.
- Retain application and owner state when responses are incomplete or do not confirm that the resource is missing.
- Retain state until deletion is confirmed, and apply application access and recovery checks when reading owners.
- Restore original API-permission request blocks during import to avoid unintended replacement. Changes to those blocks still require replacement; importing them does not grant consent.
- Preserve supplied elevated-permission metadata when tenant form controls are hidden. Value validation and required-field rules still apply.
- Report metadata compatibility problems before submitting changes, with actionable field-level guidance.
- Correct metadata drift in place. Report remaining mismatches with field names and request/resource identifiers while retaining state.
- Clarify cancellation, deletion, and recovery guidance for rejected requests, paused provisioning, and failed applies.

## 0.12.1

- Preserve both application resources in Terraform state when Microsoft Graph reports a dependency 404 during refresh or destroy. Only an AZExecute resource-not-found response means the resource is absent.
- Confirm Entra application and service-principal deletion before retiring requests, prevent conflicting provisioning and deletion operations, and support retrying partial deletion.
- Recover incorrectly retired requests and missing local application records without reporting live Entra objects as deleted. Tenant administrators can use **Clean up and retire** for verified orphaned requests; replacement creation keeps the name reserved while cleanup is required.
- Preserve normal Entra soft deletion; destroy does not permanently purge deleted items.

## 0.12.0

- Add optional `wait_for_completion`, `poll_interval_seconds` and `create_timeout_minutes` to `azexecute_application_request`. Waiting preserves request identity and stops on rejection or provisioning failures.
- Warn on asynchronous request refresh when provisioning needs attention or approval was rejected. Include the failed stage, safe Graph explanation and attempt reference in `status_reason`.
- Improve provisioning of exposed scopes and pre-authorized clients, including retries for propagation delays and removal of obsolete references before scope deletion. Previously paused requests still require an explicit retry.

## 0.11.7

- Update `display_name` and `description` in place on ready applications, preserving request, resource, client and object IDs in both application resources. Removing `description` explicitly clears it.
- Preserve approval history when updating application details.
- Detect conflicting name and description edits and report when a fresh plan is needed. Unsupported edits return an error instead of replacing the application.

## 0.11.6

- Preserve registered automation ownership automatically and repair missing directory ownership during authorized updates, without requiring the identity in `owner_object_ids`.
- Exclude implicit automation owners from Terraform ownership drift while supporting explicit inclusion and continuing to detect changes to other owners.
- Keep human-owner minimums and access checks enforced.

## 0.11.5

- Return field validation errors when registration editor values are cleared instead of throwing on null values.
- Keep an application's name reserved until cleanup is confirmed, and explain when directory propagation requires a retry.
- Refused cleanup leaves completed/imported requests unchanged. Both cleanup actions resolve lost application-creation responses, and Terraform create retries leave administrator-paused requests paused.
- Show retirement completion in the request flow.

## 0.11.4

- Explain approval rejection, provisioning, and `NeedsAttention` recovery separately, including request IDs and status reasons. Synchronous creation stops polling paused requests while retaining their identity.
- Add tenant-admin **Clean up and retire** for incomplete or rejected requests. Cleanup preserves history and allows the next refreshed plan to create a replacement.
- Reject owner updates that would remove the calling Terraform identity and lock it out.

## 0.11.3

- Reject permission values shared by `app_roles` and `exposed_scopes` during planning when values are known, and validate the combined registration before submitting updates. This catches invalid configurations before Microsoft Graph rejects them with a duplicate-values error.
- Improve request progress and failure reporting, and support cleanup of partially created applications.

## 0.11.2

- Report manually deleted applications as missing instead of leaving completed requests in `Provisioning`. Terraform refresh removes the old resource from state and the next apply submits a fresh request with the same name and new identifiers, subject to current tenant policy.
- Release the deleted request's Terraform name reservation while preserving approval history. Existing completed requests whose application was deleted before this fix are repaired during refresh or replacement creation.
- Retain state on access-denied and service failures for both application resources.

## 0.11.1

- Expose `minimum_additional_owners` in tenant capabilities and validate known owner sets during planning. Unknown owner IDs remain deferred to apply.
- Enforce the tenant's additional-owner minimum before creation, updates and owner removal. The original requester, service principals and deleted users do not satisfy the requirement; failures identify `owner_object_ids` and explain how to fix the request.

## 0.11.0

- Show every API validation error with its Terraform field name, nested item index, error code and one correlation reference across application, owner and event-listener operations.
- Fix validation failures when optional registration settings or permission requests are omitted.
- Report all metadata and permission-block validation issues, and distinguish invalid input from service timeouts and failures.

## 0.10.1

- Expand application-request documentation with app roles and scopes in the same request, a complete exposed-API example, optional pre-authorized clients, and Admin/User consent examples. Clarify approval behavior and the distinction between exposing scopes and requesting downstream API permissions for OBO.

## 0.10.0

- Submit complete registration configuration with application requests, for approval and server-side provisioning without a follow-up Terraform apply.
- Add authoritative `exposed_scopes` and `pre_authorized_applications` to both application resources, including drift detection and safe omission.
- Preserve compatibility with existing configurations.
- Upgrade existing application state without recreating requests or adopting unmanaged scopes.

## 0.9.0

- Adds `azexecute_event_listener` with CRUD, import, drift detection, explicit application/broad scope, automation task mappings, and TOPdesk actions.
- Configures protected secret/certificate runtime references without retrieving credential material into Terraform state.
- Reuses the public event API's ownership, task-access, tenant and approval rules.
- Does not automatically retry listener creation after an ambiguous failure, avoiding duplicate event automation.

## 0.8.0

- Adds authoritative Microsoft Entra app-role definitions through the optional
  `app_roles` set on both application resources.
- Detects manual app-role changes and restores configured display names, token
  values, descriptions, enabled state, and allowed member types.
- Preserves existing app roles when `app_roles` is omitted and supports an
  explicit empty set after roles have first been disabled.

## 0.7.1

- Fixes registration updates failing with `Provider produced inconsistent
  result after apply` when an immediate AZExecute or Microsoft Graph read
  returns the pre-update registration.
- Waits for registration changes to become visible before reporting success.

## 0.7.0

- Fixes perpetual update plans after in-place changes.
- Fixes HTTP 405 failures during application updates.
- Adds `azexecute_application_owner` for atomic, independently managed owners
  on pending requests and provisioned applications.
- Supports inline authoritative ownership, individual owner resources, or
  unmanaged ownership without unsafe read-modify-write races.
- Documents native Terraform `lifecycle.ignore_changes` behavior and ownership
  mode conflicts.

## 0.6.1

- Adds authoritative application ownership through `owner_object_ids`.
- Refresh detects manual owner changes; apply adds missing owners and removes
  unexpected owners in both Microsoft Entra and AZExecute.
- Expands Azure DevOps examples with metadata, registration, ownership, and
  permission-request options.

## 0.6.0

- AZExecute application entity identifiers are UUID strings across resources,
  data sources, permission targets, and imported state.
- Existing provider state is upgraded automatically without recreating managed
  applications.

## 0.5.0

- Publishes the complete Terraform Registry reference for both application
  resources, both data sources, authentication, Azure DevOps, approval
  workflows, migration, and troubleshooting.
- Documents every metadata, registration, permission-request, wait-control,
  status, and identifier field exposed by the provider.
- Makes `azexecute_application_request` the recommended resource for both
  approval-based and automatic tenant flows.
- Documents live tenant-policy validation and the rule that all metadata is
  optional in Terraform while tenant requirements are enforced dynamically.
- Adds complete Azure DevOps, GitHub Actions, import, migration, automatic-flow,
  and approval-flow examples.

## 0.4.0

- Previous tagged provider release. Upgrade to `0.5.x` for the complete
  version-matched Registry documentation and examples.

## 0.3.0

- Added approval-aware application requests and provider schema improvements.
- Added state-preserving migration from `azexecute_application` to
  `azexecute_application_request`.

## 0.2.0

- Added live Terraform capability and tenant-policy discovery.
- Added governed metadata and registration configuration.

## 0.1.0

- Initial public provider release.
