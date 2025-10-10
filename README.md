# TFLint Ruleset for Terraform 

TFLint ruleset plugin for enforcing various Terraform security features

This ruleset provides rules to enforce best practices and security standards for Terraform configurations.

### NOTE: This code is not intended for production usage and is maintained in a "best effort" methodology

## Requirements

- TFLint v0.42+

## Installation

Add the plugin configuration to your `.tflint.hcl` file:

```hcl
plugin "rts" {
  enabled = true
  version = "0.1.0"
  source  = "github.com/drewmullen/tflint-ruleset-rts"
}
```

Then initialize TFLint to install the plugin:

```
$ tflint --init
```

## Rules

This ruleset includes the following rules:

|Name|Description|Severity|Enabled|Link|
| --- | --- | --- | --- | --- |
|rts_prevent_provisioners|Disallow the use of provisioner blocks|ERROR|✔|[docs](docs/rules/rts_prevent_provisioners.md)|
|rts_allowed_providers|Require that only specified providers are used (configurable)|ERROR|✘|[docs](docs/rules/rts_allowed_providers.md)|

### Configuration

The `rts_allowed_providers` rule requires configuration to specify which providers are allowed:

```hcl
plugin "rts" {
  enabled = true
  version = "0.1.0"
  source  = "github.com/drewmullen/tflint-ruleset-rts"
}

rule "rts_prevent_provisioners" {
  enabled = true
}

rule "rts_allowed_providers" {
  enabled = true
  allowed = ["aws", "azurerm"]  # Only allow AWS and Azure providers
}
```

## Example Usage

```
$ tflint
2 issue(s) found:

Error: Provisioner 'file' is not allowed. Use configuration management tools or other means instead of provisioners (rts_prevent_provisioners)

  on main.tf line 10:
  10:   provisioner "file" {

Error: Resource uses provider 'google' which is not allowed. Allowed providers: [aws, azurerm] (rts_allowed_providers)

  on main.tf line 20:
  20: resource "google_compute_instance" "vm" {
```

## Building the plugin

Clone the repository locally and run the following command:

```
$ make
```

You can easily install the built plugin with the following:

```
$ make install
```

Note that if you install the plugin with `make install`, you must omit the `version` and `source` attributes in `.tflint.hcl`:

```hcl
plugin "rts" {
  enabled = true
}
```

## Development

### Running Tests

```bash
go test ./...
```

### Running Specific Rule Tests

```bash
go test -v ./rules -run Test_RTSPreventProvisioners
go test -v ./rules -run Test_RTSAllowedProvidersRule
```

## License

This project is licensed under the Mozilla Public License 2.0 - see the [LICENSE](LICENSE) file for details.
