---
layout: "sumologic"
page_title: "SumoLogic: sumologic_dojo_agent_task"
description: |-
  Provides a task of a Sumo Logic Dojo AI agent
---

# sumologic_dojo_agent_task
~> **Note:** Custom tasks are not generally available yet. Until Sumo Logic enables them for your organization,
creating a task fails with `dojo:feature_not_enabled`.

Provides a custom task of a [Dojo agent](dojo_agent.html): an instruction the agent runs when one of the task's
triggers fires. An agent can have at most 10 tasks.

## Example Usage

### Task without triggers
A task without a trigger never runs automatically.
```hcl
resource "sumologic_dojo_agent" "triage" {
  name        = "Alert triage"
  description = "Looks at new alerts and summarizes what is going on."

  avatar {
    type      = "simple"
    symbol_id = 1
    bg_color  = "#FF5C5D"
  }
}

resource "sumologic_dojo_agent_task" "manual" {
  agent_id    = sumologic_dojo_agent.triage.id
  name        = "Weekly summary"
  instruction = "Summarize last week's alerts by service."
  enabled     = false
}
```

### Task triggered by high severity insights
The trigger fires when the severity is `HIGH` or `CRITICAL`, and the insight has a `closed` field.
```hcl
resource "sumologic_dojo_agent" "soc" {
  name        = "SOC analyst"
  description = "Investigates Cloud SIEM insights."

  avatar {
    type      = "simple"
    symbol_id = 1
    bg_color  = "#3366FF"
  }
}

resource "sumologic_dojo_agent_task" "investigate" {
  agent_id    = sumologic_dojo_agent.soc.id
  name        = "Investigate insight"
  instruction = "Investigate the insight and propose next steps."

  trigger {
    event_type = "insight"

    clause {
      condition {
        subject  = "severity"
        operator = "in"
        value    = jsonencode(["HIGH", "CRITICAL"])
      }
      condition {
        subject  = "closed"
        operator = "exists"
      }
    }
  }
}
```

## Argument Reference

The following arguments are supported:

- `agent_id` - (Required, ForceNew) The ID of the agent.
- `name` - (Required) Name of the task. Between 1 and 256 characters.
- `instruction` - (Required) What the agent does when the task runs. Between 1 and 12000 characters.
- `enabled` - (Optional) Whether the task is enabled. Defaults to `true`.
- `trigger` - (Optional) The triggers that start the task. Leaving them out means the task never runs automatically. Changing them replaces all triggers of the task. See [trigger schema](#schema-for-trigger).

### Schema for `trigger`

A trigger fires on an event of `event_type` when its condition is satisfied. The condition is in disjunctive normal
form: it is satisfied if any `clause` is satisfied, and a clause is satisfied if all of its `condition` blocks are.

- `event_type` - (Required) The type of event: `sumoAlert`, `insight`, `webhook` or `cron`.
- `enabled` - (Optional) Whether the trigger is enabled. Defaults to `true`.
- `mode` - (Optional) `include` fires the trigger when the condition is satisfied, `exclude` when it is not. Defaults to `include`.
- `clause` - (Optional) The clauses, one block each. See [clause schema](#schema-for-clause).

### Schema for `clause`

- `condition` - (Required) One or more conditions, all of which must hold. See [condition schema](#schema-for-condition).

### Schema for `condition`

- `subject` - (Required) The field of the event to test.
- `operator` - (Required) One of `eq`, `neq`, `gt`, `gte`, `lt`, `lte`, `in`, `notIn`, `contains`, `notContains`, `containsSubstring`, `startsWith`, `endsWith`, `exists`, `notExists`.
- `value` - (Optional) The value to compare with, as a JSON string: use `jsonencode`. Leave it out for `exists` and `notExists`. Values are compared as JSON, so whitespace, the order of object keys and the way a number is written (`1.0` or `1`) are not changes. Use a list for `in` and `notIn`, and a string for `contains`, `notContains`, `containsSubstring`, `startsWith` and `endsWith`.

## Attributes Reference

- `id` - `<agent_id>/<task_id>`.
- `task_id` - The ID of the task.
- `task_type` - Where the task comes from: `custom` for a task written by a user.
- `origin` - Who defines the task: `user` for a task managed here.
- `trigger.N.id` - The ID of the trigger.

## Import

A task is imported as `<agent_id>/<task_id>`.

```shell
terraform import sumologic_dojo_agent_task.investigate 0000000000A1B2C3/0000000000D4E5F6
```
