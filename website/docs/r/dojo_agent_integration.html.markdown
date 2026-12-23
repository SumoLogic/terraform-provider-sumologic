---
layout: "sumologic"
page_title: "SumoLogic: sumologic_dojo_agent_integration"
description: |-
  Connects an integration to a Sumo Logic Dojo AI agent
---

# sumologic_dojo_agent_integration
Connects an integration (a connected system) of your organization to a [Dojo agent](dojo_agent.html) through one of
its connections, and optionally sets the policy of its tools.

Only the owner of the agent can connect an integration, and the integration must be installed and enabled in your
organization on the Integrations Platform. Integration and connection IDs are opaque values from the Integrations
Platform; use them as they are.

## Example Usage

### Connect an integration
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

resource "sumologic_dojo_agent_integration" "crowdstrike" {
  agent_id       = sumologic_dojo_agent.soc.id
  integration_id = "soar:125f3236-baf5-6b08-04ce-9146737de93d-dynamicintegration42"
  connection_id  = "8c6a0b35-e6c1-4cc8-8924-47560f8f5803"
}
```

### Connect an integration and deny a tool
```hcl
resource "sumologic_dojo_agent" "responder" {
  name        = "Responder"
  description = "Responds to incidents."

  avatar {
    type      = "simple"
    symbol_id = 1
    bg_color  = "#3366FF"
  }
}

resource "sumologic_dojo_agent_integration" "crowdstrike" {
  agent_id       = sumologic_dojo_agent.responder.id
  integration_id = "soar:125f3236-baf5-6b08-04ce-9146737de93d-dynamicintegration42"
  connection_id  = "8c6a0b35-e6c1-4cc8-8924-47560f8f5803"

  tool_policy = {
    "tool-881" = "allow"
    "tool-882" = "deny"
  }
}
```

## Argument Reference

The following arguments are supported:

- `agent_id` - (Required, ForceNew) The ID of the agent.
- `integration_id` - (Required, ForceNew) The ID of the integration, from the Integrations Platform.
- `connection_id` - (Required) The ID of one of the connections of the integration. Changing it disconnects the integration and connects it again, which resets every tool policy, see [Changing the connection resets tool policies](#changing-the-connection-resets-tool-policies).
- `tool_policy` - (Optional) Map of tool ID to policy: `allow`, `ask` or `deny`. Any other value is rejected when planning. Only the tools listed here are managed; other tools keep their policy. A tool starts as `allow` if it is read-only and `ask` otherwise. Removing a tool from the map (or the whole argument) puts that tool back to its default policy; the other tools are not touched. To keep a tool at a policy, leave it in the map.

## Changing the connection resets tool policies

The API cannot switch a connected integration to another connection. When you change `connection_id`, Terraform
disconnects the integration and connects it again.

Disconnecting deletes the saved policies of **every tool of the integration**, including tools that are not in
`tool_policy` and any policy someone changed outside Terraform. Each tool goes back to its default, and then the
policies in `tool_policy` are applied again. The agent is without the integration for a moment while this happens.

When planning, a change of `connection_id` shows `tools` as `(known after apply)`, because the policies of all the
tools are recomputed. Editing, adding or removing entries of `tool_policy` never disconnects the integration.

If an apply fails while it is changing the connection, the error says what state the integration is left in:

- the new connection was refused: Terraform connects the previous connection again, with every tool at its default
  policy, and the error says so;
- the integration could not be connected at all: it stays **disconnected** until you fix the cause and run
  `terraform apply` again. Until then a refresh finds it disconnected and Terraform plans to create it again, which
  connects it and applies `tool_policy`;
- it was reconnected but `tool_policy` could not be applied: every tool is at its default policy, and running
  `terraform apply` again applies the policies.

## Attributes Reference

- `id` - `<agent_id>/<integration_id>`.
- `name` - The name of the integration.
- `type` - The type of the integration, for example `automation_service` or `mcp`.
- `tools` - Map of the ID of every tool of the connection to its current policy.

## Import

An integration connection is imported as `<agent_id>/<integration_id>`.

```shell
terraform import sumologic_dojo_agent_integration.crowdstrike 0000000000A1B2C3/soar:125f3236-baf5-6b08-04ce-9146737de93d-dynamicintegration42
```

Destroying the resource disconnects the integration from the agent and deletes its saved tool policies.
