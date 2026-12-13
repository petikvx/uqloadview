# UQLoad View

CLI and terminal UI (Bubble Tea) to manage **your own** [Uqload](https://uqload.vc) account via the [official API](https://uqload.vc/?op=api_reference).

No license file is included: this is published as-is, with no license grant.

## Features

| Area | What it does |
| --- | --- |
| **Account** | Summary, storage, premium status; optional stats (`account --stats N`). |
| **Files & folders** | List, browse (TUI), search by title, create/rename/move/delete. |
| **Upload** | Local file, glob, folder, or remote `https://` URL (API or TUI queue). |
| **Download** | Resolves HLS from the public player page (packed JS → `master.m3u8`), then **yt-dlp** + **ffmpeg** mux (`-f bv*+ba/b`). Not the promo clip from `/file/direct_link` (yt-dlp does not extract uqload pages by itself). |
| **Download inputs** | File code, `https://uqload.vc/CODE.html`, or direct `master.m3u8` URL. **API key optional** when HLS is on the player page. |
| **Output files** | `~/Downloads/uqload/Title.mp4` — title from Uqload, **no file code** in the filename. |
| **Subtitles** | If the page exposes `{CODE}_fre.vtt`, it is fetched **in parallel** with the video and saved as `Title_fre.vtt` beside the `.mp4` (VLC sidecar naming). |
| **Resume** | yt-dlp `--continue`; local index `~/.local/share/uqloadview/downloads.json` and TUI `[DL]` marker for completed downloads. |
| **Rename `_` → `.`** | Bulk or single-file titles on Uqload (`file dotify`, TUI `E`). |
| **Queue (TUI)** | Background downloads and uploads (one active download and one upload at a time). |
| **Clipboard** | Copy page URL, file code, or HLS URL (`wl-copy`, `xclip`, or `xsel`). |

## Install

Debian / Ubuntu (amd64 or arm64), from the [GitHub release](https://github.com/petikvx/uqloadview/releases/latest):

```bash
sudo apt install ./uqloadview_1.0.1_amd64.deb
# or
sudo apt install ./uqloadview_1.0.1_arm64.deb
```

Install **[yt-dlp](https://github.com/yt-dlp/yt-dlp)** and **ffmpeg** for downloads. Then run `uqloadview` or `uqloadview version`.

## Build

Requires Go 1.22+.

```bash
./compile
# or
go build -o uqloadview ./cmd/uqloadview
```

## Config

API key (required for account/file/upload operations; **not** required for public-page downloads):

- environment: `UQLOAD_API_KEY`
- or `uqloadview config set-key`
- stored in `~/.config/uqloadview/config.json` (mode `0600`)

Optional env: `UQLOAD_BASE_URL`, `UQLOAD_DOWNLOAD_DIR`, `UQLOAD_YTDLP`.

| Setting | Default |
| --- | --- |
| Download directory | `~/Downloads/uqload` |
| Download index | `~/.local/share/uqloadview/downloads.json` |

Show current config: `uqloadview config`.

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
| `d` | Queue download (choose video/audio; runs in background) |
| `u` | Upload: path, glob (`*.mkv`), folder, or `https://` URL |
| `D` | Transfer queue (`x` cancels selected job) |
| `c` | Create folder |
| `e` | Rename file or folder |
| `E` | Replace `_` with `.` in titles (current file on detail, or all files in folder from list) |
| `m` | Move file: `m` to pick, navigate, `m` again to drop |
| `s` | Cycle sort (date / name / length) |
| `y` / `Y` | Copy page URL / file code |
| `ctrl+y` | Copy HLS `master.m3u8` URL |
| `/` | Search by title |
| `x` | Delete file or empty folder (confirm) |
| `r` | Refresh |
| `n` / `p` | Next / previous search page |
| Esc | Back / cancel move |
| `q` | Quit |

## CLI

### Account

```bash
./uqloadview account
./uqloadview account --stats 7
```

### Files and folders

```bash
./uqloadview files --page 1 --title "foo" --folder FOLDER_ID
./uqloadview file info FILECODE
./uqloadview file rename FILECODE "New title"
./uqloadview file edit FILECODE --title "New title" --folder FOLDER_ID
./uqloadview file move FILECODE FOLDER_ID
./uqloadview file delete FILECODE --yes
./uqloadview folders --id 0
./uqloadview folder create "Season 1" --parent 0
./uqloadview folder rename ID "New name"
./uqloadview folder delete ID --yes
```

### Rename: underscores to dots

Sets Uqload **titles** by replacing every `_` with `.` (e.g. `Show_S01E01` → `Show.S01E01`).

```bash
./uqloadview file dotify FILECODE              # one file
./uqloadview file dotify --folder 16           # all files in folder
./uqloadview file dotify --folder 16 --folders # include subfolder names
./uqloadview file dotify --folder 16 --dry-run   # preview only
```

### Download (stream + optional French subtitles)

```bash
./uqloadview download FILECODE
./uqloadview download https://uqload.vc/FILECODE.html
./uqloadview download 'https://strm….uqload.vc/.../master.m3u8'

./uqloadview download FILECODE -F
./uqloadview download FILECODE --video 3026 --audio audio0-Français
./uqloadview download FILECODE -o /path/to/dir
./uqloadview download FILECODE --stdout | mpv -
```

Produces `Title.mp4` and, when available, `Title_fre.vtt` in the output directory.

### Upload

```bash
./uqloadview upload ./film.mkv --folder 0 --title "The Beast"
./uqloadview upload ~/Videos/*.mkv --folder 16
./uqloadview upload ~/Videos --folder 16
./uqloadview upload --url "https://example.com/film.mp4" --folder 16
./uqloadview uploads
./uqloadview uploads retry
./uqloadview uploads clear-errors
```