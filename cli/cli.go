// Package cli is the command line of beecs-ui.
package cli

import (
	"fmt"
	"os"

	beecsui "github.com/peterpothmann/beecs-ui/internal"
	"github.com/spf13/cobra"
)

func Run() {
	cobra.MousetrapHelpText = ""
	if err := rootCommand().Execute(); err != nil {
		fmt.Printf("ERROR: %s\n", err.Error())
		fmt.Print("\nRun `beecs-ui -h` for help!\n\n")
		os.Exit(1)
	}
}

// rootCommand sets up the CLI
func rootCommand() *cobra.Command {
	o := beecsui.Options{}

	root := cobra.Command{
		Use:   "beecs-ui",
		Short: "beecs-ui shows a run of the beecs honeybee model in the web browser.",
		Long: `beecs-ui shows a run of the beecs honeybee model in the web browser.

It serves a page on this computer (127.0.0.1) and opens it. Closing the page or Ctrl+C ends beecs-ui.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return beecsui.Run(o)
		},
	}

	root.Flags().StringVarP(&o.ParamsFile, "parameters", "p", "", "Parameter file")
	root.Flags().IntVar(&o.Seed, "seed", 0, "Random seed, 0 draws one")
	root.Flags().IntVar(&o.Days, "days", 0, "Days to simulate before the page opens")
	root.Flags().BoolVar(&o.NoBrowser, "no-browser", false, "Print the address of the page, do not open it")

	root.Flags().SortFlags = false

	return &root
}
