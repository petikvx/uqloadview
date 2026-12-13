package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"uqloadview/internal/api"
	"uqloadview/internal/config"
	"uqloadview/internal/tui"
	"uqloadview/internal/version"
)

func Execute() error {
	root := &cobra.Command{
		Use:           "uqloadview",
		Short:         "Manage UQload files from the terminal",
		Version:       version.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runTUI()
		},
	}
	root.SetVersionTemplate("{{.Version}}\n")
	root.AddCommand(
		tuiCmd(),
		configCmd(),
		accountCmd(),
		filesCmd(),
		fileCmd(),
		foldersCmd(),
		folderCmd(),
		downloadCmd(),
		uploadCmd(),
		uploadsCmd(),
		versionCmd(),
	)
	return root.Execute()
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println(version.Version)
		},
	}
}

func tuiCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "Open the interactive terminal UI",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runTUI()
		},
	}
}

func runTUI() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	return tui.Run(cfg)
}

func loadConfig() (*config.Config, error) {
	return config.Load()
}

func loadClient() (*config.Config, *api.Client, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, nil, err
	}
	if err := cfg.RequireKey(); err != nil {
		return nil, nil, err
	}
	return cfg, api.New(cfg.BaseURL, cfg.APIKey), nil
}

func optionalClient(cfg *config.Config) *api.Client {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil
	}
	return api.New(cfg.BaseURL, cfg.APIKey)
}

func configCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Show or update local configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			p, _ := config.Path()
			fmt.Printf("file:          %s\n", p)
			fmt.Printf("base_url:      %s\n", cfg.BaseURL)
			fmt.Printf("download_dir:  %s\n", cfg.DownloadDir)
			fmt.Printf("ytdlp_path:    %s\n", cfg.YTDLPPath)
			if cfg.APIKey == "" {
				fmt.Println("api_key:       (not set)")
			} else {
				fmt.Printf("api_key:       %s****\n", mask(cfg.APIKey))
			}
			return nil
		},
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "set-key [KEY]",
		Short: "Save the UQload API key (omit KEY to read from stdin)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			var key string
			if len(args) == 1 {
				key = args[0]
			} else {
				fmt.Fprint(os.Stderr, "API key: ")
				_, err := fmt.Scanln(&key)
				if err != nil {
					return err
				}
			}
			if key == "" {
				return fmt.Errorf("empty key")
			}
			cfg.APIKey = key
			if err := cfg.Save(); err != nil {
				return err
			}
			p, _ := config.Path()
			fmt.Println("saved", p)
			return nil
		},
	})
	return cmd
}

func accountCmd() *cobra.Command {
	var last int
	cmd := &cobra.Command{
		Use:   "account",
		Short: "Show account summary",
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := loadClient()
			if err != nil {
				return err
			}
			ctx := context.Background()
			info, err := client.AccountInfo(ctx)
			if err != nil {
				return err
			}
			prem := "no"
			if info.Premium.Int() != 0 {
				prem = "yes, expires " + info.PremiumExpire
			}
			fmt.Printf("login:     %s\n", info.Login)
			fmt.Printf("email:     %s\n", info.Email)
			fmt.Printf("premium:   %s\n", prem)
			fmt.Printf("files:     %s\n", info.FilesTotal)
			fmt.Printf("storage:   %s used / %s left\n",
				api.FormatBytes(info.StorageUsed.Int64()),
				api.FormatBytes(info.StorageLeft.Int64()))
			fmt.Printf("balance:   %s\n", info.Balance)
			if last > 0 {
				stats, err := client.AccountStats(ctx, last)
				if err != nil {
					return err
				}
				fmt.Println("\nday          views  downloads  profit")
				for _, s := range stats {
					fmt.Printf("%-12s %-6s %-10s %s\n", s.Day, s.Views, s.Downloads, s.ProfitTotal)
				}
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&last, "stats", 0, "also print stats for last N days")
	return cmd
}

func mask(k string) string {
	if len(k) <= 4 {
		return ""
	}
	return k[:4]
}
