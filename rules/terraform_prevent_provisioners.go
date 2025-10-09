package rules

import (
	"fmt"

	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/logger"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// TerraformPreventProvisionersRule checks whether provisioner blocks are used in resources
type TerraformPreventProvisionersRule struct {
	tflint.DefaultRule
}

// NewTerraformPreventProvisionersRule returns a new rule
func NewTerraformPreventProvisionersRule() *TerraformPreventProvisionersRule {
	return &TerraformPreventProvisionersRule{}
}

// Name returns the rule name
func (r *TerraformPreventProvisionersRule) Name() string {
	return "terraform_prevent_provisioners"
}

// Enabled returns whether the rule is enabled by default
func (r *TerraformPreventProvisionersRule) Enabled() bool {
	return true
}

// Severity returns the rule severity
func (r *TerraformPreventProvisionersRule) Severity() tflint.Severity {
	return tflint.ERROR
}

// Link returns the rule reference link
func (r *TerraformPreventProvisionersRule) Link() string {
	return "https://developer.hashicorp.com/terraform/language/block/resource#provisioner"
}

// Check checks whether provisioner blocks are used in any resource
func (r *TerraformPreventProvisionersRule) Check(runner tflint.Runner) error {
	// Get all resources with provisioner blocks
	resources, err := runner.GetModuleContent(&hclext.BodySchema{
		Blocks: []hclext.BlockSchema{
			{
				Type:       "resource",
				LabelNames: []string{"type", "name"},
				Body: &hclext.BodySchema{
					Blocks: []hclext.BlockSchema{
						{
							Type:       "provisioner",
							LabelNames: []string{"type"},
						},
					},
				},
			},
		},
	}, nil)
	if err != nil {
		return err
	}

	logger.Debug(fmt.Sprintf("Checking %d resource blocks for provisioners", len(resources.Blocks)))

	for _, resource := range resources.Blocks {
		for _, provisioner := range resource.Body.Blocks {
			if provisioner.Type == "provisioner" {
				provisionerType := "unknown"
				if len(provisioner.Labels) > 0 {
					provisionerType = provisioner.Labels[0]
				}

				err := runner.EmitIssue(
					r,
					fmt.Sprintf("Provisioner '%s' is not allowed. Use configuration management tools or other means instead of provisioners", provisionerType),
					provisioner.DefRange,
				)
				if err != nil {
					return err
				}
			}
		}
	}

	return nil
}