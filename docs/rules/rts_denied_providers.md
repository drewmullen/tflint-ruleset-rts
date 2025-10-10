# rts_denied_providers

Prevent usage of specified providers in Terraform configuration.

## Configuration

```hcl
rule "rts_denied_providers" {
  enabled = true
  denied = ["google", "azurerm"]  # List of denied provider names
}
```

## Example

```hcl
# This is allowed
provider "aws" {
  region = "us-west-2"
}

# This is allowed
resource "aws_instance" "web" {
  ami           = "ami-12345678"
  instance_type = "t2.micro"
}

# This will trigger the rule
provider "google" {
  project = "my-project"
}

# This will also trigger the rule
resource "google_compute_instance" "vm" {
  name = "test-vm"
}

# This will also trigger the rule
data "azurerm_client_config" "current" {}

# This will also trigger the rule
ephemeral "random_password" "admin" {
  length = 16
}
```

```shell
$ tflint
4 issue(s) found:

Error: Provider 'google' is denied. Denied providers: [google, azurerm] (rts_denied_providers)

  on main.tf line 10:
  10: provider "google" {

Error: Resource uses provider 'google' which is denied. Denied providers: [google, azurerm] (rts_denied_providers)

  on main.tf line 15:
  15: resource "google_compute_instance" "vm" {

Error: Data source uses provider 'azurerm' which is denied. Denied providers: [google, azurerm] (rts_denied_providers)

  on main.tf line 20:
  20: data "azurerm_client_config" "current" {

Error: Ephemeral uses provider 'random' which is denied. Denied providers: [google, azurerm] (rts_denied_providers)

  on main.tf line 22:
  22: ephemeral "random_password" "admin" {
```

## Why

This rule helps enforce organizational policies by preventing the use of specific cloud providers and services in your Terraform configurations. Common use cases include:

- **Security Compliance**: Blocking providers that don't meet security standards or haven't been approved by security teams
- **Cost Control**: Preventing use of expensive or problematic providers that could lead to unexpected costs
- **Operational Consistency**: Avoiding providers that teams aren't equipped to support or maintain
- **Vendor Management**: Enforcing decisions to move away from specific providers or avoid vendor lock-in
- **Regulatory Compliance**: Blocking providers that don't meet regulatory requirements for your industry

## What It Checks

The rule examines all locations where providers are used:

1. **Provider configuration blocks**: `provider "name" { ... }`
2. **Resource blocks**: `resource "provider_resource" "name" { ... }`
3. **Data source blocks**: `data "provider_data_source" "name" { ... }`
4. **Ephemeral blocks**: `ephemeral "provider_ephemeral" "name" { ... }`

It extracts the provider name from resource types using the naming convention `provider_resource` (e.g., `aws_instance` → `aws`, `google_compute_instance` → `google`).

## How To Fix

Update your Terraform configuration to avoid using denied providers:

1. **Remove or replace** denied provider configurations with allowed alternatives
2. **Migrate resources** to equivalent resources from allowed providers
3. **Update data sources** to use allowed providers
4. **Replace ephemeral resources** with allowed alternatives

If you have a legitimate need to use a currently denied provider, work with your team or organization to:
- Review the security and compliance implications
- Update the rule configuration to remove it from the `denied` list if approved
- Document any exceptions or special handling requirements

## Comparison with rts_allowed_providers

This rule (`rts_denied_providers`) is the inverse of `rts_allowed_providers`:

- **`rts_allowed_providers`**: Allows only specified providers (denies everything else)
- **`rts_denied_providers`**: Denies only specified providers (allows everything else)

Use `rts_allowed_providers` when you want to restrict to a small set of approved providers. Use `rts_denied_providers` when you want to block specific problematic providers while allowing most others.