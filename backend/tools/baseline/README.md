# baseline: Phase 0 safety net

`baseline` records how a running backend answers a fixed list of requests, including the DZI files each create step writes. It then compares two recordings. Record once against the current server, then against the refactored one after every phase. Any difference is a FAIL, or a WARN when only image bytes differ and the image size matches.

## Before the first run
1. **Use a scratch data folder.** Point the server's `config.json` `data_path` at a new empty folder, for example `C:\baseline-data`. Never use real storage: the run creates and deletes campaigns, and `/uploadZip` wipes `dzi_output`.
2. **Sample inputs.** Copy short clips (a few seconds each) and their CSVs to `C:\baseline-samples\`. One clip needs the distance overlay for mode 4 (OCR).
3. **Cases.** Copy `cases.example.json` to `cases.json`, then replace every `REPLACE` value with the frame lengths, structure lengths, skipping numbers, offsets and CSV name you'd normally enter in the frontend.

## Run
```powershell
cd backend
go build -o baseline.exe ./tools/baseline

# 1. old server, started with the scratch data_path. The legacy code was
#    removed at the Phase 9 cutover, so build it from the pre-refactor tag:
#      git worktree add C:\vid2canvas-old pre-refactor
#      cd C:\vid2canvas-old\backend; go build -o old.exe .\cmd\main.go
#    then put a config.json with the scratch data_path beside old.exe and run it.
.\baseline.exe run -server http://localhost:8081 -data C:\baseline-data -cases tools\baseline\cases.json -out tools\baseline\results\old

# empty C:\baseline-data, then run it again to prove the recording is repeatable
.\baseline.exe run -server http://localhost:8081 -data C:\baseline-data -cases tools\baseline\cases.json -out tools\baseline\results\old2
.\baseline.exe compare tools\baseline\results\old tools\baseline\results\old2
```
Phase 0 is done when that compare prints only PASS (or WARN on `check-tools`).

After each refactor phase, empty `C:\baseline-data`, start the new server (`go run ./cmd/server` with the same `config.json`), record to `results\new`, and compare `results\old` with `results\new`. Differences listed under "Intentional changes" in `docs/refactor/api-contract.md` are expected.

## What is compared
- For each step: HTTP status, content type, and body. JSON is compared canonically, zips by their sorted entry list, and text with the data path masked as `<DATA>`.
- For each DZI step:
  - the `<dzi>.json` contents
  - every ordinary file's size and checksum, plus pixel size for images
  - file counts for bulk folders: `frames`, `uploaded_videos` and each `*_files` tile level
- `check-tools` is marked informational. It records the ffmpeg, vips and extractCSV versions but never fails the run.
