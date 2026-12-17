// Package config loads server settings.
//
// Settings come from three places, later ones winning:
//  1. config.json in the config directory (the exe's directory, or the working
//     directory when there is no config.json beside the exe). This keeps the
//     Windows installer layout working unchanged.
//  2. .env, then .env.local, in the same directory.
//  3. Process environment variables.
package config

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	DefaultPort = 8081
	FileName    = "config.json"
)

type Config struct {
	AppEnv   string
	Port     int
	DataPath string
	ToolDir  string // folder holding ffmpeg/, libvips/ and CSVdist/
	// UseBundledTools runs ffmpeg and vips from ToolDir instead of PATH.
	// extractCSV always comes from ToolDir.
	UseBundledTools bool
	BuildDir        string // React build served at /; default <Dir>/build
	SaveVideos      bool
	RtspURL         string
	// ExtractCSVSample is the video /check-extractCSV runs extractCSV on
	// when the request has no ?path=.
	ExtractCSVSample string
	// Streams maps a stream key to its URL. Keys come from the legacy
	// stream_url_* fields: "stream_url" becomes "default" and
	// "stream_url_ballast" becomes "ballast". A "streams" object in
	// config.json adds to or overrides them.
	Streams map[string]string
	// Dir is the folder config.json was read from.
	Dir string
}

// fileConfig is the shape of config.json. The legacy fields keep their old
// names so existing installs need no change.
type fileConfig struct {
	AppEnv     string            `json:"app_env"`
	Port       int               `json:"port"`
	DataPath   string            `json:"data_path"`
	ToolDir    string            `json:"tool_dir"`
	UseBundled bool              `json:"use_bundled_tools"`
	BuildDir   string            `json:"build_dir"`
	SaveVideos bool              `json:"save_videos"`
	RtspURL    string            `json:"rtsp_url"`
	CSVSample  string            `json:"extract_csv_sample"`
	Streams    map[string]string `json:"streams"`

	StreamURL        string `json:"stream_url"`
	StreamURLHls     string `json:"stream_url_hls"`
	StreamURLHlsRta  string `json:"stream_url_hls_rta"`
	StreamURLBallast string `json:"stream_url_ballast"`
	StreamURLOutland string `json:"stream_url_outland"`
	StreamURLCal1    string `json:"stream_url_cal1"`
	StreamURLCal2    string `json:"stream_url_cal2"`
	StreamURLHlsRta1 string `json:"stream_url_hls_rta1"`
	StreamURLHlsRta2 string `json:"stream_url_hls_rta2"`
	StreamURLHlsRta3 string `json:"stream_url_hls_rta3"`
	StreamURLHlsRta4 string `json:"stream_url_hls_rta4"`
	StreamURLS3Rta1  string `json:"stream_url_s3_rta1"`
	StreamURLS3Rta2  string `json:"stream_url_s3_rta2"`
	StreamURLS3Rta3  string `json:"stream_url_s3_rta3"`
	StreamURLS3Rta4  string `json:"stream_url_s3_rta4"`
}

func (f fileConfig) legacyStreams() map[string]string {
	return map[string]string{
		"default":  f.StreamURL,
		"hls":      f.StreamURLHls,
		"hls_rta":  f.StreamURLHlsRta,
		"ballast":  f.StreamURLBallast,
		"outland":  f.StreamURLOutland,
		"cal1":     f.StreamURLCal1,
		"cal2":     f.StreamURLCal2,
		"hls_rta1": f.StreamURLHlsRta1,
		"hls_rta2": f.StreamURLHlsRta2,
		"hls_rta3": f.StreamURLHlsRta3,
		"hls_rta4": f.StreamURLHlsRta4,
		"s3_rta1":  f.StreamURLS3Rta1,
		"s3_rta2":  f.StreamURLS3Rta2,
		"s3_rta3":  f.StreamURLS3Rta3,
		"s3_rta4":  f.StreamURLS3Rta4,
	}
}

// Load finds the config directory and loads settings from it.
func Load() (Config, error) {
	dir, err := findDir()
	if err != nil {
		return Config{}, err
	}
	return LoadFrom(dir, os.LookupEnv)
}

// LoadFrom loads settings from dir, using lookupEnv for environment overrides.
func LoadFrom(dir string, lookupEnv func(string) (string, bool)) (Config, error) {
	var fc fileConfig
	raw, err := os.ReadFile(filepath.Join(dir, FileName))
	switch {
	case err == nil:
		if err := json.Unmarshal(raw, &fc); err != nil {
			return Config{}, fmt.Errorf("parse %s: %w", FileName, err)
		}
	case errors.Is(err, os.ErrNotExist):
		// .env or the environment may supply everything.
	default:
		return Config{}, fmt.Errorf("read %s: %w", FileName, err)
	}

	cfg := Config{
		AppEnv:           fc.AppEnv,
		Port:             fc.Port,
		DataPath:         fc.DataPath,
		ToolDir:          fc.ToolDir,
		UseBundledTools:  fc.UseBundled,
		BuildDir:         fc.BuildDir,
		SaveVideos:       fc.SaveVideos,
		RtspURL:          fc.RtspURL,
		ExtractCSVSample: fc.CSVSample,
		Streams:          map[string]string{},
		Dir:              dir,
	}
	for key, url := range fc.legacyStreams() {
		if url != "" {
			cfg.Streams[key] = url
		}
	}
	for key, url := range fc.Streams {
		cfg.Streams[key] = url
	}

	env := map[string]string{}
	for _, name := range []string{".env", ".env.local"} {
		values, err := readDotEnv(filepath.Join(dir, name))
		if err != nil {
			return Config{}, err
		}
		for k, v := range values {
			env[k] = v
		}
	}
	get := func(key string) (string, bool) {
		if v, ok := lookupEnv(key); ok {
			return v, true
		}
		v, ok := env[key]
		return v, ok
	}
	if err := cfg.applyEnv(get); err != nil {
		return Config{}, err
	}

	cfg.setDefaults()
	return cfg, cfg.validate()
}

func (c *Config) applyEnv(get func(string) (string, bool)) error {
	if v, ok := get("APP_ENV"); ok {
		c.AppEnv = v
	}
	if v, ok := get("APP_PORT"); ok {
		port, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("APP_PORT %q is not a number", v)
		}
		c.Port = port
	}
	if v, ok := get("DATA_PATH"); ok {
		c.DataPath = v
	}
	if v, ok := get("TOOL_DIR"); ok {
		c.ToolDir = v
	}
	if v, ok := get("BUILD_DIR"); ok {
		c.BuildDir = v
	}
	if v, ok := get("RTSP_URL"); ok {
		c.RtspURL = v
	}
	if v, ok := get("EXTRACT_CSV_SAMPLE"); ok {
		c.ExtractCSVSample = v
	}
	if v, ok := get("USE_BUNDLED_TOOLS"); ok {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return fmt.Errorf("USE_BUNDLED_TOOLS %q is not true or false", v)
		}
		c.UseBundledTools = b
	}
	if v, ok := get("SAVE_VIDEOS"); ok {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return fmt.Errorf("SAVE_VIDEOS %q is not true or false", v)
		}
		c.SaveVideos = b
	}
	return nil
}

func (c *Config) setDefaults() {
	if c.AppEnv == "" {
		c.AppEnv = "production"
	}
	if c.Port == 0 {
		c.Port = DefaultPort
	}
	if c.ToolDir == "" {
		c.ToolDir = c.Dir
	}
	if c.BuildDir == "" {
		// Beside config.json, like the tools, so an installed exe finds its
		// frontend whatever folder it was started from.
		c.BuildDir = filepath.Join(c.Dir, "build")
	}
}

func (c Config) validate() error {
	if c.DataPath == "" {
		return errors.New("data_path is required (config.json data_path or DATA_PATH)")
	}
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("port %d is out of range", c.Port)
	}
	return nil
}

// findDir returns the exe's directory when it holds config.json, otherwise
// the working directory (go run and air build into a temp folder).
func findDir() (string, error) {
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		if _, err := os.Stat(filepath.Join(dir, FileName)); err == nil {
			return dir, nil
		}
	}
	return os.Getwd()
}

// readDotEnv parses KEY=VALUE lines. Blank lines and # comments are skipped,
// and surrounding quotes are removed. A missing file is not an error.
func readDotEnv(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	values := map[string]string{}
	scanner := bufio.NewScanner(f)
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		text = strings.TrimPrefix(text, "export ")
		key, value, ok := strings.Cut(text, "=")
		if !ok {
			return nil, fmt.Errorf("%s:%d: expected KEY=VALUE", path, line)
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		values[strings.TrimSpace(key)] = value
	}
	return values, scanner.Err()
}
