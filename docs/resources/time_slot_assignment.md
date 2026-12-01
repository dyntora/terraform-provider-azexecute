---
page_title: "azexecute_time_slot_assignment Resource - AZExecute"
subcategory: "Automation"
description: |-
  Apply a TimeSlot to an application, automation task, or certificate template.
---

# azexecute_time_slot_assignment

Available in provider 0.16.0. Each resource manages one assignment. Destroying it detaches the TimeSlot from that target. The definition and other assignments remain available.

```hcl
data "azexecute_time_slot" "closing" {
  name = "Quarter close"
}

resource "azexecute_time_slot_assignment" "payroll" {
  time_slot_id = data.azexecute_time_slot.closing.id
  target_type  = "application"
  target_id    = var.application_entity_id
}
```

| Field | Meaning |
| --- | --- |
| `behavior` | Since 0.16.1. Use `default` to follow the definition, or override it with `freeze` or `allowed` for this resource. Changes take effect in place. |
| `time_slot_id` | Required. UUID of a TimeSlot visible to the caller. |
| `target_type` | Required. One of `application`, `automation_task`, or `certificate_template`. |
| `target_id` | Required string. Use the AZExecute application entity UUID, positive decimal task ID, or certificate template UUID for the selected type. |
| `id` | Computed. The composite import ID. |
| `operator_managed` | Computed. True when an Operator or TenantAdmin applied the assignment. Only those roles can remove a protected assignment. |

The slot ID, target type and target ID identify the assignment. Changing one replaces it. Use one Terraform resource address per assignment. Application owners and task or template editors can apply visible periods to their resources. Application assignment changes, and changes to a definition applied to an application, require the tenant's Terraform application configuration setting.

## Import

Use `time_slot_id/target_type/target_id`.

```shell
terraform import azexecute_time_slot_assignment.release 1397a206-b8e9-4ad7-8fa5-e0883bf4ae11/automation_task/17
```
