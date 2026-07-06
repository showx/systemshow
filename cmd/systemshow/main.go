package main

import (
	"fmt"
	"os"
	"time"

	"github.com/showx/systemshow/internal/analyzer"
	"github.com/showx/systemshow/internal/collector"
	"github.com/showx/systemshow/internal/display"
	"github.com/showx/systemshow/internal/manager"
	"github.com/showx/systemshow/internal/model"
	"github.com/showx/systemshow/internal/ui"
	"github.com/spf13/cobra"
)

var (
	flagName       string
	flagBootOnly   bool
	flagCanEnable  bool
	flagActiveOnly bool
	flagFailedOnly bool
	flagFormat     string
	flagWatch      bool
	flagEvery      time.Duration
)

func main() {
	root := &cobra.Command{
		Use:   "systemshow",
		Short: "Systemd service viewer and manager (systemctl-like)",
		Long: `systemshow lists systemd services, shows boot-enabled units,
and highlights services that can be enabled. Default mode is an interactive TUI.`,
		RunE: runTUI,
	}

	root.PersistentFlags().StringVar(&flagName, "name", "", "filter by unit name substring")
	root.PersistentFlags().BoolVar(&flagBootOnly, "enabled", false, "show only boot-enabled services")
	root.PersistentFlags().BoolVar(&flagCanEnable, "can-enable", false, "show only services that can be enabled")
	root.PersistentFlags().BoolVar(&flagActiveOnly, "active", false, "show only active (running) services")
	root.PersistentFlags().BoolVar(&flagFailedOnly, "failed", false, "show only failed services")

	root.AddCommand(
		listCmd(),
		statsCmd(),
		enableCmd(),
		disableCmd(),
	)

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func filter() collector.Filter {
	return collector.Filter{
		Name:       flagName,
		BootOnly:   flagBootOnly,
		CanEnable:  flagCanEnable,
		ActiveOnly: flagActiveOnly,
		FailedOnly: flagFailedOnly,
	}
}

func runTUI(cmd *cobra.Command, args []string) error {
	snap, err := collector.Collect(collector.Filter{})
	if err != nil {
		return err
	}
	return ui.Run(ui.Options{
		Filter:      filter(),
		Refresh:     3 * time.Second,
		InitialSnap: snap,
	})
}

func listCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List systemd services",
		RunE: func(cmd *cobra.Command, args []string) error {
			format := display.Format(flagFormat)
			if flagWatch {
				return watchLoop(func(snap *model.Snapshot) error {
					return display.PrintServices(os.Stdout, snap.Services, format)
				})
			}
			snap, err := collector.Collect(filter())
			if err != nil {
				return err
			}
			return display.PrintServices(os.Stdout, snap.Services, format)
		},
	}
	cmd.Flags().StringVarP(&flagFormat, "format", "f", "table", "output format: table, json")
	cmd.Flags().BoolVarP(&flagWatch, "watch", "w", false, "refresh periodically")
	cmd.Flags().DurationVar(&flagEvery, "every", 3*time.Second, "refresh interval with --watch")
	return cmd
}

func statsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stats",
		Short: "Show service statistics summary",
		RunE: func(cmd *cobra.Command, args []string) error {
			format := display.Format(flagFormat)
			if flagWatch {
				return watchLoop(func(snap *model.Snapshot) error {
					stats := analyzer.Compute(snap)
					fmt.Println("---", snap.CollectedAt.Format(time.RFC3339), "---")
					return display.PrintStats(os.Stdout, stats, format)
				})
			}
			snap, err := collector.Collect(collector.Filter{})
			if err != nil {
				return err
			}
			return display.PrintStats(os.Stdout, analyzer.Compute(snap), format)
		},
	}
	cmd.Flags().StringVarP(&flagFormat, "format", "f", "table", "output format: table, json")
	cmd.Flags().BoolVarP(&flagWatch, "watch", "w", false, "refresh periodically")
	cmd.Flags().DurationVar(&flagEvery, "every", 3*time.Second, "refresh interval with --watch")
	return cmd
}

func enableCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "enable [unit]",
		Short: "Enable a service at boot (systemctl enable)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			detail, err := manager.Enable(args[0])
			if err != nil {
				return err
			}
			display.FormatEnableResult(os.Stdout, args[0], "enabled", detail)
			return nil
		},
	}
}

func disableCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "disable [unit]",
		Short: "Disable a service at boot (systemctl disable)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			detail, err := manager.Disable(args[0])
			if err != nil {
				return err
			}
			display.FormatEnableResult(os.Stdout, args[0], "disabled", detail)
			return nil
		},
	}
}

func watchLoop(render func(*model.Snapshot) error) error {
	if flagEvery <= 0 {
		flagEvery = 3 * time.Second
	}
	for {
		snap, err := collector.Collect(filter())
		if err != nil {
			return err
		}
		if err := render(snap); err != nil {
			return err
		}
		time.Sleep(flagEvery)
		fmt.Print("\033[H\033[2J")
	}
}
