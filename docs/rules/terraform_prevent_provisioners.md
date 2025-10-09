# terraform_prevent_provisioners

Disallow the use of `provisioner` blocks in resources.

## Configuration

```hcl
rule "terraform_prevent_provisioners" {
  enabled = true
}
```

## Example

```hcl
resource "aws_instance" "web" {
  ami           = "ami-12345678"
  instance_type = "t2.micro"

  # This will trigger the rule
  provisioner "file" {
    source      = "conf/myapp.conf"
    destination = "/etc/myapp.conf"
  }

  # This will also trigger the rule
  provisioner "remote-exec" {
    inline = [
      "sudo systemctl enable myapp",
      "sudo systemctl start myapp",
    ]
  }
}
```

```
$ tflint
2 issue(s) found:

Error: Provisioner 'file' is not allowed. Use configuration management tools or other means instead of provisioners (terraform_prevent_provisioners)

  on main.tf line 6:
   6:   provisioner "file" {

Error: Provisioner 'remote-exec' is not allowed. Use configuration management tools or other means instead of provisioners (terraform_prevent_provisioners)

  on main.tf line 12:
  12:   provisioner "remote-exec" {
```

## Why

Provisioners are considered a "last resort" in Terraform and should be avoided when possible. They can make infrastructure deployments less predictable and harder to maintain because:

- They break Terraform's declarative model
- They make infrastructure harder to reproduce
- They can cause deployment failures that are difficult to debug
- They don't work well with Terraform's dependency graph
- They make it harder to track configuration changes

Instead of provisioners, consider using:
- Configuration management tools (Ansible, Chef, Puppet)
- Cloud-init or user data scripts
- Container images with pre-configured software
- Infrastructure-specific deployment tools
- Terraform modules that handle configuration through cloud provider APIs

## How To Fix

Remove the provisioner blocks and implement the same functionality using alternative approaches:

1. **For file copying**: Use cloud-init, user data, or configuration management
2. **For command execution**: Use cloud-init scripts or configuration management  
3. **For software installation**: Use pre-built images or configuration management

Replace provisioner-based configuration with declarative infrastructure code or dedicated configuration management tools.