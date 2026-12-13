package cli

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"uqloadview/internal/rename"
)

func fileDotifyCmd() *cobra.Command {
	var (
		folder string
		folders bool
		dryRun  bool
	)
	cmd := &cobra.Command{
		Use:   "dotify [CODE]",
		Short: "Rename titles: replace _ with .",
		Long: `Renames file titles on Uqload by replacing every underscore with a dot.
With CODE, only that file is updated. Without CODE, all files in --folder are updated.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := loadClient()
			if err != nil {
				return err
			}
			ctx := context.Background()
			w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
			fmt.Fprintln(w, "KIND\tID\tOLD\tNEW")

			if len(args) == 1 {
				ch, err := rename.DotifyFile(ctx, client, args[0], dryRun)
				if err != nil {
					return err
				}
				if ch == nil {
					fmt.Fprintln(os.Stderr, "no underscore in title (nothing to do)")
					return nil
				}
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", ch.Kind, ch.Code, ch.Old, ch.New)
				w.Flush()
				if dryRun {
					fmt.Fprintln(os.Stderr, "dry-run: no changes sent")
				}
				return nil
			}

			changes, err := rename.DotifyFolder(ctx, client, folder, folders, dryRun)
			if err != nil {
				return err
			}
			for _, ch := range changes {
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", ch.Kind, ch.Code, ch.Old, ch.New)
			}
			w.Flush()
			if len(changes) == 0 {
				fmt.Fprintln(os.Stderr, "no titles with _ in this folder")
			} else if dryRun {
				fmt.Fprintf(os.Stderr, "dry-run: %d title(s) would change\n", len(changes))
			} else {
				fmt.Fprintf(os.Stderr, "renamed %d title(s)\n", len(changes))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&folder, "folder", "0", "folder id when dotifying all files here")
	cmd.Flags().BoolVar(&folders, "folders", false, "also rename subfolders in this folder")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print changes without calling the API")
	return cmd
}