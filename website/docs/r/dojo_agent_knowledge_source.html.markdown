---
layout: "sumologic"
page_title: "SumoLogic: sumologic_dojo_agent_knowledge_source"
description: |-
  Provides a knowledge source of a Sumo Logic Dojo AI agent
---

# sumologic_dojo_agent_knowledge_source
Provides a knowledge source of a [Dojo agent](dojo_agent.html): content the agent can draw on when it answers.

A knowledge source is saved synchronously. If your organization has asynchronous indexing enabled, Sumo Logic
indexes knowledge in the background instead, and you should use
[sumologic_dojo_agent_knowledge_document](dojo_agent_knowledge_document.html), which is the resource to use when
creating a source is refused with `dojo:feature_not_enabled`. Do not manage the same content with both.

## Example Usage

### Text knowledge source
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

resource "sumologic_dojo_agent_knowledge_source" "runbook" {
  agent_id       = sumologic_dojo_agent.triage.id
  title          = "Database runbook"
  content_format = "text"
  content        = "If the primary database is unreachable, fail over to the replica in us-west-2."
}
```

### Markdown file
Use `filebase64("${path.module}/handbook.md")` as `content` to upload a file from disk. This example encodes the text
inline so that it is self-contained.
```hcl
resource "sumologic_dojo_agent" "docs" {
  name        = "Docs agent"
  description = "Answers questions from the engineering handbook."

  avatar {
    type      = "simple"
    symbol_id = 1
    bg_color  = "#3366FF"
  }
}

resource "sumologic_dojo_agent_knowledge_source" "handbook" {
  agent_id       = sumologic_dojo_agent.docs.id
  title          = "Engineering handbook"
  content_format = "md"
  content        = base64encode("# Engineering handbook\n\nPull requests need one approval.")
}
```

## Argument Reference

The following arguments are supported:

- `agent_id` - (Required, ForceNew) The ID of the agent.
- `title` - (Required) Title of the source. Between 1 and 256 characters.
- `content_format` - (Required) Format of the content: `text`, `pdf`, `csv`, `md` or `txt`.
- `content` - (Required) For `text`, the raw text. For `pdf`, `csv`, `md` and `txt`, the base64-encoded file (use `filebase64`). Terraform reads the content back only for `text`, so a change made outside Terraform to a file source is not detected.

## Drift detection

Terraform detects a change to `content` only when you change it in the configuration, and for the `text` format also
when the text is edited outside Terraform. For `pdf`, `csv`, `md` and `txt` the API does not return the file, so Terraform
keeps the `content` you configured and cannot see an edit made in the Sumo Logic UI or through the API. To replace
such a document with the configured file, change `content`, or run `terraform apply -replace=<address>`.

## Attributes Reference

- `id` - `<agent_id>/<source_id>`.
- `source_id` - The ID of the source.

## Import

A source is imported as `<agent_id>/<source_id>`. For a file source `content` is not read back, so the configured value
shows as a change on the first plan.

```shell
terraform import sumologic_dojo_agent_knowledge_source.runbook 0000000000A1B2C3/0000000000D4E5F6
```
