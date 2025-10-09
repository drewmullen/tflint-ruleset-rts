package rules

import (
	"testing"

	hcl "github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/helper"
)

func Test_TerraformPreventProvisioners(t *testing.T) {
	tests := []struct {
		Name     string
		Content  string
		Expected helper.Issues
	}{
		{
			Name: "file provisioner found",
			Content: `
resource "aws_instance" "web" {
    ami           = "ami-12345"
    instance_type = "t2.micro"
    
    provisioner "file" {
        source      = "conf/myapp.conf"
        destination = "/etc/myapp.conf"
    }
}`,
			Expected: helper.Issues{
				{
					Rule:    NewTerraformPreventProvisionersRule(),
					Message: "Provisioner 'file' is not allowed. Use configuration management tools or other means instead of provisioners",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 6, Column: 5},
						End:      hcl.Pos{Line: 6, Column: 23},
					},
				},
			},
		},
		{
			Name: "local-exec provisioner found",
			Content: `
resource "aws_instance" "web" {
    ami           = "ami-12345"
    instance_type = "t2.micro"
    
    provisioner "local-exec" {
        command = "echo 'Instance created'"
    }
}`,
			Expected: helper.Issues{
				{
					Rule:    NewTerraformPreventProvisionersRule(),
					Message: "Provisioner 'local-exec' is not allowed. Use configuration management tools or other means instead of provisioners",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 6, Column: 5},
						End:      hcl.Pos{Line: 6, Column: 29},
					},
				},
			},
		},
		{
			Name: "remote-exec provisioner found",
			Content: `
resource "aws_instance" "web" {
    ami           = "ami-12345"
    instance_type = "t2.micro"
    
    connection {
        type     = "ssh"
        user     = "root"
        host     = self.public_ip
    }
    
    provisioner "remote-exec" {
        inline = [
            "puppet apply",
            "consul join ${aws_instance.web.private_ip}",
        ]
    }
}`,
			Expected: helper.Issues{
				{
					Rule:    NewTerraformPreventProvisionersRule(),
					Message: "Provisioner 'remote-exec' is not allowed. Use configuration management tools or other means instead of provisioners",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 12, Column: 5},
						End:      hcl.Pos{Line: 12, Column: 30},
					},
				},
			},
		},
		{
			Name: "multiple provisioners found",
			Content: `
resource "aws_instance" "web" {
    ami           = "ami-12345"
    instance_type = "t2.micro"
    
    provisioner "file" {
        source      = "script.sh"
        destination = "/tmp/script.sh"
    }
    
    provisioner "remote-exec" {
        inline = [
            "chmod +x /tmp/script.sh",
            "/tmp/script.sh args",
        ]
    }
}`,
			Expected: helper.Issues{
				{
					Rule:    NewTerraformPreventProvisionersRule(),
					Message: "Provisioner 'file' is not allowed. Use configuration management tools or other means instead of provisioners",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 6, Column: 5},
						End:      hcl.Pos{Line: 6, Column: 23},
					},
				},
				{
					Rule:    NewTerraformPreventProvisionersRule(),
					Message: "Provisioner 'remote-exec' is not allowed. Use configuration management tools or other means instead of provisioners",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 11, Column: 5},
						End:      hcl.Pos{Line: 11, Column: 30},
					},
				},
			},
		},
		{
			Name: "provisioner with destroy-time behavior",
			Content: `
resource "aws_instance" "web" {
    ami           = "ami-12345"
    instance_type = "t2.micro"
    
    provisioner "local-exec" {
        when    = destroy
        command = "echo 'Instance destroyed'"
    }
}`,
			Expected: helper.Issues{
				{
					Rule:    NewTerraformPreventProvisionersRule(),
					Message: "Provisioner 'local-exec' is not allowed. Use configuration management tools or other means instead of provisioners",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 6, Column: 5},
						End:      hcl.Pos{Line: 6, Column: 29},
					},
				},
			},
		},
		{
			Name: "provisioner with failure behavior",
			Content: `
resource "aws_instance" "web" {
    ami           = "ami-12345"
    instance_type = "t2.micro"
    
    provisioner "local-exec" {
        command    = "echo 'The server IP is ${self.private_ip}'"
        on_failure = continue
    }
}`,
			Expected: helper.Issues{
				{
					Rule:    NewTerraformPreventProvisionersRule(),
					Message: "Provisioner 'local-exec' is not allowed. Use configuration management tools or other means instead of provisioners",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 6, Column: 5},
						End:      hcl.Pos{Line: 6, Column: 29},
					},
				},
			},
		},
		{
			Name: "no provisioners - should pass",
			Content: `
resource "aws_instance" "web" {
    ami           = "ami-12345"
    instance_type = "t2.micro"
    
    tags = {
        Name = "web-server"
    }
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "multiple resources - one with provisioner",
			Content: `
resource "aws_instance" "web1" {
    ami           = "ami-12345"
    instance_type = "t2.micro"
}

resource "aws_instance" "web2" {
    ami           = "ami-12345"
    instance_type = "t2.micro"
    
    provisioner "file" {
        content     = "ami used: ${self.ami}"
        destination = "/tmp/file.log"
    }
}`,
			Expected: helper.Issues{
				{
					Rule:    NewTerraformPreventProvisionersRule(),
					Message: "Provisioner 'file' is not allowed. Use configuration management tools or other means instead of provisioners",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 11, Column: 5},
						End:      hcl.Pos{Line: 11, Column: 23},
					},
				},
			},
		},
	}

	rule := NewTerraformPreventProvisionersRule()

	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			runner := helper.TestRunner(t, map[string]string{"resource.tf": test.Content})

			if err := rule.Check(runner); err != nil {
				t.Fatalf("Unexpected error occurred: %s", err)
			}

			helper.AssertIssues(t, test.Expected, runner.Issues)
		})
	}
}