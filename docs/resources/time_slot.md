---
page_title: "azexecute_time_slot Resource - AZExecute"
subcategory: "Automation"
description: |-
  Manage a reusable freeze period or allowed window for rotations, tasks, and certificate templates.
---

# azexecute_time_slot

Available in provider 0.16.0. Create a named freeze period and apply it to any number of resources with [azexecute_time_slot_assignment](time_slot_assignment.md). A definition takes effect on a resource when it has an assignment.

```hcl
resource "azexecute_time_slot" "closing" {
  name     = "Quarter close"
  audience = "team"
  team_id  = var.finance_team_id
  start    = "2027-03-30T18:00:00Z"
  end      = "2027-04-02T06:00:00Z"
}

resource "azexecute_time_slot_assignment" "closing" {
  for_each = {
    application          = var.application_entity_id
    automation_task      = tostring(var.task_id)
    certificate_template = var.template_id
  }

  time_slot_id = azexecute_time_slot.closing.id
  target_type  = each.key
  target_id    = each.value
}
```

## Arguments and attributes

| Field | Meaning |
| --- | --- |
| `behavior` | Since 0.16.1. Use `freeze` (default) to pause during the slot or `allowed` to run only inside allowed windows. A freeze takes precedence. After the last allowed window closes, work waits for another allowed window or a policy change. |
| `name` | Required. A descriptive name, up to 120 characters. |
| `start` | Required. Inclusive start as an RFC 3339 timestamp with a time zone. |
| `end` | Required. Exclusive end, later than the start. Creating or editing a period requires an end in the future. Timestamps support microsecond precision. |
| `audience` | Defaults to `personal`. Use `team` to share with one AZExecute group or `tenant` to share across the tenant. Changing the audience replaces the definition. |
| `team_id` | Required for the team audience. The numeric AZExecute group ID. Changing it replaces the definition. |
| `id` | Computed. The TimeSlot UUID. |
| `operator_managed` | Computed. True when an Operator or TenantAdmin created the definition. |

The tenant must enable Terraform, and the calling identity must be registered in it. Personal periods belong to the calling identity. Active team members with edit rights can manage team periods, and team viewers can reuse them. Operators and tenant admins can manage all periods in their tenant and can create tenant-wide periods. An administrator-applied assignment protects the shared definition from user edits.

## Rotation and task behavior

Application rotations check for an expiring credential in the 24 hours before the freeze. When necessary, a temporary credential covers the freeze, subject to the tenant's secret-lifetime limit. After the last overlapping freeze ends, the next eligible rotation restores the configured lifetime. If preparation fails, check the last deployed credential's expiry. The freeze still begins on time, and that credential can expire while rotation is paused.

When allowed windows are attached, rotations and tasks also pause between them. A credential due to expire in a known gap can be renewed before the current window closes. A final window without a scheduled successor offers one last renewal with the normal lifetime. Arrange another window before expiry. Operator and owner allowed windows must overlap when both apply; a linked task must also satisfy the template's windows.

Scheduled task occurrences inside the freeze are skipped. Waiting steps resume afterward with their remaining timeout, and running steps may finish. An ACME template can request an early replacement when its current certificate would expire during the freeze. Its issuer sets the validity period.

Editing start or end updates all assignments in place. Destroying or replacing a definition removes its assignments, including ones created outside Terraform. To stop applying the period to just one target, destroy that assignment. Ended definitions remain available for import, refresh, or deletion.

## Import

```shell
terraform import azexecute_time_slot.closing 1397a206-b8e9-4ad7-8fa5-e0883bf4ae11
```

Import reads timestamps in UTC. If the configuration uses an equivalent offset, the first apply records that spelling in state. The scheduled window stays the same. Reference the managed resource's `id` directly from its assignments.

To reuse a portal-created definition without managing its lifecycle, use the [TimeSlot data source](../data-sources/time_slot.md).
