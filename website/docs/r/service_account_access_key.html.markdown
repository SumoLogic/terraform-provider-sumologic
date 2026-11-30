---
layout: "sumologic"
page_title: "SumoLogic: sumologic_service_account_access_key"
description: |-
  Provides a Sumologic Service Account Access Key
---

# sumologic_service_account_access_key
Provides a [Sumologic Service Account Access Key][1].

An access key lets a service account call the Sumo Logic API. The key has an access ID and a secret. **The secret is only returned when the key is created or rotated, and it is stored in the Terraform state.** Protect the state accordingly, for example with an encrypted remote backend. A `Sensitive` attribute is hidden in the plan and in the output, but it is not encrypted in the state.

## Example Usage

### Basic
```hcl
resource "sumologic_role" "automation" {
  name         = "Automation"
  description  = "Read-only access for automation"
  capabilities = ["viewCollectors"]
}

resource "sumologic_service_account" "ci_bot" {
  name     = "ci-bot"
  email    = "ci-bot@example.com"
  role_ids = [sumologic_role.automation.id]
}

resource "sumologic_service_account_access_key" "ci_bot" {
  service_account_id = sumologic_service_account.ci_bot.id
  label              = "ci-bot-key"
  scopes             = ["viewCollectors"]
}

output "ci_bot_access_id" {
  value = sumologic_service_account_access_key.ci_bot.access_id
}

output "ci_bot_secret" {
  value     = sumologic_service_account_access_key.ci_bot.key
  sensitive = true
}
```

### With CORS headers
```hcl
resource "sumologic_role" "automation" {
  name         = "Automation"
  description  = "Read-only access for automation"
  capabilities = ["viewCollectors"]
}

resource "sumologic_service_account" "dashboard_bot" {
  name     = "dashboard-bot"
  email    = "dashboard-bot@example.com"
  role_ids = [sumologic_role.automation.id]
}

resource "sumologic_service_account_access_key" "dashboard_bot" {
  service_account_id = sumologic_service_account.dashboard_bot.id
  label              = "dashboard-bot-key"
  scopes             = ["viewCollectors"]
  cors_headers       = ["https://dashboards.example.com", "https://reports.example.com:8443"]
}
```

### Rotating the secret on a schedule
Changing `rotation_trigger` rotates the key: the access ID stays the same and a new secret is stored in `key`. This example uses the `time_rotating` resource of the `hashicorp/time` provider to rotate every 90 days.
```hcl
terraform {
  required_providers {
    time = {
      source = "hashicorp/time"
    }
  }
}

resource "sumologic_role" "automation" {
  name         = "Automation"
  description  = "Read-only access for automation"
  capabilities = ["viewCollectors"]
}

resource "sumologic_service_account" "ci_bot" {
  name     = "ci-bot"
  email    = "ci-bot@example.com"
  role_ids = [sumologic_role.automation.id]
}

resource "time_rotating" "ci_bot_key" {
  rotation_days = 90
}

resource "sumologic_service_account_access_key" "ci_bot" {
  service_account_id = sumologic_service_account.ci_bot.id
  label              = "ci-bot-key"
  scopes             = ["viewCollectors"]
  rotation_trigger   = time_rotating.ci_bot_key.id
}
```

### Disabled key
```hcl
resource "sumologic_role" "automation" {
  name         = "Automation"
  description  = "Read-only access for automation"
  capabilities = ["viewCollectors"]
}

resource "sumologic_service_account" "paused_bot" {
  name     = "paused-bot"
  email    = "paused-bot@example.com"
  role_ids = [sumologic_role.automation.id]
}

resource "sumologic_service_account_access_key" "paused_bot" {
  service_account_id = sumologic_service_account.paused_bot.id
  label              = "paused-bot-key"
  scopes             = ["viewCollectors"]
  disabled           = true
}
```

## Argument reference

The following arguments are supported:

- `service_account_id` - (Required, ForceNew) ID of the service account that owns the key. Changing it creates a new key.
- `label` - (Required, ForceNew) Name of the key. 1 to 128 characters. The API cannot change the label of an existing key, so changing it creates a new key.
- `scopes` - (Required) Set of scopes the key is limited to, for example `viewCollectors`. At least one scope is required. The key can only use scopes that the service account's roles also allow; the scopes it can really use are in `effective_scopes`. Scope names are validated by Sumo Logic when the key is created or updated. A change can take up to 5 minutes to apply.
- `cors_headers` - (Optional) Set of origins that may use the key from a browser, for example `https://dashboards.example.com`. At most 20. Duplicates are removed by Sumo Logic. If omitted, no origin is allowed.
- `disabled` - (Optional) `true` to disable the key. Defaults to `false`. A key is always created enabled, so `true` makes the provider update it right after creation. If that second call fails, the key exists and its secret is in the state, and Terraform marks the resource as tainted, so the next apply replaces it.
- `rotation_trigger` - (Optional) Any string. When the value changes, the key is rotated. **Rotating invalidates the old secret immediately**, so anything that uses the key has to pick up the new `key`. Setting the value for the first time on an existing key also rotates it. Rotation changes the key to enabled, so a key with `disabled = true` is briefly enabled until the provider disables it again in the same apply. Rotation may not be enabled for your organization; in that case the apply fails with the message from Sumo Logic, and the same rotation is tried again on the next apply. The value is not sent to Sumo Logic. Tie it to something that changes when you want a new secret, for example `time_rotating`.

The following attributes are exported:

- `id` - The ID of the resource, in the format `<service_account_id>/<access_id>`.
- `access_id` - The access ID of the key. Use it with `key` to authenticate.
- `key` - (Sensitive) The secret of the key. It is only known after the key is created or rotated, and it is empty for an imported key. Sumo Logic cannot show it again, and the provider never overwrites it with a refresh. If the state is lost, create a new key by replacing the resource, for example with `terraform apply -replace=sumologic_service_account_access_key.ci_bot`.
- `effective_scopes` - Set of scopes the key can use: the requested `scopes` limited by what the service account's roles allow.
- `created_at` - Time the key was created.
- `modified_at` - Time the key was last modified.

Changes made to a key in the Sumo Logic UI, such as the scopes or the enabled state, show as a change in the next plan and are reverted by the next apply. A key that is rotated in the UI or with the API is not detected: the `key` in the state stays the old secret.

Deleting a service account also deletes its access keys. The next refresh then removes the keys from the state.

See the [Access Key Management API][2] for the underlying operations.

## Import
A service account access key can be imported using the service account id and the access id, separated by a slash, e.g.:

```hcl
terraform import sumologic_service_account_access_key.ci_bot 1234567890/suABCD1234567890
```

The secret cannot be read after the key is created, so `key` is empty after an import. Rotate the key to get a secret into the state.

[1]: https://help.sumologic.com/docs/manage/security/access-keys/
[2]: https://api.sumologic.com/docs/#tag/accessKeyManagement
