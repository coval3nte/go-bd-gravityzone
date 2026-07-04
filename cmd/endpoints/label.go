package endpoints

import (
	"github.com/coval3nte/go-bd-gravityzone/cmd"
	"github.com/coval3nte/go-bd-gravityzone/gz"
	"github.com/coval3nte/go-bd-gravityzone/network"

	"github.com/spf13/cobra"
)

var labelCmd = &cobra.Command{
	Use:   "label",
	Short: "set an endpoint's label",
	RunE: func(c *cobra.Command, args []string) error {
		cfg := cmd.ConfigFrom(c)
		req := network.NewSetEndpointLabel()
		req.Params.EndpointId = labelId
		req.Params.Label = labelText
		resp, err := gz.NewRequest(cfg.Client, network.GetApi(), req, nil)
		if err != nil {
			return err
		}
		_, err = network.DecodeEndpointLabel(resp)
		return err
	},
}

var (
	labelId   string
	labelText string
)

func init() {
	labelCmd.Flags().StringVar(&labelId, "id", "", "endpoint id (required)")
	labelCmd.Flags().StringVar(&labelText, "label", "", "new label (required)")
	labelCmd.MarkFlagRequired("id")
	labelCmd.MarkFlagRequired("label")
	endpointsCmd.AddCommand(labelCmd)
}
