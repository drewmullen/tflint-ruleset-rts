package rules

import (
	"testing"

	hcl "github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/helper"
)

func Test_RTSAllowedProvidersRule(t *testing.T) {
	tests := []struct {
		Name     string
		Content  string
		Config   string
		Expected helper.Issues
	}{
		{
			Name: "allowed provider block",
			Content: `
provider "aws" {
  region = "us-west-2"
}`,
			Config: `
rule "rts_allowed_providers" {
  enabled = true
  allowed = ["aws"]
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "disallowed provider block",
			Content: `
provider "google" {
  project = "my-project"
}`,
			Config: `
rule "rts_allowed_providers" {
  enabled = true
  allowed = ["aws"]
}`,
			Expected: helper.Issues{
				{
					Rule:    NewRTSAllowedProvidersRule(),
					Message: "Provider 'google' is not allowed. Allowed providers: [aws]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 18},
					},
				},
			},
		},
		{
			Name: "allowed resource",
			Content: `
resource "aws_instance" "web" {
  ami           = "ami-12345"
  instance_type = "t2.micro"
}`,
			Config: `
rule "rts_allowed_providers" {
  enabled = true
  allowed = ["aws"]
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "disallowed resource",
			Content: `
resource "google_compute_instance" "web" {
  name         = "test"
  machine_type = "e2-micro"
}`,
			Config: `
rule "rts_allowed_providers" {
  enabled = true
  allowed = ["aws"]
}`,
			Expected: helper.Issues{
				{
					Rule:    NewRTSAllowedProvidersRule(),
					Message: "Resource uses provider 'google' which is not allowed. Allowed providers: [aws]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 41},
					},
				},
			},
		},
		{
			Name: "allowed data source",
			Content: `
data "aws_ami" "ubuntu" {
  most_recent = true
  owners      = ["099720109477"]
}`,
			Config: `
rule "rts_allowed_providers" {
  enabled = true
  allowed = ["aws"]
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "disallowed data source",
			Content: `
data "azurerm_client_config" "current" {}`,
			Config: `
rule "rts_allowed_providers" {
  enabled = true
  allowed = ["aws"]
}`,
			Expected: helper.Issues{
				{
					Rule:    NewRTSAllowedProvidersRule(),
					Message: "Data source uses provider 'azurerm' which is not allowed. Allowed providers: [aws]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 39},
					},
				},
			},
		},
		{
			Name: "allowed ephemeral",
			Content: `
ephemeral "random_password" "admin" {
  length = 16
}`,
			Config: `
rule "rts_allowed_providers" {
  enabled = true
  allowed = ["random"]
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "disallowed ephemeral",
			Content: `
ephemeral "random_password" "admin" {
  length = 16
}`,
			Config: `
rule "rts_allowed_providers" {
  enabled = true
  allowed = ["aws"]
}`,
			Expected: helper.Issues{
				{
					Rule:    NewRTSAllowedProvidersRule(),
					Message: "Ephemeral uses provider 'random' which is not allowed. Allowed providers: [aws]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 36},
					},
				},
			},
		},
		{
			Name: "multiple providers - mixed allowed/disallowed",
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

resource "google_compute_instance" "disallowed" {
  name = "test"
}

data "azurerm_client_config" "also_disallowed" {}

ephemeral "random_password" "disallowed_too" {
  length = 16
}`,
			Config: `
rule "rts_allowed_providers" {
  enabled = true
  allowed = ["aws"]
}`,
			Expected: helper.Issues{
				{
					Rule:    NewRTSAllowedProvidersRule(),
					Message: "Resource uses provider 'google' which is not allowed. Allowed providers: [aws]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 22, Column: 1},
						End:      hcl.Pos{Line: 22, Column: 48},
					},
				},
				{
					Rule:    NewRTSAllowedProvidersRule(),
					Message: "Data source uses provider 'azurerm' which is not allowed. Allowed providers: [aws]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 26, Column: 1},
						End:      hcl.Pos{Line: 26, Column: 47},
					},
				},
				{
					Rule:    NewRTSAllowedProvidersRule(),
					Message: "Ephemeral uses provider 'random' which is not allowed. Allowed providers: [aws]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 28, Column: 1},
						End:      hcl.Pos{Line: 28, Column: 45},
					},
				},
			},
		},
		{
			Name: "minimal configuration - should allow everything specified",
			Content: `
resource "aws_instance" "web" {
  ami           = "ami-12345"
  instance_type = "t2.micro"
}`,
			Config: `
rule "rts_allowed_providers" {
  enabled = true
  allowed = ["aws"]
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "empty allowed list - should skip",
			Content: `
resource "aws_instance" "web" {
  ami           = "ami-12345"
  instance_type = "t2.micro"
}`,
			Config: `
rule "rts_allowed_providers" {
  enabled = true
  allowed = []
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "multiple allowed providers",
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
rule "rts_allowed_providers" {
  enabled = true
  allowed = ["aws", "azurerm"]
}`,
			Expected: helper.Issues{
				{
					Rule:    NewRTSAllowedProvidersRule(),
					Message: "Resource uses provider 'google' which is not allowed. Allowed providers: [aws, azurerm]",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 11, Column: 1},
						End:      hcl.Pos{Line: 11, Column: 42},
					},
				},
			},
		},
	}

	rule := NewRTSAllowedProvidersRule()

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