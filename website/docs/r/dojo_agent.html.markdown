---
layout: "sumologic"
page_title: "SumoLogic: sumologic_dojo_agent"
description: |-
  Provides a Sumo Logic Dojo AI agent profile
---

# sumologic_dojo_agent
Provides a Sumo Logic Dojo AI agent profile: the name, description, tags, avatar and switches of an agent.
The agent's instruction, skills, knowledge, tasks and connected systems are managed with
[sumologic_dojo_agent_instruction](dojo_agent_instruction.html), [sumologic_dojo_agent_skill](dojo_agent_skill.html),
[sumologic_dojo_agent_knowledge_document](dojo_agent_knowledge_document.html),
[sumologic_dojo_agent_task](dojo_agent_task.html) and [sumologic_dojo_agent_integration](dojo_agent_integration.html).

## Example Usage

### Agent with a built-in avatar
```hcl
resource "sumologic_dojo_agent" "triage" {
  name        = "Alert triage"
  description = "Looks at new alerts and summarizes what is going on."
  tags        = ["triage", "alerts"]

  avatar {
    type      = "simple"
    symbol_id = 1
    bg_color  = "#FF5C5D"
  }
}
```

### Disabled agent that does not learn from conversations
```hcl
resource "sumologic_dojo_agent" "draft" {
  name        = "Draft agent"
  description = "Not ready for use yet."
  enabled     = false
  learnings   = false

  avatar {
    type      = "simple"
    symbol_id = 2
    bg_color  = "#3366FF"
  }
}
```

### Agent with an uploaded image avatar
`image_content` is the base64-encoded image. Read it from disk with `filebase64("${path.module}/logo.png")`. The
variable here keeps the example self-contained.
```hcl
variable "logo_base64" {
  type        = string
  description = "Base64-encoded PNG image."
}

resource "sumologic_dojo_agent" "branded" {
  name        = "Branded agent"
  description = "Uses the company logo as its avatar."

  avatar {
    type                 = "image"
    bg_color             = "#FFFFFF"
    image_content_format = "png"
    image_content        = var.logo_base64
  }
}
```

## Argument Reference

The following arguments are supported:

- `name` - (Required) Short name of the agent, up to 5 words. Must be between 1 and 256 characters.
- `description` - (Required) One or two sentences describing the agent. At most 1024 characters.
- `tags` - (Optional) Set of tags. Defaults to none.
- `base_template` - (Optional) Identifier of the base template the agent uses at runtime. At most 128 characters. When omitted, none is set.
- `enabled` - (Optional) Whether the agent is enabled. When omitted, Sumo Logic chooses the value and Terraform keeps whatever it is. A disabled agent refuses new conversations, new messages and triggered runs for everyone, including its owner and administrators; existing conversations stay readable.
- `learnings` - (Optional) Whether the agent learns from its conversations. When omitted, Sumo Logic chooses the value (on for a new agent) and Terraform keeps whatever it is.
- `avatar` - (Required) The avatar of the agent. Exactly one block. See [avatar schema](#schema-for-avatar). Changing it creates a new avatar.

### Schema for `avatar`

- `type` - (Required) `simple` for a built-in symbol, or `image` for an uploaded image.
- `bg_color` - (Required) Background color as an RGB code, for example `#FF5C5D`. Sumo Logic stores it in lowercase; a difference in case alone is not a change.
- `symbol_id` - (Optional) ID of the built-in symbol. Required when `type` is `simple`, and not allowed when it is `image`.
- `image_content_format` - (Optional) Format of the image: `jpg`, `gif`, `png` or `webp`. Required when `type` is `image`, and not allowed when it is `simple`.
- `image_content` - (Optional) The base64-encoded image file. Required when `type` is `image`, and not allowed when it is `simple`. The API never returns it, so Terraform cannot detect a change made outside Terraform.

## Attributes Reference

In addition to the arguments above, the following attributes are exported:

- `id` - The ID of the agent.
- `is_system_profile` - Whether this is a system-provided profile. System profiles cannot be modified or deleted.
- `avatar.0.image_url` - URL to fetch the avatar image. Only for an `image` avatar.

## Import

An agent can be imported by its ID. The uploaded avatar image is not returned by the API, so it is not imported.

```shell
terraform import sumologic_dojo_agent.triage 0000000000A1B2C3
```

Destroying the resource deletes the agent together with its instruction, skills, knowledge and tasks.
