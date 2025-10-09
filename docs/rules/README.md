# Rules

This directory contains documentation for all rules in the RTS (Terraform Security Standards) ruleset.

## Available Rules

| Name | Description | Severity | Enabled by Default | Configuration Required |
|------|-------------|----------|--------------------|-----------------------|
| [rts_prevent_provisioners](rts_prevent_provisioners.md) | Disallow the use of provisioner blocks | ERROR | ✔ | No |
| [rts_allowed_providers](rts_allowed_providers.md) | Require that only specified providers are used | ERROR | ✘ | Yes |

## Rule Categories

### Security & Best Practices
- `rts_prevent_provisioners` - Prevents use of provisioners which are considered anti-patterns

### Compliance & Governance  
- `rts_allowed_providers` - Enforces organizational provider restrictions