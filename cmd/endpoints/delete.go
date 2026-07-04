package endpoints

import (
	"github.com/coval3nte/go-bd-gravityzone/cmd"
	"github.com/coval3nte/go-bd-gravityzone/gz"
	"github.com/coval3nte/go-bd-gravityzone/network"

	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete <endpointId>",
	Short: "delete an endpoint (call twice with --force to permanently remove)",
	Args:  cobra.ExactArgs(1),
	RunE: func(c *cobra.Command, args []string) error {
		cfg := cmd.ConfigFrom(c)
		if err := callDelete(cfg, args[0]); err != nil {
			return err
		}
		if deleteForce {
			if err := callDelete(cfg, args[0]); err != nil {
				return err
			}
		}
		return nil
	},
}

var deleteForce bool

func init() {
	deleteCmd.Flags().BoolVar(&deleteForce, "force", false, "call the api twice to permanently remove")
	endpointsCmd.AddCommand(deleteCmd)
}

func callDelete(cfg cmd.Config, id string) error {
	req := network.NewDeleteEndpoint()
	req.Params.SetEndpointId(id)
	resp, err := gz.NewRequest(cfg.Client, network.GetApi(), req, nil)
	if err != nil {
		return err
	}
	_, err = network.DecodeDeleteEndpoint(resp)
	return err
}
