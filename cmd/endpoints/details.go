package endpoints

import (
	"github.com/coval3nte/go-bd-gravityzone/cmd"
	"github.com/coval3nte/go-bd-gravityzone/format"
	"github.com/coval3nte/go-bd-gravityzone/gz"
	"github.com/coval3nte/go-bd-gravityzone/network"

	"github.com/spf13/cobra"
)

var detailsCmd = &cobra.Command{
	Use:   "details <endpointId>",
	Short: "show details for one endpoint",
	Args:  cobra.ExactArgs(1),
	RunE: func(c *cobra.Command, args []string) error {
		cfg := cmd.ConfigFrom(c)
		req := network.NewManagedEndpointDetails()
		req.Params.SetEndpointId(args[0])
		if detailsIncludeScanLogs {
			req.Params.SetIncludeScanLogs()
		}
		resp, err := gz.NewRequest(cfg.Client, network.GetApi(), req, nil)
		if err != nil {
			return err
		}
		details, err := network.DecodeManagedEndpointDetails(resp)
		if err != nil {
			return err
		}
		return format.Print(details.Result, cfg.Format)
	},
}

var detailsIncludeScanLogs bool

func init() {
	detailsCmd.Flags().BoolVar(&detailsIncludeScanLogs, "include-scan-logs", false, "include scan logs")
	endpointsCmd.AddCommand(detailsCmd)
}
