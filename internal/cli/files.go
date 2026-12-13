package cli

import (
	"context"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"uqloadview/internal/api"
)

func filesCmd() *cobra.Command {
	var (
		folder string
		title  string
		page   int
		per    int
	)
	cmd := &cobra.Command{
		Use:   "files",
		Short: "List files",
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := loadClient()
			if err != nil {
				return err
			}
			res, err := client.FileList(context.Background(), api.FileListParams{
				FldID:   folder,
				Title:   title,
				Page:    page,
				PerPage: per,
			})
			if err != nil {
				return err
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
			fmt.Fprintln(w, "CODE\tTITLE\tLENGTH\tVIEWS\tUPLOADED\tFOLDER")
			for _, f := range res.Files {
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n",
					f.FileCode, f.Title, api.FormatDuration(f.Length.String()),
					f.Views, f.Uploaded, f.FldID)
			}
			w.Flush()
			fmt.Printf("\n%d results, page %d/%d\n", res.ResultsTotal.Int(), pageOr(page), max(res.Pages.Int(), 1))
			return nil
		},
	}
	cmd.Flags().StringVar(&folder, "folder", "", "folder id")
	cmd.Flags().StringVar(&title, "title", "", "filter by title")
	cmd.Flags().IntVar(&page, "page", 1, "page number")
	cmd.Flags().IntVar(&per, "per-page", 50, "results per page")
	return cmd
}

func fileCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "file",
		Short: "File operations",
	}
	cmd.AddCommand(fileInfoCmd(), fileEditCmd(), fileRenameCmd(), fileDotifyCmd(), fileMoveCmd(), fileDeleteCmd())
	return cmd
}

func fileInfoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "info CODE",
		Short: "Show file details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := loadClient()
			if err != nil {
				return err
			}
			infos, err := client.FileInfo(context.Background(), args[0])
			if err != nil {
				return err
			}
			if len(infos) == 0 {
				return fmt.Errorf("no file returned")
			}
			f := infos[0]
			fmt.Printf("code:      %s\n", f.FileCode)
			fmt.Printf("title:     %s\n", f.FileTitle)
			fmt.Printf("created:   %s\n", f.FileCreated)
			fmt.Printf("length:    %s\n", api.FormatDuration(f.FileLength.String()))
			fmt.Printf("views:     %s (full %s)\n", f.FileViews, f.FileViewsFull)
			fmt.Printf("public:    %s\n", f.FilePublic)
			fmt.Printf("adult:     %s\n", f.FileAdult)
			fmt.Printf("folder:    %s\n", f.FileFldID)
			fmt.Printf("category:  %s\n", f.CatID)
			fmt.Printf("tags:      %s\n", f.Tags)
			fmt.Printf("can play:  %d\n", f.CanPlay.Int())
			fmt.Printf("last dl:   %s\n", f.FileLastDownload)
			fmt.Printf("page:      %s\n", f.PageURL())
			return nil
		},
	}
}

func fileEditCmd() *cobra.Command {
	p := api.FileEditParams{}
	cmd := &cobra.Command{
		Use:   "edit CODE",
		Short: "Edit file metadata",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := loadClient()
			if err != nil {
				return err
			}
			return client.FileEdit(context.Background(), args[0], p)
		},
	}
	cmd.Flags().StringVar(&p.Title, "title", "", "file title")
	cmd.Flags().StringVar(&p.Descr, "descr", "", "description")
	cmd.Flags().StringVar(&p.CatID, "cat", "", "category id")
	cmd.Flags().StringVar(&p.FldID, "folder", "", "folder id")
	cmd.Flags().StringVar(&p.Public, "public", "", "1 public, 0 private")
	cmd.Flags().StringVar(&p.Adult, "adult", "", "1 adult, 0 safe")
	cmd.Flags().StringVar(&p.Tags, "tags", "", "comma-separated tags")
	return cmd
}

func fileRenameCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rename CODE TITLE",
		Short: "Rename a file (sets the UQload title)",
		Args:  cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := loadClient()
			if err != nil {
				return err
			}
			title := strings.Join(args[1:], " ")
			if err := client.FileEdit(context.Background(), args[0], api.FileEditParams{Title: title}); err != nil {
				return err
			}
			fmt.Printf("renamed %s -> %s\n", args[0], title)
			return nil
		},
	}
}

func fileMoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "move CODE FOLDER_ID",
		Short: "Move a file into a folder (0 = root)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := loadClient()
			if err != nil {
				return err
			}
			if err := client.FileEdit(context.Background(), args[0], api.FileEditParams{FldID: args[1]}); err != nil {
				return err
			}
			fmt.Printf("moved %s -> folder %s\n", args[0], args[1])
			return nil
		},
	}
}

func fileDeleteCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete CODE",
		Short: "Delete a file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !yes {
				return fmt.Errorf("refusing to delete without --yes")
			}
			_, client, err := loadClient()
			if err != nil {
				return err
			}
			if err := client.FileDelete(context.Background(), args[0]); err != nil {
				return err
			}
			fmt.Println("deleted", args[0])
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "confirm deletion")
	return cmd
}

func foldersCmd() *cobra.Command {
	var fld string
	var files bool
	cmd := &cobra.Command{
		Use:   "folders",
		Short: "List folders (and files with --files)",
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := loadClient()
			if err != nil {
				return err
			}
			res, err := client.FolderList(context.Background(), fld, files)
			if err != nil {
				return err
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
			fmt.Fprintln(w, "TYPE\tID\tNAME/TITLE\tCODE")
			for _, d := range res.Folders {
				fmt.Fprintf(w, "folder\t%s\t%s\t%s\n", d.FldID, d.Name, d.Code)
			}
			for _, f := range res.Files {
				fmt.Fprintf(w, "file\t%s\t%s\t%s\n", f.FldID, f.Title, f.FileCode)
			}
			w.Flush()
			return nil
		},
	}
	cmd.Flags().StringVar(&fld, "id", "0", "parent folder id")
	cmd.Flags().BoolVar(&files, "files", true, "include files in this folder")
	return cmd
}

func folderCmd() *cobra.Command {
	create := &cobra.Command{
		Use:   "create NAME",
		Short: "Create a folder",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			parent, _ := cmd.Flags().GetString("parent")
			descr, _ := cmd.Flags().GetString("descr")
			_, client, err := loadClient()
			if err != nil {
				return err
			}
			res, err := client.FolderCreate(context.Background(), args[0], parent, descr)
			if err != nil {
				return err
			}
			fmt.Println("created folder id", res.FldID)
			return nil
		},
	}
	create.Flags().String("parent", "0", "parent folder id")
	create.Flags().String("descr", "", "description")

	rename := &cobra.Command{
		Use:   "rename ID NAME",
		Short: "Rename a folder",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := loadClient()
			if err != nil {
				return err
			}
			return client.FolderEdit(context.Background(), args[0], args[1], "", "")
		},
	}

	del := &cobra.Command{
		Use:   "delete ID",
		Short: "Delete an empty folder",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			yes, _ := cmd.Flags().GetBool("yes")
			if !yes {
				return fmt.Errorf("refusing to delete without --yes")
			}
			_, client, err := loadClient()
			if err != nil {
				return err
			}
			if err := client.FolderDelete(context.Background(), args[0]); err != nil {
				return err
			}
			fmt.Println("deleted folder", args[0])
			return nil
		},
	}
	del.Flags().Bool("yes", false, "confirm deletion")

	cmd := &cobra.Command{
		Use:   "folder",
		Short: "Folder operations",
	}
	cmd.AddCommand(create, rename, del)
	return cmd
}

func pageOr(p int) int {
	if p < 1 {
		return 1
	}
	return p
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
