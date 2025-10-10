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
  version = "0.2.0"
  source  = "github.com/drewmullen/tflint-ruleset-rts"

  signing_key = <<-KEY
    -----BEGIN PGP PUBLIC KEY BLOCK-----

    mQINBGjpaG8BEADBs8nMWmA/fnXu3jIeqCt4lEcEG3HyFo3c2ZkpqqIkT7z5W+U4
    48hLpZ8gDRAlBOJK+32ThfZd7e60TWtrf1T1hGr/rHQbLCQSk0zR3syRtQcWOr57
    lJ8DOLhTtf7NsoQ9m0sQlc0x8yQQY1cKL24ZiDl3h+zfjROpKpePxL7L5rmzxtVR
    rEnj6we/KWmH1oYzU7aUkCjsK6mtx2OdavUgTBrZ/V2Fw5J3kSwM1dLgKL+F7RKF
    TKaSC/k4vKuHmRPtYEJRTyVVgfNk22RHUbM64x6N8AR+o3I0U5jnaXEFOUdBo8oN
    ExtNZkPjTtHvxET6UwaccjWpY99mCvE6FH9VqYcvFfufMnwpDV3+ieZZjmBZ4EIN
    5CTovkJ/nIDUfD3vgEFfqhBaCJUHQQJUbR8islr6hvb56ANzZPiB8gQnf94nDILY
    D3cCZtB3DpD11OSUIJZpO+feVTV23JXPjkE1zkRRvWyNskcizj+Oc+yLt3wmaXF7
    MSwLqp53lG1g/OAmbpq0uL7yMMdGu2TRnjh1PwVQl/ESIf9L0Aahc02P/OPT1eyn
    WcUwV6QQTduZJOPNhdqjYAQWsew7zO1aF23GwGeGQCHnnEpPbe2PPMNl3nMrvJlD
    2uPwH2W2dfsw5OeIP2WpY8VjNR3frRJIj3veKLzJKN13LSUTuXTsRUXw9wARAQAB
    tCNEcmV3IE11bGxlbiA8bXVsbGVuLmRyZXdAZ21haWwuY29tPokCVwQTAQgAQRYh
    BHCjujVcvQt6Vvbzyy8YVFbG/BsiBQJo6WhvAhsDBQkFo5qABQsJCAcCAiICBhUK
    CQgLAgQWAgMBAh4HAheAAAoJEC8YVFbG/Bsi/zoP/0p6r/O21mK5gQ+T8zzum+aP
    zo6tTPZEmrB+WnXaIEX1VJRPCSlI9jgW9oAvNB4j2bnrbkVxx2BVA12aiHgoBoSr
    TkR+VdpRRdSTemQIuRrm+kmXjoTNHSgr3C01BThCiY8pCYAgzSM5qzBBRWb+8tGI
    B/CMGd9gPfBzxQeQl3mXucVGl+uULjr6PGdrA9vpp0kl2GEsnKULfPOxkEoT3De3
    1MTKUAVl0cAHgZWzS/5euwg8dgXGjUToQG0WdXKoMWt48iR3h5Pdxjl8tjHb9JPm
    GKHgguQ+JbG5TQ+LZnIgxKh66bis3xkd9r60x3Mcf0DYbAKgfAWgmxIjiHkzd3q0
    aaww5QzTsbg0rormY4pmmWihuPuzSMRxHAn4RiQQFjZKoDmN/wyn3vGS9kndlNh6
    3v9cYOq5F9Nr/6mz2kydLPoQZl2T3BLOUosPFhaQfyaydyPQA/hqxv/lLlN5dGOM
    621ftJj+yBWCiUBUSMoVXuNWXa8fte8QgKCxZlRc9dSR+dYwlfXB/4qpHb19/z1q
    0b0TiGl/7agSABeDjuWS+VuP9rK0wO7kDBSvctWmoCAbSs789T7ygr66oX3+4VaY
    7lDM0ZcWWaEqYwmhMRi4jy4zZG1QMvWaEVs5UlDP3kUlLewGr17cpFnJpdlg1P+/
    yMbY4fnWuwW5jA9HBgrb
    =fvy6
    -----END PGP PUBLIC KEY BLOCK-----
  KEY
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
|rts_denied_providers|Require that specified providers are not used (configurable)|ERROR|✘|[docs](docs/rules/rts_denied_providers.md)|

### Configuration

The `rts_allowed_providers` and `rts_denied_providers` rules require configuration to specify which providers are allowed/disallowed:

```hcl
rule "rts_allowed_providers" {
  enabled = true
  allowed = ["aws", "azurerm"]  # Only allow AWS and Azure providers
}

rule "rts_denied_providers" {
  enabled = true
  denied  = ["google", "external"]  # Only allow AWS and Azure providers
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
