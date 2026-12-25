package cli

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/design"
)

func newDesignTextCmd() *cobra.Command {
	var before, after, format, output string
	cmd := &cobra.Command{
		Use:   "text",
		Short: "Compare how much text each screen shows before and after a change",
		Long: "Counts the characters of each <screen>.txt capture (the page's visible text, `body.innerText`) in two directories and " +
			"names the screens that show much more than before. Growth is reported, never refused. It fails when no screen was " +
			"captured in both, since nothing was compared then. Without --before it only counts.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			load, err := design.CompareText(before, after)
			if err != nil && !errors.Is(err, design.ErrNothingCompared) {
				return err
			}
			if werr := writeDesignOutput(cmd, format, output, load); werr != nil {
				return werr
			}
			return err
		},
	}
	cmd.Flags().StringVar(&before, "before", "", "directory of the captures made before the change")
	cmd.Flags().StringVar(&after, "after", "", "directory of the captures made after it")
	cmd.Flags().StringVar(&format, "format", "markdown", "output format: markdown or json")
	cmd.Flags().StringVar(&output, "output", "", "write output to a file instead of stdout")
	_ = cmd.MarkFlagRequired("after")
	return cmd
}
