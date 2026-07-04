package endpoints

import (
	"github.com/coval3nte/go-bd-gravityzone/cmd"
	"github.com/coval3nte/go-bd-gravityzone/format"
	"github.com/coval3nte/go-bd-gravityzone/gz"

	"github.com/spf13/cobra"
)

var endpointsCmd = &cobra.Command{
	Use:   "endpoints",
	Short: "endpoint operations",
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "list managed endpoints",
	RunE: func(c *cobra.Command, args []string) error {
		cfg := cmd.ConfigFrom(c)
		var eps gz.EndpointList
		var err error
		if listAll {
			eps, err = cfg.Client.GetAllEndpoints(cfg.CompanyId, listPage, listPerPage)
		} else {
			eps, err = cfg.Client.GetEndpointsPage(cfg.CompanyId, listPage, listPerPage)
		}
		if err != nil {
			return err
		}
		return format.Print(eps, cfg.Format)
	},
}

var (
	listPage    uint
	listPerPage uint
	listAll     bool
)

func init() {
	listCmd.Flags().UintVarP(&listPage, "page", "p", 1, "page number (1-indexed, ignored with --all)")
	listCmd.Flags().UintVarP(&listPerPage, "per-page", "n", 100, "items per page (max 1000)")
	listCmd.Flags().BoolVar(&listAll, "all", false, "follow HasMoreRecords and fetch every page")
	endpointsCmd.AddCommand(listCmd)
	cmd.RootCmd().AddCommand(endpointsCmd)
}
