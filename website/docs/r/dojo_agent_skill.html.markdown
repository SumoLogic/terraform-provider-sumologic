---
layout: "sumologic"
page_title: "SumoLogic: sumologic_dojo_agent_skill"
description: |-
  Provides a skill of a Sumo Logic Dojo AI agent
---

# sumologic_dojo_agent_skill
Provides a skill of a [Dojo agent](dojo_agent.html): a piece of guidance the agent applies when it fits the request.

## Example Usage

### Skill for an agent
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

resource "sumologic_dojo_agent_skill" "escalation" {
  agent_id    = sumologic_dojo_agent.triage.id
  title       = "Escalation policy"
  description = "Use when an alert has severity critical or the cause is unknown."
  content     = "Page the on-call engineer and link the alert in the incident channel."
}
```

## Argument Reference

The following arguments are supported:

- `agent_id` - (Required, ForceNew) The ID of the agent.
- `title` - (Required) Title of the skill. Between 1 and 256 characters.
- `description` - (Required) What the skill does and when to use it. At most 1024 characters.
- `content` - (Required) The skill content. At most 12000 characters.

## Attributes Reference

- `id` - `<agent_id>/<skill_id>`.
- `skill_id` - The ID of the skill.
- `origin` - Where the skill comes from. Always `user` for a skill managed here.

## Import

A skill is imported as `<agent_id>/<skill_id>`.

```shell
terraform import sumologic_dojo_agent_skill.escalation 0000000000A1B2C3/0000000000D4E5F6
```
