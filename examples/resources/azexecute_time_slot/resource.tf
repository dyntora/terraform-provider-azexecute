terraform {
  required_providers {
    azexecute = {
      source  = "dyntora/azexecute"
      version = "~> 0.16.1"
    }
  }
}

provider "azexecute" {}

variable "finance_team_id" { type = number }
variable "application_entity_id" { type = string }
variable "task_id" { type = number }
variable "template_id" { type = string }

# Choose a window ending in the future.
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
