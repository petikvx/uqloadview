# UQLoad View

CLI and terminal UI (Bubble Tea) to manage **your own** [Uqload](https://uqload.vc) account via the [official API](https://uqload.vc/?op=api_reference).

yt-dlp does **not** extract `uqload.vc` player pages. Downloads read the packed player on `/{code}.html`, take the `master.m3u8` (not the Premium promo clip from `/file/direct_link`), then stream it with yt-dlp (`-f bv*+ba/b`). ffmpeg is needed to mux video+audio.

No license file is included: this is published as-is, with no license grant.

## Install

Debian / Ubuntu (amd64 or arm64), from the [GitHub release](https://github.com/petikvx/uqloadview/releases/latest):

```bash
sudo apt install ./uqloadview_1.0.0_amd64.deb
# or
sudo apt install ./uqloadview_1.0.0_arm64.deb
```

`yt-dlp` and `ffmpeg` are recommended (downloads and muxing). Then `uqloadview` or `uqloadview version`.

## Build

Requires Go 1.22+. For downloads/uploads you also want [yt-dlp](https://github.com/yt-dlp/yt-dlp) and ffmpeg on your `PATH`.

```bash
./compile
# or
go build -o uqloadview ./cmd/uqloadview
```

## Config

API key (never commit it):

- environment: `UQLOAD_API_KEY`
- or `uqloadview config set-key`
- stored in `~/.config/uqloadview/config.json` (mode `0600`)

Optional env: `UQLOAD_BASE_URL`, `UQLOAD_DOWNLOAD_DIR`, `UQLOAD_YTDLP`.

Default download directory: `~/Downloads/uqload`. Local download index: `~/.local/share/uqloadview/downloads.json` (resume / `[DL]` marker). Clipboard copy needs `wl-copy`, `xclip` or `xsel`.

## TUI

```bash
./uqloadview
# or
./uqloadview tui
```

| Key | Action |
| --- | --- |
| `j` / `k` | Move |
| Enter | Open folder or file |
| `d` | Queue a download (pick video then audio; runs in background) |
| `u` | Upload: path, glob (`*.mkv`), folder, or `https://` URL (current folder) |
| `D` | Transfer queue (1 download + 1 upload at once; `x` cancels the selected job) |
| `c` | Create folder here |
| `e` | Rename file or folder |
| `m` | Move file: `m` to pick, navigate, `m` again to drop |
| `s` | Cycle sort (date / name / length) |
| `y` / `Y` | Copy page URL / file code (`ctrl+y` HLS) |
| `/` | Search by title |
| `x` | Delete file or empty folder (confirm) |
| `r` | Refresh |
| `n` / `p` | Next/prev search page |
| Esc | Back / cancel move |
| `q` | Quit |

## CLI

```bash
./uqloadview account
./uqloadview account --stats 7
./uqloadview files --page 1 --title "foo"
./uqloadview file info FILECODE
./uqloadview file rename FILECODE "New title"
./uqloadview file edit FILECODE --title "New title"
./uqloadview file move FILECODE FOLDER_ID
./uqloadview file delete FILECODE --yes
./uqloadview folders --id 0
./uqloadview folder create "Season 1" --parent 0
./uqloadview folder rename ID "New name"
./uqloadview folder delete ID --yes
./uqloadview download FILECODE
./uqloadview download FILECODE -F
./uqloadview download FILECODE --video 3026 --audio audio0-Français
./uqloadview download FILECODE --stdout | mpv -
./uqloadview upload ./film.mkv --folder 0 --title "The Beast"
./uqloadview upload ~/Videos/*.mkv --folder 16
./uqloadview upload ~/Videos --folder 16
./uqloadview upload --url "https://example.com/film.mp4" --folder 16
./uqloadview uploads
./uqloadview uploads retry
./uqloadview uploads clear-errors
```
