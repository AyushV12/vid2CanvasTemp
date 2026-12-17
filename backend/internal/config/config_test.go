package config

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func noEnv(string) (string, bool) { return "", false }

func TestLegacyConfigJSON(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, FileName, `{
		"data_path": "C:\\data",
		"stream_url": "http://s/default",
		"stream_url_ballast": "http://s/ballast",
		"stream_url_s3_rta2": "http://s/rta2",
		"rtsp_url": "rtsp://cam",
		"save_videos": true
	}`)
	cfg, err := LoadFrom(dir, noEnv)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DataPath != `C:\data` || cfg.Port != DefaultPort || cfg.ToolDir != dir || cfg.BuildDir != filepath.Join(dir, "build") {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if !cfg.SaveVideos || cfg.RtspURL != "rtsp://cam" {
		t.Fatalf("unexpected flags: %+v", cfg)
	}
	want := map[string]string{"default": "http://s/default", "ballast": "http://s/ballast", "s3_rta2": "http://s/rta2"}
	if len(cfg.Streams) != len(want) {
		t.Fatalf("streams = %v, want %v", cfg.Streams, want)
	}
	for k, v := range want {
		if cfg.Streams[k] != v {
			t.Fatalf("streams[%q] = %q, want %q", k, cfg.Streams[k], v)
		}
	}
}

func TestStreamsObjectOverridesLegacyField(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, FileName, `{"data_path":"d","stream_url_cal1":"old","streams":{"cal1":"new","extra":"x"}}`)
	cfg, err := LoadFrom(dir, noEnv)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Streams["cal1"] != "new" || cfg.Streams["extra"] != "x" {
		t.Fatalf("streams = %v", cfg.Streams)
	}
}

func TestOverrideOrder(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, FileName, `{"data_path":"from-json","port":9000}`)
	write(t, dir, ".env", "# comment\nDATA_PATH=from-env\nAPP_PORT=9001\nAPP_ENV=\"development\"\n")
	write(t, dir, ".env.local", "APP_PORT=9002\n")
	env := map[string]string{"DATA_PATH": "from-process"}
	cfg, err := LoadFrom(dir, func(k string) (string, bool) { v, ok := env[k]; return v, ok })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DataPath != "from-process" || cfg.Port != 9002 || cfg.AppEnv != "development" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestNoConfigJSONUsesEnv(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ".env", "DATA_PATH=/data\n")
	cfg, err := LoadFrom(dir, noEnv)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DataPath != "/data" {
		t.Fatalf("DataPath = %q", cfg.DataPath)
	}
}

func TestUseBundledTools(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, FileName, `{"data_path":"d"}`)
	cfg, err := LoadFrom(dir, noEnv)
	if err != nil || cfg.UseBundledTools {
		t.Fatalf("default: %+v, %v", cfg, err)
	}
	write(t, dir, FileName, `{"data_path":"d","use_bundled_tools":true}`)
	if cfg, err = LoadFrom(dir, noEnv); err != nil || !cfg.UseBundledTools {
		t.Fatalf("json: %+v, %v", cfg, err)
	}
	write(t, dir, ".env", "USE_BUNDLED_TOOLS=false\n")
	if cfg, err = LoadFrom(dir, noEnv); err != nil || cfg.UseBundledTools {
		t.Fatalf("env: %+v, %v", cfg, err)
	}
}

func TestExtractCSVSample(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, FileName, `{"data_path":"d","extract_csv_sample":"a.mp4"}`)
	cfg, err := LoadFrom(dir, noEnv)
	if err != nil || cfg.ExtractCSVSample != "a.mp4" {
		t.Fatalf("json: %+v, %v", cfg, err)
	}
	write(t, dir, ".env", "EXTRACT_CSV_SAMPLE=b.mp4\n")
	if cfg, err = LoadFrom(dir, noEnv); err != nil || cfg.ExtractCSVSample != "b.mp4" {
		t.Fatalf("env: %+v, %v", cfg, err)
	}
}

func TestErrors(t *testing.T) {
	cases := map[string]map[string]string{
		"missing data path": {FileName: `{"port":8081}`},
		"bad json":          {FileName: `{`},
		"bad port":          {FileName: `{"data_path":"d"}`, ".env": "APP_PORT=abc"},
		"port out of range": {FileName: `{"data_path":"d","port":70000}`},
		"bad env line":      {FileName: `{"data_path":"d"}`, ".env": "NOEQUALS"},
		"bad bundled flag":  {FileName: `{"data_path":"d"}`, ".env": "USE_BUNDLED_TOOLS=maybe"},
	}
	for name, files := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for f, c := range files {
				write(t, dir, f, c)
			}
			if _, err := LoadFrom(dir, noEnv); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
