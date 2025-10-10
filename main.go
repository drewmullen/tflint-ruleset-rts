package main

import (
	"github.com/terraform-linters/tflint-plugin-sdk/plugin"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/drewmullen/tflint-ruleset-rts/rules"
)

func main() {
	plugin.Serve(&plugin.ServeOpts{
		RuleSet: &tflint.BuiltinRuleSet{
			Name:    "rts",
			Version: "0.1.0",
		Rules: []tflint.Rule{
			rules.NewRTSPreventProvisionersRule(),
			rules.NewRTSAllowedProvidersRule(),
			rules.NewRTSDeniedProvidersRule(),
		},
		},
	})
}
