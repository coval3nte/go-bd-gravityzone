package groups

import (
	"github.com/coval3nte/go-bd-gravityzone/cmd"
	"github.com/coval3nte/go-bd-gravityzone/format"

	"github.com/spf13/cobra"
)

var groupsCmd = &cobra.Command{
	Use:   "groups",
	Short: "group operations",
}

var treeCmd = &cobra.Command{
	Use:   "tree",
	Short: "show the group hierarchy with endpoints",
	RunE: func(c *cobra.Command, args []string) error {
		cfg := cmd.ConfigFrom(c)
		hierarchy, err := cfg.Client.GetAllGroups(cfg.CompanyId)
		if err != nil {
			return err
		}
		endpoints, err := cfg.Client.GetAllEndpoints(cfg.CompanyId, 1, cmd.DefaultPerPage)
		if err != nil {
			return err
		}
		hierarchy.ApplyEndpoints(endpoints.ByGroup())
		return format.Print(hierarchy, cfg.Format)
	},
}

func init() {
	groupsCmd.AddCommand(treeCmd)
	cmd.RootCmd().AddCommand(groupsCmd)
}
