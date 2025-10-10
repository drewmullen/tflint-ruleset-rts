package rules

import (
	"fmt"
	"strings"

	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/logger"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// RTSDeniedProvidersRule checks whether denied providers are used
type RTSDeniedProvidersRule struct {
	tflint.DefaultRule
}

// RTSDeniedProvidersRuleConfig is a config of RTSDeniedProvidersRule
type RTSDeniedProvidersRuleConfig struct {
	Denied []string `hclext:"denied"`
}

// NewRTSDeniedProvidersRule returns a new rule
func NewRTSDeniedProvidersRule() *RTSDeniedProvidersRule {
	return &RTSDeniedProvidersRule{}
}

// Name returns the rule name
func (r *RTSDeniedProvidersRule) Name() string {
	return "rts_denied_providers"
}

// Enabled returns whether the rule is enabled by default
func (r *RTSDeniedProvidersRule) Enabled() bool {
	// Requires configuration of denied providers
	return false
}

// Severity returns the rule severity
func (r *RTSDeniedProvidersRule) Severity() tflint.Severity {
	return tflint.ERROR
}

// Link returns the rule reference link
func (r *RTSDeniedProvidersRule) Link() string {
	return "https://developer.hashicorp.com/terraform/language/providers"
}

// Check checks whether denied providers are used
func (r *RTSDeniedProvidersRule) Check(runner tflint.Runner) error {
	// Load rule configuration
	config := &RTSDeniedProvidersRuleConfig{}
	if err := runner.DecodeRuleConfig(r.Name(), config); err != nil {
		return err
	}

	// If no denied providers configured, skip check
	if len(config.Denied) == 0 {
		logger.Debug("No denied providers configured, skipping check")
		return nil
	}

	logger.Debug(fmt.Sprintf("Denied providers: %v", config.Denied))

	// Check provider blocks
	if err := r.checkProviderBlocks(runner, config); err != nil {
		return err
	}

	// Check resource usage
	if err := r.checkResourceUsage(runner, config); err != nil {
		return err
	}

	// Check data source usage
	if err := r.checkDataSourceUsage(runner, config); err != nil {
		return err
	}

	// Check ephemeral blocks
	if err := r.checkEphemeralUsage(runner, config); err != nil {
		return err
	}

	return nil
}

// checkProviderBlocks checks provider configuration blocks
func (r *RTSDeniedProvidersRule) checkProviderBlocks(runner tflint.Runner, config *RTSDeniedProvidersRuleConfig) error {
	content, err := runner.GetModuleContent(&hclext.BodySchema{
		Blocks: []hclext.BlockSchema{
			{
				Type:       "provider",
				LabelNames: []string{"name"},
			},
		},
	}, nil)
	if err != nil {
		return err
	}

	for _, provider := range content.Blocks {
		if len(provider.Labels) > 0 {
			providerName := provider.Labels[0]
			if r.isProviderDenied(providerName, config.Denied) {
				err := runner.EmitIssue(
					r,
					fmt.Sprintf("Provider '%s' is denied. Denied providers: [%s]", providerName, strings.Join(config.Denied, ", ")),
					provider.DefRange,
				)
				if err != nil {
					return err
				}
			}
		}
	}

	return nil
}

// checkResourceUsage checks resource blocks for provider usage
func (r *RTSDeniedProvidersRule) checkResourceUsage(runner tflint.Runner, config *RTSDeniedProvidersRuleConfig) error {
	content, err := runner.GetModuleContent(&hclext.BodySchema{
		Blocks: []hclext.BlockSchema{
			{
				Type:       "resource",
				LabelNames: []string{"type", "name"},
			},
		},
	}, nil)
	if err != nil {
		return err
	}

	for _, resource := range content.Blocks {
		if len(resource.Labels) > 0 {
			resourceType := resource.Labels[0]
			providerName := r.extractProviderFromResourceType(resourceType)
			if providerName != "" && r.isProviderDenied(providerName, config.Denied) {
				err := runner.EmitIssue(
					r,
					fmt.Sprintf("Resource uses provider '%s' which is denied. Denied providers: [%s]", providerName, strings.Join(config.Denied, ", ")),
					resource.DefRange,
				)
				if err != nil {
					return err
				}
			}
		}
	}

	return nil
}

// checkDataSourceUsage checks data source blocks for provider usage
func (r *RTSDeniedProvidersRule) checkDataSourceUsage(runner tflint.Runner, config *RTSDeniedProvidersRuleConfig) error {
	content, err := runner.GetModuleContent(&hclext.BodySchema{
		Blocks: []hclext.BlockSchema{
			{
				Type:       "data",
				LabelNames: []string{"type", "name"},
			},
		},
	}, nil)
	if err != nil {
		return err
	}

	for _, data := range content.Blocks {
		if len(data.Labels) > 0 {
			dataType := data.Labels[0]
			providerName := r.extractProviderFromResourceType(dataType)
			if providerName != "" && r.isProviderDenied(providerName, config.Denied) {
				err := runner.EmitIssue(
					r,
					fmt.Sprintf("Data source uses provider '%s' which is denied. Denied providers: [%s]", providerName, strings.Join(config.Denied, ", ")),
					data.DefRange,
				)
				if err != nil {
					return err
				}
			}
		}
	}

	return nil
}

// checkEphemeralUsage checks ephemeral blocks for provider usage
func (r *RTSDeniedProvidersRule) checkEphemeralUsage(runner tflint.Runner, config *RTSDeniedProvidersRuleConfig) error {
	content, err := runner.GetModuleContent(&hclext.BodySchema{
		Blocks: []hclext.BlockSchema{
			{
				Type:       "ephemeral",
				LabelNames: []string{"type", "name"},
			},
		},
	}, nil)
	if err != nil {
		return err
	}

	for _, ephemeral := range content.Blocks {
		if len(ephemeral.Labels) > 0 {
			ephemeralType := ephemeral.Labels[0]
			providerName := r.extractProviderFromResourceType(ephemeralType)
			if providerName != "" && r.isProviderDenied(providerName, config.Denied) {
				err := runner.EmitIssue(
					r,
					fmt.Sprintf("Ephemeral uses provider '%s' which is denied. Denied providers: [%s]", providerName, strings.Join(config.Denied, ", ")),
					ephemeral.DefRange,
				)
				if err != nil {
					return err
				}
			}
		}
	}

	return nil
}

// isProviderDenied checks if a provider is in the denied list
func (r *RTSDeniedProvidersRule) isProviderDenied(provider string, denied []string) bool {
	for _, deniedProvider := range denied {
		if provider == deniedProvider {
			return true
		}
	}
	return false
}

// extractProviderFromResourceType extracts provider name from resource/data/ephemeral type
// e.g., "aws_instance" -> "aws", "azurerm_virtual_machine" -> "azurerm", "random_password" -> "random"
func (r *RTSDeniedProvidersRule) extractProviderFromResourceType(resourceType string) string {
	parts := strings.SplitN(resourceType, "_", 2)
	if len(parts) >= 1 {
		return parts[0]
	}
	return ""
}