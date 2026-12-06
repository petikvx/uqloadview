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

	"uqloadview/internal/api"
	"uqloadview/internal/upload"
)

func uploadCmd() *cobra.Command {
	var (
		remote string
		folder string
		title  string
		tags   string
		noWait bool
	)
	cmd := &cobra.Command{
		Use:   "upload [FILE|GLOB]...",
		Short: "Upload local files, a folder, a glob, or a remote URL",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := loadClient()
			if err != nil {
				return err
			}
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			if remote != "" {
				if len(args) > 0 {
					return fmt.Errorf("do not mix --url with local files")
				}
				res, err := client.UploadByURL(ctx, remote, folder, tags)
				if err != nil {
					return err
				}
				code := ""
				if res != nil {
					code = res.FileCode
				}
				fmt.Println("queued remote upload, filecode", code)
				if noWait {
					return nil
				}
				err = upload.WaitRemote(ctx, client, code, remote, func(p upload.RemoteProgress) {
					if p.Line == "" {
						return
					}
					fmt.Fprintf(os.Stderr, "\r%s        ", p.Line)
				})
				fmt.Fprintln(os.Stderr)
				if err != nil {
					return err
				}
				fmt.Println("remote upload done")
				return nil
			}
			if len(args) == 0 {
				return fmt.Errorf("provide a local FILE, GLOB, folder, or --url")
			}
			var files []string
			for _, a := range args {
				got, err := upload.Expand(a)
				if err != nil {
					return err
				}
				files = append(files, got...)
			}
			if len(files) == 0 {
				return fmt.Errorf("no files to upload")
			}
			var failed int
			for i, path := range files {
				if upload.IsRemoteURL(path) {
					return fmt.Errorf("use --url for remote uploads")
				}
				fileTitle := title
				if fileTitle == "" || len(files) > 1 {
					fileTitle = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
				}
				fmt.Fprintf(os.Stderr, "uploading %d/%d %s → folder %s\n", i+1, len(files), path, folderOrRoot(folder))
				res, err := upload.File(ctx, client, upload.Options{
					Path:  path,
					Title: fileTitle,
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
					fmt.Fprintf(os.Stderr, "error: %v\n", err)
					failed++
					if ctx.Err() != nil {
						break
					}
					continue
				}
				fmt.Printf("uploaded %s (%s)\n", res.FileCode, res.Filename)
			}
			if failed > 0 {
				return fmt.Errorf("%d of %d uploads failed", failed, len(files))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&remote, "url", "", "remote video URL (UQload fetches it)")
	cmd.Flags().StringVar(&folder, "folder", "0", "destination folder id")
	cmd.Flags().StringVar(&title, "title", "", "file title (single file only; default: filename)")
	cmd.Flags().StringVar(&tags, "tags", "", "comma-separated tags")
	cmd.Flags().BoolVar(&noWait, "no-wait", false, "with --url, return after queueing (do not poll)")
	return cmd
}

func uploadsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "uploads",
		Short: "List remote URL uploads in progress on UQload",
		RunE:  runUploadsList,
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "retry",
		Short: "Restart all failed remote URL uploads",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runURLAction(api.URLActions{RestartErrors: true})
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "clear-errors",
		Short: "Drop failed remote URL uploads from UQload's queue",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runURLAction(api.URLActions{DeleteErrors: true})
		},
	})
	return cmd
}

func runUploadsList(cmd *cobra.Command, args []string) error {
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
}

func runURLAction(a api.URLActions) error {
	_, client, err := loadClient()
	if err != nil {
		return err
	}
	if err := client.URLUploadActions(context.Background(), a); err != nil {
		return err
	}
	fmt.Println("ok")
	return nil
}

func folderOrRoot(id string) string {
	if id == "" {
		return "0"
	}
	return id
}
