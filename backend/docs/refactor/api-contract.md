# vid2canvas backend API contract (pre-refactor)

Captured 2026-10-16 from `backend/cmd/main.go`, `backend/controllers/*.go` and the calls in `frontend/src`.
Every refactor phase must keep these paths, methods, fields and response shapes, unless a change is listed under "Intentional changes".

Server: default port 8081 (`config.json` `port`, or `-port`). Errors are plain-text bodies from `http.Error`. The frontend reads them with `response.text()`.

## Campaigns

| Route | Method (frontend) | Request | Success response | Frontend file |
|---|---|---|---|---|
| `/campaigns/getAll` | GET | none | `200` JSON array of `{name, dzis:[{name, dzi_info: DziInfo}]}`; `null` when there are no campaigns. Skips the `debug` and `zipper` folders | App.js |
| `/campaigns/create` | POST multipart | `campaign_name` | `200` JSON string `"Campaign successfully created"` | Home.js |
| `/campaigns/edit` | POST multipart | `campaign_name`, `new_campaign_name` | `200` JSON string `"Campaign successfully created"` (sic) | Home.js |
| `/campaigns/delete` | POST multipart | `campaign_name` | `200` JSON string `"Campaign successfully deleted"` | Home.js |
| `/campaigns/export` | POST, query string | `?campaign_name=` | `200` `application/zip` body | Home.js |
| `/campaigns/import` | POST multipart | file field `file` (zip) | `200` plain text `Uploaded and extracted to <dir> successfully` | Home.js |

## DZIs

| Route | Method (frontend) | Request | Success response | Frontend file |
|---|---|---|---|---|
| `/dzis/create` | POST multipart | See "DZI create fields" below | `200` JSON `DziInfo` | Add.js, Add2.js, BridgePylonScanner.js |
| `/dzis/createFromFolder` | POST multipart | `source_folder`, `campaign_name`, `new_dzi_name`, `row_val`, `col_val`, `dzi_meta_data`, `direction`, `frameSkippingNumber0`, `reverse0`, `debug_mode` | `200` JSON `DziInfo` | Add.js |
| `/dzis/edit` | POST multipart | `campaign_name`, `dzi_name` (old), `new_dzi_name`, `row_val`, `col_val` | `200` JSON string `"Dzi successfully deleted"` (sic) | Campaign.js |
| `/dzis/delete` | POST multipart | `campaign_name`, `dzi_name` | `200` JSON string `"Dzi successfully deleted"` | Campaign.js |
| `/dzis/export` | POST, query string | `?campaign_name=&dzi_name=` | `200` `application/zip` | Campaign.js |
| `/dzis/import` | POST multipart | `campaign_name`, file field `file` | `200` text `Uploaded and extracted to <dir> successfully` (header says `application/json`) | Campaign.js |
| `/dzis/exportCsv` | GET | `?campaign_name=&dzi_name=&csv_name=` | `200` `text/csv` file | Campaign.js |

### DZI create fields
- `campaign_name`, `new_dzi_name`, `row_val`, `col_val` are required unless `debug_mode=true`. With debug mode, campaign and DZI are both named `debug` and row/col are 0.
- `dzi_meta_data` is an int 0–4 (the mode). `direction` is 0 (DOWN_TO_UP) or 1 (LEFT_TO_RIGHT).
- Indexed fields, where N = 0, 1, 2…:
  - `videoN` (file)
  - `csvN` (file), for modes 0 and 3
  - `lengthN` (frame length), for every mode except 2
  - `fullStructureLengthN`, for mode 1
  - `frameSkippingNumberN`, for mode 2
  - `offsetN`, for mode 3
  - `reverseN` (bool)
- When there are several videos, a single `length0` or `reverse0` is expanded to all of them.
- Mode 4 runs extractCSV (OCR) on the saved videos to produce the CSVs.

### DziInfo (JSON, also stored as `<data_path>/<campaign>/<dzi>/<dzi>.json`)
`dzi_image`, `folder_name`, `dzi_meta_data`, `direction`, `is_reverse`, `pixel_by_unit_ratio`, `height`, `width`, `row_val`, `col_val`, `csv_names`, `full_structure_lengths`, `frame_lengths`, `offset_values`, `single_frame_info:[{frame_height, frame_width}]`

## Zip, tools, health, static

| Route | Method | Request | Response | Frontend file |
|---|---|---|---|---|
| `/uploadZip` | POST multipart | file field `zipFile` (`<name>.zip` holding `<name>.json`) | `200` JSON `DziInfo`. Legacy: **deletes all of `<data_path>/dzi_output` first**. New server (Phase 8): replaces only `dzi_output/<name>` | Add.js, Add2.js |
| `/downloadZip` | GET | `?name=` | `200` `application/zip` of `<data_path>/dzi_output/<name>` | Campaign.js |
| `/check-tools` | GET | none | `200` JSON map tool → `"✅ Available:…"` / `"❌ Failed:…"` for ffmpeg, ffprobe, vips, vipsheader, extractCSV. Legacy: always checked the bundled copies. New server (Phase 10): checks the copies it runs (see `use_bundled_tools`) | Add.js, Add2.js |
| `/check-extractCSV` | GET | none | `200` JSON string. Legacy: runs extractCSV on a **hardcoded** `C:\Users\tusha\Downloads\csvExtractVid\video1.mp4`. New server (Phase 8): runs it on `?path=`, or on `extract_csv_sample` from config; with neither it answers a JSON string saying it skipped | App.js |
| `/health` | any | none | `200` `{"status":"ok"}` | — |
| `/dzi_output/…` | GET | path | Static files from `<data_path>` (despite the name). The viewer loads `/dzi_output/<campaign>/<dzi>/<dzi>.dzi` | Annotation.js |
| `/` | GET | path | Static React build from `./build` (relative to the working directory) | — |

## Streaming (`/dzis/testStream`, `/dzis/testStream/hls/`)

Called from BridgePylonScanner.js. The legacy server reloaded `config.json` on every request; the new server reads it once at startup.

| Query | Behaviour |
|---|---|
| `type=dtg3` | Starts ffmpeg: RTSP (`rtsp_url`) → HLS in `./build/static/tempHls/`. Returns `{"hlsUrl":"http://<host>/static/tempHls/output.m3u8"}` |
| `type=s3` (+ optional `key`=ballast/outland/cal1/cal2/1/2/3/4, `derived=true`) | Proxies the upstream video URL chosen from the config stream fields |
| `type=hls` on `/dzis/testStream/hls/` (+ `derived=true&rtaStreamKey=1..4`) | Proxies the HLS playlist (`application/vnd.apple.mpegurl`, no-cache). Other paths under `/hls/` proxy segments |
| `type=hlsStop` | Legacy: no handler, answers 400 `Missing HLS resource`. New server (Phase 7): stops the DTG3 ffmpeg, removes its HLS files and answers 200 `"DTG3 stream stopped"` |

The streaming responses set `Access-Control-Allow-Origin: *`. No other route sets CORS headers.

## Notes for the refactor
- The `dzi_output` folder appears in `/campaigns/getAll` as a campaign, because the legacy listing only skips `debug` and `zipper`. The refactor keeps this.
- With `INSTALLER_MODE = false` (the current setting), the legacy DZI code runs `vips` from PATH rather than the bundled `libvips\vips.exe`. Phase 5 must keep the same tool lookup.
- `save_videos: true` in config **deletes** `uploaded_videos` before each create. The name is misleading, but the behaviour is kept.
- The frontend only uses GET and POST. Method-restricted routes must accept exactly the methods in the tables above.
- Error bodies are plain text, and several frontend screens display them. Legacy routes keep `http.Error` text.
- `/campaigns/edit` and `/dzis/edit` return wrong success strings. Keep them byte-for-byte until the frontend is updated.
- HLS segment requests (`/dzis/testStream/hls/<file>`) carry no query string, so they are always resolved against the plain `hls` playlist URL, even when the playlist came from an RTA stream (`derived=true`). This only works if the RTA playlists sit beside the plain one or use absolute segment URLs. The refactor keeps the behaviour.
- Since Phase 5, every ffmpeg, ffprobe, vips, vipsheader and extractCSV call in the DZI build goes through `internal/media`, with the same arguments as before (the live-stream ffmpeg moves in Phase 7). The new server will pick bundled tools with `use_bundled_tools` in config.json (or `USE_BUNDLED_TOOLS`), default false, which matches `INSTALLER_MODE = false`. extractCSV always comes from the bundled `CSVdist` folder.

## Intentional changes (filled in as phases land)
- **Names are validated** (Phase 2, takes effect as routes move over). Campaign, DZI and CSV names that are empty, `.` or `..`, or that contain `/` or `\` are rejected. Before this, `campaign_name=../x` reached folders outside data_path.
- **Upload name order is stable** (Phase 2). Video and CSV names are returned in field-index order (`video0`, `video1`…). The legacy server built `csv_names`, and the video names used by mode 4, in random map order. With several files this can reorder `csv_names` in `<dzi>.json`, or pair a CSV with the wrong video. Expect the baseline's multi-video case to differ between two runs of the old server for this reason.
- **Timing data that used to hang now fails** (Phase 4, applies to the old and new server). With a CSV whose first time isn't 0 and whose second and third rows share a time, the legacy interpolation looped forever and the request never returned. It now reports the data as erroneous, the same as other bad timing data.
- **An empty CSV is an error instead of a panic** (Phase 4). The legacy parser crashed the request on a 0-byte CSV.
- **DZI create checks the whole request before writing anything** (Phase 6). A bad field no longer leaves uploaded videos and CSVs behind in a half-made DZI folder. Requests the old pipeline crashed on part-way through now get a 400 that says what is missing: no `reverseN`, fewer CSVs, frame lengths, full structure lengths or offsets than videos, or no videos at all. A `direction` other than 0 or 1 gets 400 `Invalid value for direction`; before, it failed with a 500 after extracting every frame.
- **A partial last frame that rounds to 0 pixels is skipped** (Phase 6). The old code dropped the whole video at that point, so the build failed with 500 `Error merging video frames : failed to join final videos : exit status 1`, or with several videos gave the wrong image. This happens for ordinary input: a frame length that divides the distance exactly (for example `length0=4.9` on a 10 units/second CSV) leaves a floating-point remainder of about 1e-15.
- **A CSV with only a header row** now fails with 500 `Error extracting frames: no timing data for video N`. Before, it crashed the request.
- **Editing a DZI onto a name that is taken changes nothing** (Phase 6). The response is the same 500 `Failed to edit main dzi folder`, but before it the old server had already rewritten the JSON and renamed the files inside the folder, leaving the DZI half renamed.
- **Unsafe DZI names are refused** (Phase 6, part of the name validation above). `/dzis/delete` with `dzi_name=..` used to delete the whole campaign, and `/dzis/exportCsv` with a `csv_name` such as `../../x` could download any file. Edit and delete now answer 500 `Failed to parse names`, export and import 400 `Failed to parse names`, and exportCsv 404 `CSV file not found: <name>`.
- **Stream settings are read at startup** (Phase 7). The legacy server reread `config.json` on every stream request. A change to the stream URLs or `rtsp_url` now needs a restart.
- **One DTG3 stream at a time** (Phase 7). A new `type=dtg3` request stops the running ffmpeg and clears the old HLS files before starting. The legacy server started another ffmpeg on every request, all writing the same files, and a playlist left over from an earlier run could be reported ready at once. The stream is also stopped and its files removed when the server shuts down, and when ffmpeg exits early the 502 comes straight away instead of after 15 seconds.
- **`type=hlsStop` stops the DTG3 stream** (Phase 7). See the streaming table above.
- **The DTG3 ffmpeg follows `use_bundled_tools`** (Phase 7). The legacy code always ran `ffmpeg` from PATH, which is still the default.
- **Exports and downloads without a name answer 400** (Phase 8). `/campaigns/export` with no `campaign_name` now answers 400 `Missing campaign_name`, `/dzis/export` with either name missing 400 `Missing campaign_name or dzi_name`, and `/downloadZip` with no `name` 400 `Missing name`. The legacy routes cleared the `zipper` folder and answered an empty 200; the new ones leave `zipper` alone.
- **`/uploadZip` replaces only its own DZI** (Phase 8). The legacy route deleted every DZI in `<data_path>/dzi_output` before unpacking. Now only `dzi_output/<name>` is replaced. A zip name that is not a safe name (for example `.zip`) answers 400 `Invalid zip file name`.
- **`/check-extractCSV` no longer uses a hardcoded video** (Phase 8). See the zip and tools table above. The frontend only logs the answer, so the skipped message changes nothing on screen.
- **Every error answers the request** (Phase 8). The legacy `/downloadZip` returned with no response when it could not clear the `zipper` folder or had no name, which the browser saw as an empty 200.
- **The React build is found beside `config.json`** (Phase 9). With no `build_dir` set, the server serves `build\` from the folder holding `config.json` (the exe's folder in an install) instead of from the working directory, so a shortcut that starts the exe elsewhere still finds the frontend. During development the two are the same folder.
- **Bundled tools are a config setting** (Phase 9). The `INSTALLER_MODE` constant is gone; installs set `"use_bundled_tools": true` in `config.json`.
- **`/check-tools` checks the tools the server runs** (Phase 10). With `use_bundled_tools` off it now reports ffmpeg, ffprobe, vips and vipsheader from PATH, which is what DZI builds use, instead of the bundled copies. Installs with `use_bundled_tools` on see no change. The frontend only logs the answer.
- **DZI mode 4 is refused off Windows** (Phase 10). On Linux (including the Docker image) a mode 4 create answers 400 `DZI mode 4 (CSV from the video overlay) is not available: extractCSV has no linux build` before anything is written. Windows is unchanged.
