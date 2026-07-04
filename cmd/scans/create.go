package scans

import (
	"strings"

	"github.com/coval3nte/go-bd-gravityzone/cmd"
	"github.com/coval3nte/go-bd-gravityzone/format"
	"github.com/coval3nte/go-bd-gravityzone/gz"
	"github.com/coval3nte/go-bd-gravityzone/network"

	"github.com/spf13/cobra"
)

var scansCmd = &cobra.Command{
	Use:   "scans",
	Short: "scan operations",
}

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "create a scan task",
	RunE: func(c *cobra.Command, args []string) error {
		cfg := cmd.ConfigFrom(c)
		req := network.NewCreateScanTask()
		req.Params.SetTargetIds(strings.Split(scanIds, ","))
		req.Params.SetType(scanType)
		if scanName != "" {
			req.Params.SetName(scanName)
		}
		if scanType == 3 && (scanDepth != 0 || len(scanPaths) > 0) {
			req.Params.AddCustomScanSetting(scanDepth, scanPaths)
		}
		resp, err := gz.NewRequest(cfg.Client, network.GetApi(), req, nil)
		if err != nil {
			return err
		}
		created, err := network.DecodeCreateScanTask(resp)
		if err != nil {
			return err
		}
		return format.Print(created.Result, cfg.Format)
	},
}

var (
	scanIds   string
	scanType  int
	scanName  string
	scanDepth int
	scanPaths []string
)

func init() {
	createCmd.Flags().StringVar(&scanIds, "ids", "", "comma-separated endpoint ids (required)")
	createCmd.Flags().IntVar(&scanType, "type", 0, "scan type: 1=quick, 2=system, 3=custom (required)")
	createCmd.Flags().StringVar(&scanName, "name", "", "task name")
	createCmd.Flags().IntVar(&scanDepth, "scan-depth", 0, "custom scan depth (only with --type 3)")
	createCmd.Flags().StringArrayVar(&scanPaths, "scan-path", nil, "custom scan path, repeatable (only with --type 3)")
	createCmd.MarkFlagRequired("ids")
	createCmd.MarkFlagRequired("type")
	scansCmd.AddCommand(createCmd)
	cmd.RootCmd().AddCommand(scansCmd)
}
