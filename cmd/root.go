package cmd

import (
	"context"
	"log"
	"os"
	"sync"

	"github.com/coval3nte/go-bd-gravityzone/gz"

	"github.com/spf13/cobra"
)

type Config struct {
	Client    *gz.GravityZone
	CompanyId string
	Format    string
	Verbose   bool
}

const defaultApiUrl = "https://cloudgz.gravityzone.bitdefender.com/api"

var (
	flagApiKey    string
	flagCompanyId string
	flagApiUrl    string
	flagFormat    string
	flagVerbose   bool
)

func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "bitdefender",
		Short:         "Bitdefender GravityZone CLI",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(c *cobra.Command, args []string) error {
			c.SetContext(ctxWithConfig(c, buildConfig()))
			return nil
		},
	}

	root.PersistentFlags().StringVar(&flagApiKey, "api-key", "", "bitdefender api key (required)")
	root.PersistentFlags().StringVar(&flagCompanyId, "company-id", "", "company id (required)")
	root.PersistentFlags().StringVar(&flagApiUrl, "api-url", defaultApiUrl, "api base url")
	root.PersistentFlags().StringVar(&flagFormat, "format", "text", "output format: text|json")
	root.PersistentFlags().BoolVar(&flagVerbose, "verbose", false, "dump json-rpc request/response to stderr")

	root.MarkPersistentFlagRequired("api-key")
	root.MarkPersistentFlagRequired("company-id")

	return root
}

func buildConfig() Config {
	cfg := Config{
		CompanyId: flagCompanyId,
		Format:    flagFormat,
		Verbose:   flagVerbose,
	}
	client := gz.NewGravityZone(flagApiUrl, flagApiKey)
	if flagVerbose {
		client.SetDebug(log.New(os.Stderr, "", 0))
	}
	cfg.Client = client
	return cfg
}

// ConfigFrom extracts the Config built by PersistentPreRunE.
func ConfigFrom(c *cobra.Command) Config {
	v, _ := c.Context().Value(configKey{}).(Config)
	return v
}

type configKey struct{}

func ctxWithConfig(c *cobra.Command, cfg Config) context.Context {
	return context.WithValue(c.Context(), configKey{}, cfg)
}

// Execute builds and runs the root command.
func Execute() error {
	return RootCmd().Execute()
}

var rootOnce sync.Once
var rootCmd *cobra.Command

// RootCmd returns the singleton root command, building it on first call.
// Subcommand packages call this from init() to attach themselves.
func RootCmd() *cobra.Command {
	rootOnce.Do(func() {
		rootCmd = NewRootCmd()
	})
	return rootCmd
}
