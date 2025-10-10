package rules

import (
	"testing"

	hcl "github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/helper"
)

func Test_RTSDeniedProvidersRule(t *testing.T) {
	tests := []struct {
		Name     string
		Content  string
		Config   string
		Expected helper.Issues
	}{
		{
			Name: "allowed provider block (not in denied list)",
			Content: `
provider "aws" {
  region = "us-west-2"
}`,
			Config: `
rule "rts_denied_providers" {
  enabled = true
  denied = ["google"]
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "denied provider block",
			Content: `
provider "google" {
  project = "my-project"
}`,
			Config: `
rule "rts_denied_providers" {
  enabled = true
  denied = ["google"]
}`,
			Expected: helper.Issues{
				{
					Rule:    NewRTSDeniedProvidersRule(),
					Message: "Provider 'google' is denied. Denied providers: [google]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 18},
					},
				},
			},
		},
		{
			Name: "allowed resource (provider not in denied list)",
			Content: `
resource "aws_instance" "web" {
  ami           = "ami-12345"
  instance_type = "t2.micro"
}`,
			Config: `
rule "rts_denied_providers" {
  enabled = true
  denied = ["google"]
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "denied resource",
			Content: `
resource "google_compute_instance" "web" {
  name         = "test"
  machine_type = "e2-micro"
}`,
			Config: `
rule "rts_denied_providers" {
  enabled = true
  denied = ["google"]
}`,
			Expected: helper.Issues{
				{
					Rule:    NewRTSDeniedProvidersRule(),
					Message: "Resource uses provider 'google' which is denied. Denied providers: [google]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 41},
					},
				},
			},
		},
		{
			Name: "allowed data source (provider not in denied list)",
			Content: `
data "aws_ami" "ubuntu" {
  most_recent = true
  owners      = ["099720109477"]
}`,
			Config: `
rule "rts_denied_providers" {
  enabled = true
  denied = ["google"]
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "denied data source",
			Content: `
data "azurerm_client_config" "current" {}`,
			Config: `
rule "rts_denied_providers" {
  enabled = true
  denied = ["azurerm"]
}`,
			Expected: helper.Issues{
				{
					Rule:    NewRTSDeniedProvidersRule(),
					Message: "Data source uses provider 'azurerm' which is denied. Denied providers: [azurerm]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 39},
					},
				},
			},
		},
		{
			Name: "allowed ephemeral (provider not in denied list)",
			Content: `
ephemeral "aws_secretsmanager_secret_version" "admin" {
  secret_id = "admin-password"
}`,
			Config: `
rule "rts_denied_providers" {
  enabled = true
  denied = ["random"]
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "denied ephemeral",
			Content: `
ephemeral "random_password" "admin" {
  length = 16
}`,
			Config: `
rule "rts_denied_providers" {
  enabled = true
  denied = ["random"]
}`,
			Expected: helper.Issues{
				{
					Rule:    NewRTSDeniedProvidersRule(),
					Message: "Ephemeral uses provider 'random' which is denied. Denied providers: [random]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 36},
					},
				},
			},
		},
		{
			Name: "multiple providers - mixed allowed/denied",
			Content: `
terraform {
  required_providers {
    aws = {
      source = "hashicorp/aws"
    }
    google = {
      source = "hashicorp/google"
    }
  }
}

provider "aws" {
  region = "us-west-2"
}

resource "aws_instance" "allowed" {
  ami           = "ami-12345"
  instance_type = "t2.micro"
}

resource "google_compute_instance" "denied" {
  name = "test"
}

data "azurerm_client_config" "also_denied" {}

ephemeral "random_password" "also_denied_too" {
  length = 16
}`,
			Config: `
rule "rts_denied_providers" {
  enabled = true
  denied = ["google", "azurerm", "random"]
}`,
			Expected: helper.Issues{
				{
					Rule:    NewRTSDeniedProvidersRule(),
					Message: "Resource uses provider 'google' which is denied. Denied providers: [google, azurerm, random]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 22, Column: 1},
						End:      hcl.Pos{Line: 22, Column: 44},
					},
				},
				{
					Rule:    NewRTSDeniedProvidersRule(),
					Message: "Data source uses provider 'azurerm' which is denied. Denied providers: [google, azurerm, random]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 26, Column: 1},
						End:      hcl.Pos{Line: 26, Column: 43},
					},
				},
				{
					Rule:    NewRTSDeniedProvidersRule(),
					Message: "Ephemeral uses provider 'random' which is denied. Denied providers: [google, azurerm, random]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 28, Column: 1},
						End:      hcl.Pos{Line: 28, Column: 46},
					},
				},
			},
		},
		{
			Name: "all providers allowed (none in denied list)",
			Content: `
resource "aws_instance" "web1" {
  ami           = "ami-12345"
  instance_type = "t2.micro"
}

resource "azurerm_virtual_machine" "web2" {
  name = "vm"
}

resource "google_compute_instance" "web3" {
  name = "gcp-vm"
}`,
			Config: `
rule "rts_denied_providers" {
  enabled = true
  denied = ["oracle"]
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "empty denied list - should skip and allow everything",
			Content: `
resource "aws_instance" "web" {
  ami           = "ami-12345"
  instance_type = "t2.micro"
}

resource "google_compute_instance" "web2" {
  name = "gcp-vm"
}`,
			Config: `
rule "rts_denied_providers" {
  enabled = true
  denied = []
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "multiple denied providers - single violation",
			Content: `
resource "aws_instance" "web1" {
  ami           = "ami-12345"
  instance_type = "t2.micro"
}

resource "azurerm_virtual_machine" "web2" {
  name = "vm"
}

resource "google_compute_instance" "web3" {
  name = "gcp-vm"
}`,
			Config: `
rule "rts_denied_providers" {
  enabled = true
  denied = ["google", "oracle"]
}`,
			Expected: helper.Issues{
				{
					Rule:    NewRTSDeniedProvidersRule(),
					Message: "Resource uses provider 'google' which is denied. Denied providers: [google, oracle]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 11, Column: 1},
						End:      hcl.Pos{Line: 11, Column: 42},
					},
				},
			},
		},
		{
			Name: "provider with aliases - denied provider",
			Content: `
provider "google" {
  alias   = "us-west1"
  project = "my-project"
  region  = "us-west1"
}

resource "google_compute_instance" "web" {
  provider = google.us-west1
  name     = "test"
}`,
			Config: `
rule "rts_denied_providers" {
  enabled = true
  denied = ["google"]
}`,
			Expected: helper.Issues{
				{
					Rule:    NewRTSDeniedProvidersRule(),
					Message: "Provider 'google' is denied. Denied providers: [google]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 18},
					},
				},
				{
					Rule:    NewRTSDeniedProvidersRule(),
					Message: "Resource uses provider 'google' which is denied. Denied providers: [google]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 8, Column: 1},
						End:      hcl.Pos{Line: 8, Column: 41},
					},
				},
			},
		},
		{
			Name: "complex resource type extraction",
			Content: `
resource "kubernetes_deployment" "app" {
  metadata {
    name = "app"
  }
}

resource "helm_release" "app" {
  name = "my-app"
}`,
			Config: `
rule "rts_denied_providers" {
  enabled = true
  denied = ["kubernetes"]
}`,
			Expected: helper.Issues{
				{
					Rule:    NewRTSDeniedProvidersRule(),
					Message: "Resource uses provider 'kubernetes' which is denied. Denied providers: [kubernetes]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 39},
					},
				},
			},
		},
	}

	rule := NewRTSDeniedProvidersRule()

	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			runner := helper.TestRunner(t, map[string]string{"resource.tf": test.Content, ".tflint.hcl": test.Config})

			if err := rule.Check(runner); err != nil {
				t.Fatalf("Unexpected error occurred: %s", err)
			}

			helper.AssertIssues(t, test.Expected, runner.Issues)
		})
	}
}