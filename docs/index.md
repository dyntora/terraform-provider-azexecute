---
page_title: "Provider: AZExecute"
description: |-
  Manages governed application registrations, groups, event listeners, and AWS, Vercel, and GitHub integrations.
---

# AZExecute Provider

The AZExecute provider manages the supported application, group, and integration
resources exposed by the AZExecute Terraform API. It creates governed application
requests, tracks approval and provisioning, updates supported metadata and
registration settings, creates API-permission requests, and reads the tenant's
live Terraform policy. It also manages application event listeners through the shared public event API, using the same ownership and task-access checks as the application UI.

Terraform uses AZExecute's governance and provisioning workflows, but does not
expose every portal action. The supported resources and data sources are listed below.

Terraform does not bypass AZExecute governance. The caller keeps its assigned
AZExecute `User`, `Operator`, or `TenantAdmin` role, and every operation is
checked against the current tenant settings.

## Choose a Resource

- Use [`azexecute_azgroup`](resources/azgroup.md) for local AZExecute groups or Entra groups created under the tenant's group policy. Use [`azexecute_azgroup_membership`](resources/azgroup_membership.md) for individual assignments.
- Read [`azexecute_group_capabilities`](data-sources/group_capabilities.md) before choosing a group source, or look up an existing group with [`azexecute_azgroup`](data-sources/azgroup.md).
- Use [`azexecute_event_listener`](resources/event_listener.md) to run an existing automation task when an application event occurs, including protected secret/certificate renewal mappings. Multiple listeners per application are supported.
- Manage an Entra group’s app role with [`azexecute_application_group_role_assignment`](resources/application_group_role_assignment.md).
- Create and import freeze periods or allowed windows with [`azexecute_time_slot`](resources/time_slot.md), find a shared period with the [TimeSlot data source](data-sources/time_slot.md), and apply it with [`azexecute_time_slot_assignment`](resources/time_slot_assignment.md).
- Use [`azexecute_application_secret_rotation`](resources/application_secret_rotation.md) to schedule client secret renewal for a managed application.
- Use [`azexecute_application_owner`](resources/application_owner.md) for individual owners when the parent application's inline owner set is omitted.
- Use [`azexecute_aws_integration`](resources/aws_integration.md), [`azexecute_vercel_integration`](resources/vercel_integration.md), or [`azexecute_github_integration`](resources/github_integration.md) to manage connections. The [integration guide](guides/integrations.md) explains credentials, federation, and group assignments.
- Read existing connections with the [AWS](data-sources/aws_integration.md), [Vercel](data-sources/vercel_integration.md), and [GitHub](data-sources/github_integration.md) data sources. Read AWS trust inputs with [`azexecute_aws_federation`](data-sources/aws_federation.md).
- Read an existing managed application with [`azexecute_application`](data-sources/application.md), and current application policy with [`azexecute_capabilities`](data-sources/capabilities.md).

For new application configurations, use
[`azexecute_application_request`](resources/application_request.md). Both application
resources use the same AZExecute request and provisioning flow. Use
[`azexecute_application`](resources/application.md) only when the tenant permits
automatic provisioning and creation should always wait for it.

| Behavior | `azexecute_application` | `azexecute_application_request` (recommended) |
| --- | --- | --- |
| Automatic provisioning | Supported | Supported |
| Tenant requires human approval | Refuses creation | Supported |
| Waits for provisioning | Always | Optional; returns immediately by default |
| Wait controls | `poll_interval_seconds` and `create_timeout_minutes` | Same controls, enabled by `wait_for_completion = true` |
| Manages the application after provisioning | Yes | Yes |
| Waits for downstream API approval or consent | No | No |

Optional request waiting requires provider 0.12.0 or later; it is not
available in 0.11.7 or earlier. When enabled, waiting includes approval time and
holds the Terraform state lock. Defaults are a 5-second poll interval and a
60-minute timeout. Neither resource approves requests or bypasses tenant policy.
Failures and timeouts retain the request identity when available. An error during
initial creation can taint the resource, causing Terraform to plan cleanup and
replacement; inspect the plan before retrying. Failed updates retain the existing
application for reconciliation.

See the [approval workflow guide](guides/approval-workflows.md) for the complete
lifecycle and the [getting started guide](guides/getting-started.md) for a
minimal working configuration.

## Lifecycle Boundaries

- Name, description, metadata, supported registration settings, and permission-request
  changes update a ready application in place. Unsupported changes fail with a
  diagnostic instead of forcing application replacement. Explicit destroy,
  taint/replacement, or recreation after confirmed deletion can generate a new client ID.
- Permission blocks manage requests. Removing a pending request cancels it when
  allowed; already approved access is retained with a warning. Terraform does not
  revoke those grants or continuously reconcile consent changed outside Terraform.
  `Ready` describes application provisioning, not downstream permission approval.
- Approval, consent verification, and recovery requiring an administrator remain
  AZExecute actions. Use optional waiting when downstream resources need provisioned IDs.
- Application import recovers an existing AZExecute Terraform resource; it cannot
  adopt an arbitrary Entra registration. Groups and integrations also support adoption
  by numeric AZExecute ID under their documented access rules.
- Configured fields are reconciled according to each resource's ownership rules.
  Inline owner sets are authoritative; individual owner resources must not be combined
  with them. Omitted registration fields remain unmanaged. Integration credentials
  are not returned by the API, so refresh cannot detect external credential rotation.
- Normal destroy remains supported under tenant policy. Entra groups are retained
  by default as described below. Deleting an integration deletes its AZExecute
  connection, not the external account, team, GitHub App, or IAM role.

Creating integration connections and group assignments does not configure an
application's secret destinations or create automation tasks. Event listeners
reference existing tasks or TOPdesk integrations; those definitions are managed separately.

## Example Usage

```terraform
terraform {
  required_version = ">= 1.8"

  required_providers {
    azexecute = {
      source  = "dyntora/azexecute"
      version = "~> 0.16"
    }
  }
}

provider "azexecute" {
  tenant_id = var.tenant_id
  client_id = var.client_id
  # Authentication material should normally be provided through environment
  # variables. The default API endpoint and scope need no configuration.
}

resource "azexecute_application_request" "example" {
  display_name = "platform-deployment-production"
  description  = "Deployment identity managed through Terraform"
}

output "request_status" {
  value = azexecute_application_request.example.status
}

output "application_client_id" {
  value = azexecute_application_request.example.application_id
}
```

## Tenant Prerequisites

Before running Terraform, a tenant administrator must:

1. Enable the Terraform API under **Tenant administration → Application
   Configuration → Terraform**.
2. Enable application creation if managing applications. For groups, configure the existing group-creation settings instead.
3. Enable registration configuration and API-permission requests only when the
   Terraform configuration uses those features.
4. Decide whether application and permission requests use their approval flows.
5. Assign the calling user or service principal an AZExecute enterprise
   application role.

For application resources, `User` can manage only Terraform resources created by that identity.
`Operator` and `TenantAdmin` can manage application resources across the tenant.
Groups require an active group owner or `TenantAdmin`; `Operator` alone does not grant group ownership.
Entra group creation requires the tenant's Entra group-creation setting and a writable Entra integration.
Entra groups are retained on destroy by default. Directory deletion requires an applied explicit opt-in,
a tenant administrator, and a group created by that Terraform resource; imported groups remain protected.
Application deletion is required only when destroying a provisioned
application; cancelling a pending or rejected request does not require it.

## Authentication

The provider tries credentials in this order:

1. pre-acquired access token;
2. OIDC workload identity federation;
3. client certificate;
4. client secret;
5. explicitly selected managed identity;
6. Azure `DefaultAzureCredential`.

The identity belongs to the customer tenant. Tokens are requested for
`https://api.azexecute.com/.default` unless `scope` is overridden. Use the
[authentication guide](guides/authentication.md) for Azure DevOps, GitHub
Actions, certificates, managed identity, and local development.

## Provider Schema

All provider arguments are optional because credentials can be supplied through
environment variables or Azure's default credential chain.

### Optional

- `endpoint` (String) — AZExecute API base URL. Uses `AZEXECUTE_ENDPOINT`, then
  `https://api.azexecute.com`. Non-HTTPS endpoints are accepted only for
  `localhost` development.
- `tenant_id` (String) — customer Microsoft Entra tenant ID. Uses
  `AZEXECUTE_TENANT_ID`, `ARM_TENANT_ID`, or `AZURE_TENANT_ID`.
- `client_id` (String) — automation application client ID or user-assigned
  managed-identity client ID. Uses `AZEXECUTE_CLIENT_ID`, `ARM_CLIENT_ID`, or
  `AZURE_CLIENT_ID`.
- `client_secret` (String, Sensitive) — client-secret fallback. Uses
  `AZEXECUTE_CLIENT_SECRET`, `ARM_CLIENT_SECRET`, or `AZURE_CLIENT_SECRET`.
- `client_certificate_path` (String) — path to a PEM or PKCS#12/PFX certificate
  containing its private key. Uses `AZEXECUTE_CLIENT_CERTIFICATE_PATH` or
  `ARM_CLIENT_CERTIFICATE_PATH`.
- `client_certificate_password` (String, Sensitive) — password for an encrypted
  PKCS#12/PFX file. Uses `AZEXECUTE_CLIENT_CERTIFICATE_PASSWORD` or
  `ARM_CLIENT_CERTIFICATE_PASSWORD`.
- `send_certificate_chain` (Boolean) — sends the certificate chain for
  subject-name/issuer authentication. Defaults to `false`.
- `access_token` (String, Sensitive) — pre-acquired AZExecute bearer token. Uses
  `AZEXECUTE_ACCESS_TOKEN`.
- `use_oidc` (Boolean) — enables workload identity federation. It is also
  enabled by `AZEXECUTE_USE_OIDC`, `ARM_USE_OIDC`, an OIDC token or file, or the
  GitHub Actions OIDC environment.
- `oidc_token` (String, Sensitive) — short-lived federated assertion. Uses
  `AZEXECUTE_OIDC_TOKEN` or `ARM_OIDC_TOKEN`.
- `oidc_token_file_path` (String) — rotating assertion file. Uses
  `AZEXECUTE_OIDC_TOKEN_FILE_PATH`, `ARM_OIDC_TOKEN_FILE_PATH`, or
  `AZURE_FEDERATED_TOKEN_FILE`.
- `oidc_audience` (String) — audience requested from GitHub's OIDC endpoint.
  Uses `AZEXECUTE_OIDC_AUDIENCE` or `ARM_OIDC_AUDIENCE`; defaults to
  `api://AzureADTokenExchange`.
- `use_managed_identity` (Boolean) — explicitly uses Azure managed identity.
  Uses `AZEXECUTE_USE_MANAGED_IDENTITY` or `ARM_USE_MSI`.
- `scope` (String) — OAuth scope. Uses `AZEXECUTE_SCOPE`; defaults to
  `https://api.azexecute.com/.default`.
- `request_timeout_seconds` (Number) — timeout for each API request, from `1`
  through `600`. Defaults to `30`.

## Tenant-Driven Metadata

Only `display_name` is statically required by the application resources. Every
metadata argument is optional in the Terraform schema because tenants decide
which fields are included and required. During planning, the provider reads the
live capabilities endpoint and reports missing tenant-required values before
apply. The API repeats that validation before it creates or changes anything.

Use the `azexecute_capabilities` data source to inspect the effective policy.

## Related Guides

- [Getting started](guides/getting-started.md)
- [Authentication](guides/authentication.md)
- [Azure DevOps](guides/azure-devops.md)
- [Approval and provisioning workflows](guides/approval-workflows.md)
- [Upgrade and state migration](guides/migration-v0.5.md)
- [Troubleshooting](guides/troubleshooting.md)

## Integrations

Provider 0.13.5 adds AWS, Vercel, and GitHub connections with import, updates, and group linkage. Start with the [integration setup guide](guides/integrations.md).

- [`azexecute_aws_integration` resource](resources/aws_integration.md) and [data source](data-sources/aws_integration.md).
- [`azexecute_vercel_integration` resource](resources/vercel_integration.md) and [data source](data-sources/vercel_integration.md).
- [`azexecute_github_integration` resource](resources/github_integration.md) and [data source](data-sources/github_integration.md).
- [`azexecute_aws_federation` data source](data-sources/aws_federation.md).

- [Vercel application secret delivery](resources/application_vercel_delivery.md)
- [Vercel automation task step](resources/vercel_task_step.md)
