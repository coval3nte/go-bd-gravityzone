package endpoints

import (
	"strings"

	"github.com/coval3nte/go-bd-gravityzone/cmd"
	"github.com/coval3nte/go-bd-gravityzone/gz"
	"github.com/coval3nte/go-bd-gravityzone/network"

	"github.com/spf13/cobra"
)

var reconfigureCmd = &cobra.Command{
	Use:   "reconfigure",
	Short: "push a reconfigure-client task to endpoints",
	RunE: func(c *cobra.Command, args []string) error {
		cfg := cmd.ConfigFrom(c)
		task := network.NewCreateReconfigureClientTask()
		task.Params.TargetIds = strings.Split(reconfigureIds, ",")
		for name, on := range reconfigureModules.Modules() {
			task.Params.SetModule(name, on)
		}
		if reconfigureScanMode != 0 {
			task.Params.DoScanMode()
			task.Params.ScanMode.Type = reconfigureScanMode
		}
		resp, err := gz.NewRequest(cfg.Client, network.GetApi(), task, nil)
		if err != nil {
			return err
		}
		_, err = network.DecodeReconfigureClientTask(resp)
		return err
	},
}

var (
	reconfigureIds     string
	reconfigureModules = cmd.NewModuleValue()
	reconfigureScanMode int
)

func init() {
	reconfigureCmd.Flags().StringVar(&reconfigureIds, "ids", "", "comma-separated endpoint ids (required)")
	reconfigureCmd.Flags().IntVar(&reconfigureScanMode, "scan-mode", 0, "scan mode type (1=custom, 2=high, 3=medium, 4=low)")
	reconfigureCmd.Flags().Var(reconfigureModules, "module", "module toggle name=on|off (repeatable)")
	reconfigureCmd.MarkFlagRequired("ids")
	endpointsCmd.AddCommand(reconfigureCmd)
}
