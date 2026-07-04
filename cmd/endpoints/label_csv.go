package endpoints

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"

	"github.com/coval3nte/go-bd-gravityzone/cmd"
	"github.com/coval3nte/go-bd-gravityzone/gz"
	"github.com/coval3nte/go-bd-gravityzone/network"

	"github.com/spf13/cobra"
)

var labelCSVCmd = &cobra.Command{
	Use:   "label-csv",
	Short: "label endpoints by matching username,mac rows in a csv",
	RunE: func(c *cobra.Command, args []string) error {
		cfg := cmd.ConfigFrom(c)

		f, err := os.Open(labelCSVPath)
		if err != nil {
			return err
		}
		defer f.Close()

		reader := csv.NewReader(f)
		rows, err := reader.ReadAll()
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return fmt.Errorf("csv is empty")
		}
		if strings.EqualFold(strings.TrimSpace(rows[0][0]), "username") {
			rows = rows[1:]
		}

		eps, err := cfg.Client.GetAllEndpoints(cfg.CompanyId, 1, cmd.DefaultPerPage)
		if err != nil {
			return err
		}
		byMac := make(map[string]string)
		for _, ep := range eps {
			for _, mac := range ep.Macs {
				byMac[normalizeMac(mac)] = ep.Id
			}
		}

		for _, row := range rows {
			if len(row) < 2 {
				continue
			}
			username := strings.TrimSpace(row[0])
			macRaw := strings.TrimSpace(row[1])
			id, ok := byMac[normalizeMac(macRaw)]
			if !ok {
				fmt.Printf("%s -> no match (%s)\n", username, macRaw)
				continue
			}
			if labelCSVDryRun {
				fmt.Printf("%s -> %s\n", username, id)
				continue
			}
			req := network.NewSetEndpointLabel()
			req.Params.EndpointId = id
			req.Params.Label = username
			resp, err := gz.NewRequest(cfg.Client, network.GetApi(), req, nil)
			if err != nil {
				fmt.Printf("%s -> error: %v\n", username, err)
				continue
			}
			if _, err := network.DecodeEndpointLabel(resp); err != nil {
				fmt.Printf("%s -> error: %v\n", username, err)
				continue
			}
			fmt.Printf("%s -> ok (%s)\n", username, id)
		}
		return nil
	},
}

var (
	labelCSVPath  string
	labelCSVDryRun bool
)

func init() {
	labelCSVCmd.Flags().StringVar(&labelCSVPath, "csv", "", "csv file with username,mac rows (required)")
	labelCSVCmd.Flags().BoolVar(&labelCSVDryRun, "dry-run", false, "preview matches without applying labels")
	labelCSVCmd.MarkFlagRequired("csv")
	endpointsCmd.AddCommand(labelCSVCmd)
}

func normalizeMac(mac string) string {
	return strings.ToLower(strings.ReplaceAll(mac, ":", ""))
}
