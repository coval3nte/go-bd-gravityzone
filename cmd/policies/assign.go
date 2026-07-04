package policies

import (
	"strings"

	"github.com/coval3nte/go-bd-gravityzone/cmd"
	"github.com/coval3nte/go-bd-gravityzone/gz"
	policiesapi "github.com/coval3nte/go-bd-gravityzone/policies"

	"github.com/spf13/cobra"
)

var policiesCmd = &cobra.Command{
	Use:   "policies",
	Short: "policy operations",
}

var assignCmd = &cobra.Command{
	Use:   "assign",
	Short: "assign a policy to endpoints",
	RunE: func(c *cobra.Command, args []string) error {
		cfg := cmd.ConfigFrom(c)
		req := policiesapi.NewAssignPolicy()
		req.Params.SetTargetIds(strings.Split(assignIds, ","))
		if assignPolicy != "" {
			req.Params.SetPolicyId(assignPolicy)
		}
		if assignInherit {
			req.Params.SetInheritFromAbove()
		}
		if assignForceInherit {
			req.Params.SetForcePolicyInheritance()
		}
		resp, err := gz.NewRequest(cfg.Client, policiesapi.GetApi(), req, nil)
		if err != nil {
			return err
		}
		_, err = policiesapi.DecodeAssignPolicy(resp)
		return err
	},
}

var (
	assignIds          string
	assignPolicy       string
	assignInherit      bool
	assignForceInherit bool
)

func init() {
	assignCmd.Flags().StringVar(&assignIds, "ids", "", "comma-separated endpoint ids (required)")
	assignCmd.Flags().StringVar(&assignPolicy, "policy", "", "policy id")
	assignCmd.Flags().BoolVar(&assignInherit, "inherit-from-above", false, "inherit policy from parent")
	assignCmd.Flags().BoolVar(&assignForceInherit, "force-inheritance", false, "also apply to child endpoints")
	assignCmd.MarkFlagRequired("ids")
	policiesCmd.AddCommand(assignCmd)
	cmd.RootCmd().AddCommand(policiesCmd)
}
