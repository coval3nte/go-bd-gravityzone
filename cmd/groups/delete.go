package groups

import (
	"github.com/coval3nte/go-bd-gravityzone/cmd"
	"github.com/coval3nte/go-bd-gravityzone/gz"
	"github.com/coval3nte/go-bd-gravityzone/network"

	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "delete a custom group",
	RunE: func(c *cobra.Command, args []string) error {
		cfg := cmd.ConfigFrom(c)
		req := network.NewDeleteCustomGroup()
		req.Params.SetGroupId(deleteId)
		if deleteForce {
			req.Params.SetForce()
		}
		resp, err := gz.NewRequest(cfg.Client, network.GetApi(), req, nil)
		if err != nil {
			return err
		}
		_, err = network.DecodeDeleteCustomGroup(resp)
		return err
	},
}

var (
	deleteId    string
	deleteForce bool
)

func init() {
	deleteCmd.Flags().StringVar(&deleteId, "id", "", "group id (required)")
	deleteCmd.Flags().BoolVar(&deleteForce, "force", false, "force deletion even if non-empty")
	deleteCmd.MarkFlagRequired("id")
	groupsCmd.AddCommand(deleteCmd)
}
