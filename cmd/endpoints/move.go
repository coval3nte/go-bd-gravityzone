package endpoints

import (
	"strings"

	"github.com/coval3nte/go-bd-gravityzone/cmd"
	"github.com/coval3nte/go-bd-gravityzone/gz"
	"github.com/coval3nte/go-bd-gravityzone/network"

	"github.com/spf13/cobra"
)

var moveCmd = &cobra.Command{
	Use:   "move",
	Short: "move endpoints to a different group",
	RunE: func(c *cobra.Command, args []string) error {
		cfg := cmd.ConfigFrom(c)
		req := network.NewMoveEndpoints()
		req.Params.SetEndpointIds(strings.Split(moveIds, ","))
		req.Params.SetGroupId(moveGroup)
		resp, err := gz.NewRequest(cfg.Client, network.GetApi(), req, nil)
		if err != nil {
			return err
		}
		_, err = network.DecodeMoveEndpoints(resp)
		return err
	},
}

var (
	moveIds   string
	moveGroup string
)

func init() {
	moveCmd.Flags().StringVar(&moveIds, "ids", "", "comma-separated endpoint ids (required)")
	moveCmd.Flags().StringVar(&moveGroup, "group", "", "destination group id (required)")
	moveCmd.MarkFlagRequired("ids")
	moveCmd.MarkFlagRequired("group")
	endpointsCmd.AddCommand(moveCmd)
}
