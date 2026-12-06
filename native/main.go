// Hafenhotel renders one PW3 frame. The launcher owns the display, alarm and suspend cycle.
package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
	_ "time/tzdata"
)

//go:embed assets/source.txt
var forecastURL string

const themeURL = "https://thorbenwoelk.github.io/hafenhotel/native/theme.json"

//go:embed assets/isrgrootx1.pem
var rootPEM []byte

//go:embed assets/theme.json
var bundledTheme []byte

type theme struct {
	Version              int
	Title                string
	Art                  []byte
	Days, Months, Quotes []string
	Codes                map[int]string
	header               image.Image
}

func parseTheme(raw []byte) (*theme, error) {
	var t theme
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, err
	}
	if t.Version != 1 || t.Title == "" || len(t.Days) != 7 || len(t.Months) != 12 || len(t.Quotes) == 0 || len(t.Codes) == 0 {
		return nil, errors.New("incomplete theme")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(t.Art))
	if err != nil || cfg.Width != 1056 || cfg.Height != 228 {
		return nil, errors.New("invalid header image")
	}
	t.header, err = png.Decode(bytes.NewReader(t.Art))
	if err != nil {
		return nil, err
	}
	return &t, nil
}

type forecast struct {
	Current struct {
		Time  string
		Temp  *float64 `json:"temperature_2m"`
		Feels *float64 `json:"apparent_temperature"`
		Code  *int     `json:"weather_code"`
	}
	Daily struct {
		Time, Sunrise, Sunset []string
		High                  []*float64 `json:"temperature_2m_max"`
		Low                   []*float64 `json:"temperature_2m_min"`
		Rain                  []*float64 `json:"precipitation_probability_max"`
		Code                  []*int     `json:"weather_code"`
	}
}

func parseForecast(raw []byte, loc *time.Location) (*forecast, error) {
	var f forecast
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, err
	}
	if _, err := time.ParseInLocation("2006-01-02T15:04", f.Current.Time, loc); err != nil {
		return nil, err
	}
	d := f.Daily
	n := len(d.Time)
	if n == 0 || len(d.High) != n || len(d.Low) != n || len(d.Rain) != n || len(d.Code) != n || len(d.Sunrise) != n || len(d.Sunset) != n {
		return nil, errors.New("incomplete daily forecast")
	}
	return &f, nil
}

// Replace only complete files; retain the previous forecast/frame on failure.
func replace(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".hafenhotel-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), path)
}

type sources struct {
	client        *http.Client
	weather, skin string
}

func liveSources() sources {
	// Old Kindle trust stores may predate the provider's root. Keep full TLS verification.
	roots, err := x509.SystemCertPool()
	if err != nil || roots == nil {
		roots = x509.NewCertPool()
	}
	roots.AppendCertsFromPEM(rootPEM)
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	return sources{&http.Client{Transport: tr, Timeout: 12 * time.Second}, forecastURL, themeURL}
}

func (s sources) get(ctx context.Context, url, etag string, limit int64) (data []byte, newTag string, err error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, "", err
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	res, err := s.client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer res.Body.Close()
	if etag != "" && res.StatusCode == http.StatusNotModified {
		return nil, etag, nil
	}
	if res.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("HTTP %s", res.Status)
	}
	data, err = io.ReadAll(io.LimitReader(res.Body, limit+1))
	if int64(len(data)) > limit {
		return nil, "", errors.New("response too large")
	}
	return data, res.Header.Get("ETag"), err
}

func (s sources) skinFor(ctx context.Context, dir string, online bool) (*theme, error) {
	path := filepath.Join(dir, "theme.json")
	// Keep the validator and the corresponding response together across interrupted writes.
	var stored struct {
		ETag string
		Data json.RawMessage
	}
	raw, _ := os.ReadFile(path)
	var t *theme
	if json.Unmarshal(raw, &stored) == nil {
		t, _ = parseTheme(stored.Data)
	}
	if t == nil {
		var err error
		t, err = parseTheme(bundledTheme)
		if err != nil {
			return nil, err
		}
		stored.ETag = ""
	}
	if !online {
		return t, nil
	}
	raw, etag, err := s.get(ctx, s.skin, stored.ETag, 1024*1024)
	if err == nil && raw == nil {
		return t, nil
	}
	if err == nil {
		var fresh *theme
		fresh, err = parseTheme(raw)
		if err == nil {
			stored.ETag, stored.Data = etag, raw
			data, _ := json.Marshal(stored)
			if err = replace(path, data); err != nil {
				fmt.Fprintln(os.Stderr, "theme cache:", err)
			}
			return fresh, nil
		}
	}
	fmt.Fprintln(os.Stderr, "using saved artwork:", err)
	return t, nil
}

func (s sources) weatherFor(ctx context.Context, dir string, loc *time.Location, online bool) (*forecast, bool) {
	path := filepath.Join(dir, "weather.json")
	if online {
		raw, _, err := s.get(ctx, s.weather, "", 64*1024)
		if err == nil {
			var f *forecast
			f, err = parseForecast(raw, loc)
			if err == nil {
				if err = replace(path, raw); err != nil {
					fmt.Fprintln(os.Stderr, "weather cache:", err)
				}
				return f, true
			}
		}
		fmt.Fprintln(os.Stderr, "using saved weather:", err)
	}
	raw, _ := os.ReadFile(path)
	f, _ := parseForecast(raw, loc)
	return f, false
}

func run() error {
	dir := flag.String("state", ".", "cache directory")
	out := flag.String("output", "frame.png", "output PNG path")
	offline := flag.Bool("offline", false, "render from cache without network requests")
	budget := flag.Duration("budget", 22*time.Second, "total network time allowed for this refresh")
	flag.Parse()
	if err := os.MkdirAll(*dir, 0700); err != nil {
		return err
	}
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), *budget)
	defer cancel()
	var s sources
	if !*offline {
		s = liveSources()
	}
	f, fresh := s.weatherFor(ctx, *dir, loc, !*offline)
	t, err := s.skinFor(ctx, *dir, !*offline && fresh)
	if err != nil {
		return err
	}
	img, err := render(time.Now().In(loc), t, f, fresh)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	if err = encoder.Encode(&buf, img); err != nil {
		return err
	}
	return replace(*out, buf.Bytes())
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "exit-tap" {
		if exitTap() {
			return
		}
		os.Exit(1)
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
