package cli

import (
	"fmt"
	"os"

	game "github.com/peterpothmann/beecs-ui/internal"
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
	o := game.Options{}

	root := cobra.Command{
		Use:           "beecs-ui",
		Short:         "beecs-ui provides a graphical user interface for the beecs model.",
		Long:          `beecs-ui provides a graphical user interface for the beecs model.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return game.Run(o)
		},
	}

	root.Flags().StringVarP(&o.ParamsFile, "parameters", "p", "", "Parameter file")
	root.Flags().StringVarP(&o.Layout, "layout", "l", "default", "Layout or layout file")
	root.Flags().IntVar(&o.Seed, "seed", 0, "Random seed, 0 draws one")
	root.Flags().IntVar(&o.Speed, "speed", 4, "Speed index, 0 is the slowest")
	root.Flags().StringVar(&o.Screenshot, "screenshot", "", "Save a screenshot to this PNG file and exit")
	root.Flags().IntVar(&o.ShotDays, "shotdays", 0, "Days to simulate before the screenshot")
	root.Flags().StringVar(&o.Tab, "tab", "", "Tab shown at the start, e.g. Parameters")

	root.Flags().SortFlags = false

	return &root
}
