package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"uqloadview/internal/upload"
)

func uploadCmd() *cobra.Command {
	var (
		remote string
		folder string
		title  string
		tags   string
	)
	cmd := &cobra.Command{
		Use:   "upload [FILE]",
		Short: "Upload a local file or a remote URL to the current UQload account",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := loadClient()
			if err != nil {
				return err
			}
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			if remote != "" {
				res, err := client.UploadByURL(ctx, remote, folder, tags)
				if err != nil {
					return err
				}
				code := ""
				if res != nil {
					code = res.FileCode
				}
				fmt.Println("queued remote upload, filecode", code)
				return nil
			}
			if len(args) != 1 {
				return fmt.Errorf("provide a local FILE or --url")
			}
			path := args[0]
			if title == "" {
				title = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
			}
			fmt.Fprintf(os.Stderr, "uploading %s → folder %s\n", path, folderOrRoot(folder))
			res, err := upload.File(ctx, client, upload.Options{
				Path:  path,
				Title: title,
				FldID: folder,
				Tags:  tags,
			}, func(p upload.Progress) {
				if p.Line == "" {
					return
				}
				fmt.Fprintf(os.Stderr, "\r%s %s ETA %s        ", p.Line, p.Speed, p.ETA)
			})
			fmt.Fprintln(os.Stderr)
			if err != nil {
				return err
			}
			fmt.Printf("uploaded %s (%s)\n", res.FileCode, res.Filename)
			return nil
		},
	}
	cmd.Flags().StringVar(&remote, "url", "", "remote video URL (UQload fetches it)")
	cmd.Flags().StringVar(&folder, "folder", "0", "destination folder id")
	cmd.Flags().StringVar(&title, "title", "", "file title (default: filename)")
	cmd.Flags().StringVar(&tags, "tags", "", "comma-separated tags")
	return cmd
}

func uploadsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "uploads",
		Short: "List remote URL uploads in progress on UQload",
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := loadClient()
			if err != nil {
				return err
			}
			items, err := client.URLUploads(context.Background())
			if err != nil {
				return err
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
			fmt.Fprintln(w, "STATUS\tPROGRESS\tFILECODE\tFOLDER\tURL")
			for _, u := range items {
				fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%s\n", u.Status, u.Progress.Int(), u.FileCode, u.FldID, u.RemoteURL)
			}
			return w.Flush()
		},
	}
}

func folderOrRoot(id string) string {
	if id == "" {
		return "0"
	}
	return id
}
