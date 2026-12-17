# vid2canvas backend

Go server for the vid2canvas frontend. It turns inspection videos into Deep Zoom (DZI) images, stores them in campaigns on disk, and proxies the live and recorded video streams. It also serves the React build and the DZI tiles.

Go 1.22 or later. The standard library only, no other modules.

## Run for development

1. Copy `config.example.json` to `config.json` and set `data_path` to an empty folder (see [Configuration](#configuration)).
2. Put ffmpeg, ffprobe, vips and vipsheader on your PATH, or set `use_bundled_tools` (see [Tools](#tools)).
3. Start the server:

```powershell
cd backend
go run ./cmd/server            # http://localhost:8081
go run ./cmd/server -port 9000 # another port
```

### Hot reload with air

[air](https://github.com/air-verse/air) rebuilds and restarts the server when a `.go` file changes. `.air.toml` is already set up.

```powershell
go install github.com/air-verse/air@latest   # once; puts air in %USERPROFILE%\go\bin
cd backend
air
```

air builds into `tmp\`, so the server reads `config.json` (and `.env`) from the folder you start it in.

The frontend dev server (`npm start` in `frontend\`) calls this server on port 8081.

## Configuration

Settings are read in this order, later ones winning:

1. `config.json` beside the exe. When there is none (as with `go run` and air), the working directory's `config.json`.
2. `.env`, then `.env.local`, in the same folder. See `.env.example`.
3. Process environment variables.

| config.json | Environment | Default | Meaning |
|---|---|---|---|
| `data_path` | `DATA_PATH` | required | Folder holding campaigns, `dzi_output`, `zipper` and `debug` |
| `port` | `APP_PORT` | `8081` | HTTP port |
| `app_env` | `APP_ENV` | `production` | `development` turns on debug logging |
| `tool_dir` | `TOOL_DIR` | the config folder | Folder holding `ffmpeg\`, `libvips\` and `CSVdist\` |
| `use_bundled_tools` | `USE_BUNDLED_TOOLS` | `false` | Run ffmpeg and vips from `tool_dir` instead of PATH |
| `build_dir` | `BUILD_DIR` | `build` beside config.json | React build served at `/` |
| `save_videos` | `SAVE_VIDEOS` | `false` | When true, clears `uploaded_videos` before each DZI build (the old behaviour of this flag) |
| `rtsp_url` | `RTSP_URL` | none | DTG3 camera for `/dzis/testStream?type=dtg3` |
| `extract_csv_sample` | `EXTRACT_CSV_SAMPLE` | none | Video `/check-extractCSV` runs extractCSV on when the request has no `?path=` |
| `stream_url`, `stream_url_ballast`, `stream_url_outland`, `stream_url_cal1`, `stream_url_cal2`, `stream_url_s3_rta1`…`4`, `stream_url_hls`, `stream_url_hls_rta`, `stream_url_hls_rta1`…`4` | none | none | Stream sources, unchanged from older installs |
| `streams` | none | none | Optional map of stream name to URL (`default`, `ballast`, `hls`, `hls_rta2`, …) that adds to or overrides the `stream_url_*` fields |

Settings are read once at startup, so restart the server after changing them.

## Tools

| Tool | Used for | Bundled location under `tool_dir` |
|---|---|---|
| ffmpeg, ffprobe | Frame extraction, video length, DTG3 live stream | `ffmpeg\ffmpeg.exe`, `ffmpeg\ffprobe.exe` |
| vips, vipsheader | Stitching and DZI tiles | `libvips\vips.exe`, `libvips\vipsheader.exe` |
| extractCSV | Reads the distance overlay for DZI mode 4 | `CSVdist\dist\extractCSV\extractCSV` (always bundled) |

`GET /check-tools` shows whether each tool the server uses runs, with its version.

## Build

```powershell
cd backend
go build -o vid2canvas.exe ./cmd/server
```

For Linux: `$env:GOOS="linux"; go build -o vid2canvas ./cmd/server`. Off Windows, DZI mode 4 answers 400, because extractCSV has no Linux build yet.

### Installer layout

The installed exe finds everything beside itself, whichever folder it is started from:

```
<install folder>\
  vid2canvas.exe
  config.json        "use_bundled_tools": true, plus data_path and the stream URLs
  build\             frontend\build after npm run build
  ffmpeg\            ffmpeg.exe, ffprobe.exe
  libvips\           vips.exe, vipsheader.exe and its DLLs
  CSVdist\dist\extractCSV\
```

`use_bundled_tools` replaces the old `INSTALLER_MODE` constant in `dzi.go`, so the same build works for installs and development.

### Docker (optional)

```powershell
cd backend
docker compose up --build                                  # API on :8081, data in the dzi-data volume
$env:FRONTEND_BUILD="..\frontend\build"; docker compose up --build   # also serve the frontend
```

The image (`Dockerfile`) runs on Ubuntu 24.04 with ffmpeg and vips from apt. Settings come from environment variables; mount a `config.json` at `/app/config.json` for the stream URLs (see `docker-compose.yml`). DZI mode 4 answers 400 there, because extractCSV only has a Windows build.

## Tests

```powershell
go test ./...
```

- `internal/handlers` checks every route against `internal/handlers/testdata/*.golden`. These files were recorded from the old server before it was removed, so they pin the responses, tool commands and files the frontend was built against. After an intentional behaviour change, rewrite them with `go test ./internal/handlers -update`, check the diff, and list the change in `docs/refactor/api-contract.md`.
- `internal/media` runs a real ffmpeg smoke test when ffmpeg is on PATH.
- `tools/baseline` compares two running servers end to end with real tools. See its README.

## Layout

```
cmd/server/          main: config, wiring, graceful shutdown
internal/
  config/            config.json, .env and environment
  router/            routes, React build at /, data_path at /dzi_output/
  middleware/        request logging, panic recovery
  handlers/          parse requests, write responses in the shapes the frontend expects
  services/          campaigns, DZI build/edit/import/export, zips, streams
  repositories/      storage interfaces; filesystem/ implements them on data_path
  workspace/         folder names and paths under data_path, name validation
  media/             ffmpeg, vips and extractCSV adapters
  timing/            CSV parsing and frame timing math
  api/               error types and response writers
  models/            DziInfo and related types
docs/refactor/       API contract and the list of intentional behaviour changes
tools/baseline/      end-to-end comparison tool
```

Errors from services are `api.AppError` values that carry their HTTP status. Existing routes answer in their original formats (`api.WriteLegacyJSON`, `api.WriteLegacyError`); new routes should use the `{data, error}` envelope (`api.WriteJSON`, `api.WriteAppError`).
