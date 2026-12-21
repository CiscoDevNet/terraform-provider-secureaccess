---
subcategory: "Guides"
page_title: "Retrieving Identities"
description: |-
    How to look up users, groups and other identities with the secureaccess_identities data source, and which keys to use in items.
---

# Retrieving Identities

Users and groups are referenced by their numeric IDs, which need to be retrieved from Cisco Secure Access. The
`secureaccess_identities` data source looks up the IDs of a single `identity_type` by the keys you put in `items`.

~> **Note:** `secureaccess_identities` is Early Access and may change in future releases.

## Keys in `items`

- Users (`directory_user`) are identified by their email address, e.g. `jane.smith@example.com`.
- Groups (`directory_group`) are identified by their name, e.g. `Finance`, for groups from Entra ID, and by
  `<domain>\<name>`, e.g. `corp\MyGroup`, for groups from Active Directory. In HCL the backslash is escaped:
  `"corp\\MyGroup"`.
- Other identities are identified by their `label`.
- Keys are matched case-insensitively.

```terraform
data "secureaccess_identities" "users" {
  identity_type = "directory_user"
  items = {
    "jane.smith@example.com" = {}
  }
}

data "secureaccess_identities" "groups" {
  identity_type = "directory_group"
  items = {
    "corp\\MyGroup" = {}
    "Finance"       = {}
  }
}
```

## Finding the keys

Leave `items` empty to read all identities of the type and list their keys. Use `search` to narrow the result down:

```terraform
data "secureaccess_identities" "finance_groups" {
  identity_type = "directory_group"
  search        = "Finance"
}

output "finance_group_keys" {
  value = { for key, identity in data.secureaccess_identities.finance_groups.items : key => identity.label }
}
```

## Identities not found, duplicates and deleted identities

- A key in `items` that matches no identity is removed from `items` with a warning, so the Terraform run continues.
  Referencing that identity later, e.g. `data.secureaccess_identities.groups.items["Finance"].id`, then fails with an
  error.
- If several identities have the same key, the data source warns and keeps the first one.
- Deleted identities are skipped, unless `include_deleted` is `true`.

## Using the IDs

```terraform
resource "secureaccess_zta_profile_user_mappings" "example" {
  zta_profile_id = secureaccess_zta_profile.example.id
  users = [
    { id = tostring(data.secureaccess_identities.users.items["jane.smith@example.com"].id) }
  ]
}

resource "secureaccess_zta_profile_group_mappings" "example" {
  zta_profile_id = secureaccess_zta_profile.example.id
  groups = [
    { id = tostring(data.secureaccess_identities.groups.items["corp\\MyGroup"].id) }
  ]
}

resource "secureaccess_access_rule" "finance" {
  name         = "Finance to internet"
  action       = "allow"
  log_level    = "LOG_ALL"
  traffic_type = "PUBLIC_INTERNET"

  source_identity_ids = [data.secureaccess_identities.groups.items["Finance"].id]
}
```
