package groups

import (
	"github.com/coval3nte/go-bd-gravityzone/cmd"
	"github.com/coval3nte/go-bd-gravityzone/format"
	"github.com/coval3nte/go-bd-gravityzone/gz"
	"github.com/coval3nte/go-bd-gravityzone/network"

	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "create a custom group",
	RunE: func(c *cobra.Command, args []string) error {
		cfg := cmd.ConfigFrom(c)
		parent := createParent
		if parent == "" {
			parent = cfg.CompanyId
		}
		req := network.NewCreateCustomGroup()
		req.Params.SetGroupName(createName)
		req.Params.SetParent(parent)
		resp, err := gz.NewRequest(cfg.Client, network.GetApi(), req, nil)
		if err != nil {
			return err
		}
		created, err := network.DecodeCreateCustomGroup(resp)
		if err != nil {
			return err
		}
		return format.Print(created.Result, cfg.Format)
	},
}

var (
	createName   string
	createParent string
)

func init() {
	createCmd.Flags().StringVar(&createName, "name", "", "group name (required)")
	createCmd.Flags().StringVar(&createParent, "parent", "", "parent group id (defaults to company id)")
	createCmd.MarkFlagRequired("name")
	groupsCmd.AddCommand(createCmd)
}
