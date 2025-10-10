# rts_allowed_providers

Require that only specified providers are used in Terraform configuration.

## Configuration

```hcl
rule "rts_allowed_providers" {
  enabled = true
  allowed = ["aws", "azurerm"]  # List of allowed provider names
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
data "google_compute_zones" "available" {
  region = "us-central1"
}

# This will also trigger the rule
ephemeral "random_password" "admin" {
  length = 16
}
```

```shell
$ tflint
4 issue(s) found:

Error: Provider 'google' is not allowed. Allowed providers: [aws, azurerm] (rts_allowed_providers)

  on main.tf line 10:
  10: provider "google" {

Error: Resource uses provider 'google' which is not allowed. Allowed providers: [aws, azurerm] (rts_allowed_providers)

  on main.tf line 15:
  15: resource "google_compute_instance" "vm" {

Error: Data source uses provider 'google' which is not allowed. Allowed providers: [aws, azurerm] (rts_allowed_providers)

  on main.tf line 20:
  20: data "google_compute_zones" "available" {

Error: Ephemeral uses provider 'random' which is not allowed. Allowed providers: [aws, azurerm] (rts_allowed_providers)

  on main.tf line 25:
  25: ephemeral "random_password" "admin" {
```

## Why

This rule helps enforce organizational compliance and governance by restricting which cloud providers and services can be used in your Terraform configurations. Common use cases include:

- **Cost Control**: Limiting infrastructure to specific cloud providers with negotiated rates
- **Security Compliance**: Restricting to approved providers that meet security standards
- **Operational Simplicity**: Reducing the number of different platforms teams need to manage
- **Vendor Strategy**: Aligning with organizational multi-cloud or single-cloud strategies

## What It Checks

The rule examines all locations where providers are used:

1. **Provider configuration blocks**: `provider "name" { ... }`
2. **Resource blocks**: `resource "provider_resource" "name" { ... }`
3. **Data source blocks**: `data "provider_data_source" "name" { ... }`
4. **Ephemeral blocks**: `ephemeral "provider_ephemeral" "name" { ... }`

It extracts the provider name from resource types using the naming convention `provider_resource` (e.g., `aws_instance` → `aws`, `google_compute_instance` → `google`).

## How To Fix

Update your Terraform configuration to use only allowed providers:

1. **Remove or replace** disallowed provider configurations
2. **Migrate resources** to equivalent resources from allowed providers
3. **Update data sources** to use allowed providers
4. **Replace ephemeral resources** with allowed alternatives

If you need to use a currently disallowed provider, update the rule configuration to include it in the `allowed` list.