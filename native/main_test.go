package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const exampleWeather = `{"current":{"time":"2026-12-06T19:00","temperature_2m":1,"apparent_temperature":-2,"weather_code":45},"daily":{"time":["2026-12-06","2026-12-07"],"temperature_2m_min":[1,null],"temperature_2m_max":[4,6],"weather_code":[45,61],"precipitation_probability_max":[0,90],"sunrise":["2026-12-06T08:20","2026-12-07T08:21"],"sunset":["2026-12-06T16:01","2026-12-07T16:01"]}}`

func TestWeatherCacheAndFrame(t *testing.T) {
	online := true
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !online {
			w.WriteHeader(503)
			return
		}
		fmt.Fprint(w, exampleWeather)
	}))
	defer server.Close()
	dir := t.TempDir()
	s := sources{client: server.Client(), weather: server.URL, skin: server.URL}
	loc, _ := time.LoadLocation("Europe/Berlin")
	f, fresh := s.weatherFor(context.Background(), dir, loc, true)
	if !fresh || f == nil {
		t.Fatal("missing initial weather")
	}
	online = false
	f, fresh = s.weatherFor(context.Background(), dir, loc, true)
	if fresh || f == nil || f.Current.Time != "2026-12-06T19:00" {
		t.Fatal("failed request lost cache")
	}
	th, err := s.skinFor(context.Background(), dir, false)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 6, 19, 5, 0, 0, loc)
	a, err := render(now, th, f, false)
	if err != nil {
		t.Fatal(err)
	}
	b, err := render(now.Add(time.Minute), th, f, false)
	if err != nil {
		t.Fatal(err)
	}
	if a.Bounds().Dx() != 1072 || a.Bounds().Dy() != 1448 {
		t.Fatal(a.Bounds())
	}
	changes := 0
	for i, v := range a.Pix {
		if v%17 != 0 {
			t.Fatal("unexpected gray level")
		}
		if v != b.Pix[i] {
			x, y := i%width, i/width
			if x > 680 || y < 485 || y > 745 {
				t.Fatal("unexpected minute change", x, y)
			}
			changes++
		}
	}
	if changes == 0 {
		t.Fatal("clock did not advance on cached data")
	}
	if _, err = render(now.AddDate(0, 0, 1), th, nil, false); err != nil {
		t.Fatal(err)
	}
	if _, err = parseForecast([]byte(strings.Replace(exampleWeather, `"sunset":[`, `"absent":[`, 1)), loc); err == nil {
		t.Fatal("accepted incomplete forecast")
	}
}

func TestThemeFallbackAndETag(t *testing.T) {
	mode := "healthy"
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if mode == "unchanged" {
			if r.Header.Get("If-None-Match") != `"v1"` {
				t.Error("missing ETag")
			}
			w.WriteHeader(304)
			return
		}
		if mode == "broken" {
			fmt.Fprint(w, `{}`)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		w.Write(bundledTheme)
	}))
	defer svc.Close()
	s := sources{client: svc.Client(), skin: svc.URL}
	dir := t.TempDir()
	for _, m := range []string{"healthy", "unchanged", "broken"} {
		mode = m
		t1, err := s.skinFor(context.Background(), dir, true)
		if err != nil || t1.header == nil {
			t.Fatal(m, err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "theme.json"), []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	t1, err := s.skinFor(context.Background(), dir, false)
	if err != nil || t1.header == nil {
		t.Fatal("missing bundled fallback")
	}
}

func TestNativePNGAndExitGesture(t *testing.T) {
	var stream [32]byte
	binary.LittleEndian.PutUint16(stream[24:], 1)
	binary.LittleEndian.PutUint16(stream[26:], 330)
	binary.LittleEndian.PutUint32(stream[28:], 1)
	if !touched(bytes.NewReader(stream[:])) || touched(bytes.NewReader(stream[:16])) {
		t.Fatal("touch decode")
	}
	theme, err := parseTheme(bundledTheme)
	if err != nil {
		t.Fatal(err)
	}
	frame, err := render(time.Date(2026, 3, 29, 1, 59, 0, 0, time.UTC), theme, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, frame); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()
	if raw[24] != 8 || raw[25] != 0 {
		t.Fatal("eips expects 8-bit grayscale PNG")
	}
}
