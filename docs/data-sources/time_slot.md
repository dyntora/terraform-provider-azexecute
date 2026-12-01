---
page_title: "azexecute_time_slot Data Source - AZExecute"
subcategory: "Automation"
description: |-
  Look up a shared TimeSlot by UUID or exact name.
---

# azexecute_time_slot

Available in provider 0.16.0. Read an existing TimeSlot with the caller's personal, team, or tenant access. Use its UUID when several visible periods share the same name.

```hcl
data "azexecute_time_slot" "closing" {
  name = "Quarter close"
}
```

Supply exactly one of `id` (TimeSlot UUID) or `name` (exact, case-sensitive name). The result exposes both fields, the inclusive `start`, exclusive `end`, default `behavior` (`freeze` or `allowed`), sharing `audience`, optional numeric `team_id`, and `operator_managed` flag. Reading a definition leaves its lifecycle with its current owner.
