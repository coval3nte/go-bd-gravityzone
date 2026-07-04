package groups

import (
	"fmt"

	"github.com/coval3nte/go-bd-gravityzone/cmd"
	"github.com/coval3nte/go-bd-gravityzone/gz"
	"github.com/coval3nte/go-bd-gravityzone/network"

	"github.com/spf13/cobra"
)

var reconfigureCmd = &cobra.Command{
	Use:   "reconfigure",
	Short: "push a reconfigure-client task to all endpoints in a group",
	RunE: func(c *cobra.Command, args []string) error {
		cfg := cmd.ConfigFrom(c)
		byGroup, err := cfg.Client.EndpointsByGroup(cfg.CompanyId, 1, cmd.DefaultPerPage)
		if err != nil {
			return err
		}
		endpoints := byGroup[reconfigureGroup]
		if len(endpoints) == 0 {
			return fmt.Errorf("no endpoints in group %s", reconfigureGroup)
		}
		targetIds := make([]string, len(endpoints))
		for i, ep := range endpoints {
			targetIds[i] = ep.Id
		}
		if reconfigureDryRun {
			for _, id := range targetIds {
				fmt.Println(id)
			}
			return nil
		}
		task := network.NewCreateReconfigureClientTask()
		task.Params.TargetIds = targetIds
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
		if err != nil {
			return err
		}
		fmt.Printf("ok (%d endpoints)\n", len(targetIds))
		return nil
	},
}

var (
	reconfigureGroup    string
	reconfigureModules  = cmd.NewModuleValue()
	reconfigureScanMode int
	reconfigureDryRun   bool
)

func init() {
	reconfigureCmd.Flags().StringVar(&reconfigureGroup, "group", "", "group id whose endpoints to reconfigure (required)")
	reconfigureCmd.Flags().IntVar(&reconfigureScanMode, "scan-mode", 0, "scan mode type (1=custom, 2=high, 3=medium, 4=low)")
	reconfigureCmd.Flags().BoolVar(&reconfigureDryRun, "dry-run", false, "list target endpoint ids without sending the task")
	reconfigureCmd.Flags().Var(reconfigureModules, "module", "module toggle name=on|off (repeatable)")
	reconfigureCmd.MarkFlagRequired("group")
	groupsCmd.AddCommand(reconfigureCmd)
}
