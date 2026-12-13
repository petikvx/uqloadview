package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"uqloadview/internal/download"
)

func downloadCmd() *cobra.Command {
	var (
		stdout      bool
		outDir      string
		link        string
		quality     string
		listFormats bool
		videoID     string
		audioID     string
		format      string
	)
	cmd := &cobra.Command{
		Use:   "download CODE_OR_URL",
		Short: "Download HLS stream with yt-dlp (player page or master.m3u8)",
		Long: `Resolves the stream from the uqload player page (packed JS → master.m3u8), then
runs yt-dlp. No API key is required when the page exposes HLS. Requires yt-dlp and ffmpeg.

Examples:
  uqloadview download q6iqxdd256jz
  uqloadview download https://uqload.vc/q6iqxdd256jz.html
  uqloadview download --url 'https://strm….uqload.vc/.../master.m3u8' q6iqxdd256jz`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig()
			if err != nil {
				return err
			}
			client := optionalClient(cfg)

			ref, err := download.ParseFileRef(args[0])
			if err != nil {
				return err
			}
			code := ref.Code

			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			page := link
			title := ""
			if page == "" {
				if ref.MediaURL != "" {
					page = ref.MediaURL
				} else {
					page, title, err = download.MediaForFile(ctx, client, code, quality, true)
					if err != nil {
						return err
					}
				}
			}

			referer := ref.Referer()
			if link != "" && code != "" {
				referer = download.RefererFor(code)
			}

			if listFormats {
				fs, err := download.ListFormats(ctx, cfg.YTDLPPath, page, referer)
				if err != nil {
					return err
				}
				v, a := download.SplitFormats(fs)
				w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
				fmt.Fprintln(w, "KIND\tID\tLABEL")
				for _, f := range v {
					fmt.Fprintf(w, "video\t%s\t%s\n", f.ID, f.Label())
				}
				for _, f := range a {
					fmt.Fprintf(w, "audio\t%s\t%s\n", f.ID, f.Label())
				}
				return w.Flush()
			}

			if format == "" {
				format = download.FormatSpec(videoID, audioID)
			}

			dir := outDir
			if dir == "" {
				dir = cfg.DownloadDir
			}
			fmt.Fprintf(os.Stderr, "yt-dlp -f %s\n%s\n", format, page)
			return download.Run(ctx, download.Options{
				YTDLPPath: cfg.YTDLPPath,
				OutputDir: dir,
				Stdout:    stdout,
				URL:       page,
				Referer:   referer,
				Title:     title,
				FileCode:  code,
				Format:    format,
				Continue:  true,
			}, func(p download.Progress) {
				if p.Line == "" || p.Done {
					return
				}
				fmt.Fprintln(os.Stderr, p.Line)
			})
		},
	}
	cmd.Flags().BoolVar(&stdout, "stdout", false, "stream bytes to stdout (pipe to mpv -)")
	cmd.Flags().StringVarP(&outDir, "dir", "o", "", "output directory")
	cmd.Flags().StringVar(&link, "url", "", "override media URL (HLS master.m3u8)")
	cmd.Flags().StringVarP(&quality, "quality", "q", "", "player quality: n, h, l, o (default h if present)")
	cmd.Flags().BoolVarP(&listFormats, "list-formats", "F", false, "list video/audio formats and exit")
	cmd.Flags().StringVar(&videoID, "video", "", "yt-dlp video format id")
	cmd.Flags().StringVar(&audioID, "audio", "", "yt-dlp audio format id")
	cmd.Flags().StringVar(&format, "format", "", "raw yt-dlp -f string (overrides --video/--audio)")
	return cmd
}