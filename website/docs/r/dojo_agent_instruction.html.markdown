---
layout: "sumologic"
page_title: "SumoLogic: sumologic_dojo_agent_instruction"
description: |-
  Provides the instruction of a Sumo Logic Dojo AI agent
---

# sumologic_dojo_agent_instruction
Provides the instruction of a [Dojo agent](dojo_agent.html). Every agent has exactly one instruction, which is empty
until it is first set, so define at most one of these resources per agent.

## Example Usage

### Instruction for an agent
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

resource "sumologic_dojo_agent_instruction" "triage" {
  agent_id = sumologic_dojo_agent.triage.id
  content  = "Summarize each alert in three sentences and name the most likely cause."
}
```

## Argument Reference

The following arguments are supported:

- `agent_id` - (Required, ForceNew) The ID of the agent.
- `content` - (Required) The instruction. At most 12000 characters. An empty string is allowed and clears the instruction.

## Attributes Reference

- `id` - The ID of the agent, the same as `agent_id`.

## Import

An instruction is imported by the ID of its agent.

```shell
terraform import sumologic_dojo_agent_instruction.triage 0000000000A1B2C3
```

Destroying the resource clears the instruction (sets it to the empty string). The agent keeps an empty instruction.
