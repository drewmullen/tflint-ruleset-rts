package rules

import (
	"fmt"
	"strings"

	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/logger"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// RTSAllowedProvidersRule checks whether only allowed providers are used
type RTSAllowedProvidersRule struct {
	tflint.DefaultRule
}

// RTSAllowedProvidersRuleConfig is a config of RTSAllowedProvidersRule
type RTSAllowedProvidersRuleConfig struct {
	Allowed []string `hclext:"allowed"`
}

// NewRTSAllowedProvidersRule returns a new rule
func NewRTSAllowedProvidersRule() *RTSAllowedProvidersRule {
	return &RTSAllowedProvidersRule{}
}

// Name returns the rule name
func (r *RTSAllowedProvidersRule) Name() string {
	return "rts_allowed_providers"
}

// Enabled returns whether the rule is enabled by default
func (r *RTSAllowedProvidersRule) Enabled() bool {
	// Requires configuration of allowed providers
	return false
}

// Severity returns the rule severity
func (r *RTSAllowedProvidersRule) Severity() tflint.Severity {
	return tflint.ERROR
}

// Link returns the rule reference link
func (r *RTSAllowedProvidersRule) Link() string {
	return "https://developer.hashicorp.com/terraform/language/providers"
}

// Check checks whether only allowed providers are used
func (r *RTSAllowedProvidersRule) Check(runner tflint.Runner) error {
	// Load rule configuration
	config := &RTSAllowedProvidersRuleConfig{}
	if err := runner.DecodeRuleConfig(r.Name(), config); err != nil {
		return err
	}

	// If no allowed providers configured, skip check
	if len(config.Allowed) == 0 {
		logger.Debug("No allowed providers configured, skipping check")
		return nil
	}

	logger.Debug(fmt.Sprintf("Allowed providers: %v", config.Allowed))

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
func (r *RTSAllowedProvidersRule) checkProviderBlocks(runner tflint.Runner, config *RTSAllowedProvidersRuleConfig) error {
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
			if !r.isProviderAllowed(providerName, config.Allowed) {
				err := runner.EmitIssue(
					r,
					fmt.Sprintf("Provider '%s' is not allowed. Allowed providers: [%s]", providerName, strings.Join(config.Allowed, ", ")),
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
func (r *RTSAllowedProvidersRule) checkResourceUsage(runner tflint.Runner, config *RTSAllowedProvidersRuleConfig) error {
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
			if providerName != "" && !r.isProviderAllowed(providerName, config.Allowed) {
				err := runner.EmitIssue(
					r,
					fmt.Sprintf("Resource uses provider '%s' which is not allowed. Allowed providers: [%s]", providerName, strings.Join(config.Allowed, ", ")),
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
func (r *RTSAllowedProvidersRule) checkDataSourceUsage(runner tflint.Runner, config *RTSAllowedProvidersRuleConfig) error {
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
			if providerName != "" && !r.isProviderAllowed(providerName, config.Allowed) {
				err := runner.EmitIssue(
					r,
					fmt.Sprintf("Data source uses provider '%s' which is not allowed. Allowed providers: [%s]", providerName, strings.Join(config.Allowed, ", ")),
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
func (r *RTSAllowedProvidersRule) checkEphemeralUsage(runner tflint.Runner, config *RTSAllowedProvidersRuleConfig) error {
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
			if providerName != "" && !r.isProviderAllowed(providerName, config.Allowed) {
				err := runner.EmitIssue(
					r,
					fmt.Sprintf("Ephemeral uses provider '%s' which is not allowed. Allowed providers: [%s]", providerName, strings.Join(config.Allowed, ", ")),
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

// isProviderAllowed checks if a provider is in the allowed list
func (r *RTSAllowedProvidersRule) isProviderAllowed(provider string, allowed []string) bool {
	for _, allowedProvider := range allowed {
		if provider == allowedProvider {
			return true
		}
	}
	return false
}

// extractProviderFromResourceType extracts provider name from resource/data/ephemeral type
// e.g., "aws_instance" -> "aws", "azurerm_virtual_machine" -> "azurerm", "random_password" -> "random"
func (r *RTSAllowedProvidersRule) extractProviderFromResourceType(resourceType string) string {
	parts := strings.SplitN(resourceType, "_", 2)
	if len(parts) >= 1 {
		return parts[0]
	}
	return ""
}