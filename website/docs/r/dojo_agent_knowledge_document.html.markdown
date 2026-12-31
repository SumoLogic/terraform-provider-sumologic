---
layout: "sumologic"
page_title: "SumoLogic: sumologic_dojo_agent_knowledge_document"
description: |-
  Provides a knowledge document of a Sumo Logic Dojo AI agent
---

# sumologic_dojo_agent_knowledge_document
Provides a knowledge document of a [Dojo agent](dojo_agent.html). Sumo Logic indexes the document in the background:
creating, updating and destroying this resource wait until that job has finished, and fail if it fails.

The knowledge document API must be enabled for your organization (asynchronous indexing); otherwise creating a
document fails with `dojo:feature_not_enabled`. In that case use
[sumologic_dojo_agent_knowledge_source](dojo_agent_knowledge_source.html), which is what the Sumo Logic UI uses when
asynchronous indexing is off. Do not manage the same content with both.

## Example Usage

### Text document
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

resource "sumologic_dojo_agent_knowledge_document" "runbook" {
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

resource "sumologic_dojo_agent_knowledge_document" "handbook" {
  agent_id       = sumologic_dojo_agent.docs.id
  title          = "Engineering handbook"
  content_format = "md"
  content        = base64encode("# Engineering handbook\n\nPull requests need one approval.")
}
```

## Argument Reference

The following arguments are supported:

- `agent_id` - (Required, ForceNew) The ID of the agent.
- `title` - (Required) Title of the document. Between 1 and 256 characters.
- `content_format` - (Required) Format of the content: `text`, `pdf`, `csv`, `md` or `txt`.
- `content` - (Required) For `text`, the raw text. For `pdf`, `csv`, `md` and `txt`, the base64-encoded file (use `filebase64`). The API does not return the content of a file document, so a change made outside Terraform is not detected for those formats.

## Drift detection

Terraform detects a change to `content` only when you change it in the configuration, and for the `text` format also
when the text is edited outside Terraform. For `pdf`, `csv`, `md` and `txt` the API does not return the file, so Terraform
keeps the `content` you configured and cannot see an edit made in the Sumo Logic UI or through the API. To replace
such a document with the configured file, change `content`, or run `terraform apply -replace=<address>`.

## Attributes Reference

- `id` - `<agent_id>/<document_id>`.
- `document_id` - The ID of the document.

## Timeouts

`create`, `update` and `delete` each default to 10 minutes, which is how long to wait for the background job.

## Import

A document is imported as `<agent_id>/<document_id>`. `content` is not imported for a file document, so the
configured value shows as a change on the first plan.

```shell
terraform import sumologic_dojo_agent_knowledge_document.runbook 0000000000A1B2C3/0000000000D4E5F6
```
