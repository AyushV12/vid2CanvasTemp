# Vid2Canvas browser tests

[master.json](master.json) is the editable test catalog. It describes the React screens mounted by App, the embedded scanner, accessible controls, handler behavior, Go routes, test inputs and ordered workflows. Source anchors refer to the application files in this checkout. The default suite checks the DZI Campaigns page. The workflow suite also builds the actual Go server and calls its endpoints.

## Run

Use Node.js 20 or later. From the repository root:

```sh
npm ci --prefix frontend
cd playwright
npm ci
npx playwright install chromium
npm run generate
npm test
```

| Command (in this folder) | Coverage |
| --- | --- |
| `npm test` | Empty, populated and selected campaign states with controlled API responses |
| `npm run test:workflows` | Campaign draft and create/rename/delete, stream start/stop, recording and HLS playlist requests |
| `npm run test:media` | DTG3 start/playlist/stop and DZI creation with real native media processing |
| `npm run test:all` | All three suites |
| `npm run test:ui` / `npm run report` | Interactive runner / HTML report with traces and screenshots on failure |

For a single workflow, use its generated ID, for example `npm run test:workflows -- --grep "playback/test4/4"`. The runner starts the frontend on port 4173. Set `PW_PORT` to use another free port. To use an installed Chrome or Edge, set `PW_BROWSER_CHANNEL` to `chrome` or `msedge`.

The workflow and media suites need Go 1.22 or later. Each worker builds the backend, starts it on a fresh port with a temporary campaign directory, and supplies a six-second local test video. Browser API requests go to that worker. Chromium supplies a synthetic camera. The media suite also needs FFmpeg, ffprobe, vips and vipsheader on PATH, or `PW_MEDIA_TOOL_DIR` pointing to the Windows bundle containing `ffmpeg/` and `libvips/`.

## What a pass means

- Static checks assert the headings, actual table contents and enabled or disabled actions for each selection state.
- The campaign lifecycle submits the real forms, checks the corresponding API responses and verifies the renamed campaign after reloading.
- Scanner cases exercise the default source and all four mapped test streams, using representative counts of 1, 2 and 4. Each RTA option uses its two fixed panes. Start checks the expected API request and video playback. Stop checks that the video sources are released. Recording checks the count and nonempty MP4 downloads for a single camera and four feeds.
- HLS cases request the base playlist and four derived playlists through the Go proxy. The DTG3 test starts FFmpeg with a local video input and requests the returned playlist before stopping it. The mosaic endpoint passes when it returns a successful response with the DZI path consumed by the frontend. These acceptance criteria require no reference image.

## Maintain the catalog

Edit `master.json` and run `npm run validate`. It checks source anchors, referenced controls and functions, fixture selections and stream variants. `npm run generate` writes searchable JSON files to `generated/`, including `definitions.json`, `elements.json`, `functions.json`, `endpoints.json`, `workflows.json`, `testData.json` and `testCases.json`. The test runner compiles the same master on each run.

Add a stream count or a supported variant in `data.streams` to generate another case. A workflow lists its functions in execution order. Browser actions and assertions live in [workflows.spec.js](tests/workflows.spec.js), API-only media checks in [media.spec.js](tests/media.spec.js). A workflow marked `catalog` documents a path for future automation and generates no passing test. The two unresolved stream menu options are listed under `gaps`.

The local video and byte-range playlist in `fixtures/` can be regenerated together in that directory with:

```sh
ffmpeg -f lavfi -i testsrc2=size=128x96:rate=12 -t 6 -an -c:v libx264 -pix_fmt yuv420p -g 24 -sc_threshold 0 -f hls -hls_time 2 -hls_list_size 0 -hls_segment_type fmp4 -hls_flags single_file -hls_segment_filename pattern.mp4 pattern.m3u8
```
