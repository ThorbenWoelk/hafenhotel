package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const width, height = 1072, 1448

var ink = image.NewUniform(color.Gray{Y: 17})
var paper = image.NewUniform(color.White)

type painter struct {
	img                   *image.Gray
	regular, bold, italic *opentype.Font
	err                   error
}

func (p *painter) rect(x, y, w, h int, shade uint8) {
	draw.Draw(p.img, image.Rect(x, y, x+w, y+h), image.NewUniform(color.Gray{Y: shade}), image.Point{}, draw.Src)
}

func (p *painter) text(x, y, space, size int, s string, style *opentype.Font, paint image.Image) {
	if p.err != nil {
		return
	}
	for size >= 12 {
		face, err := opentype.NewFace(style, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull})
		if err != nil {
			p.err = err
			return
		}
		d := font.Drawer{Dst: p.img, Src: paint, Face: face}
		n := d.MeasureString(s).Ceil()
		if n <= space {
			metrics := face.Metrics()
			d.Dot = fixed.P(x-n/2, y+(metrics.Ascent-metrics.Descent).Round()/2)
			d.DrawString(s)
			face.Close()
			return
		}
		face.Close()
		size = min(size-1, size*space/n)
	}
}

func amount(v *float64, unit string) string {
	if v == nil {
		return "–"
	}
	return strings.ReplaceAll(fmt.Sprintf("%.0f%s", math.Round(*v), unit), "-", "−")
}
func (t *theme) condition(c *int) string {
	if c != nil {
		if name, ok := t.Codes[*c]; ok {
			return name
		}
	}
	return "–"
}
func dayIndex(f *forecast, day time.Time) int {
	if f != nil {
		for i, s := range f.Daily.Time {
			if s == day.Format("2006-01-02") {
				return i
			}
		}
	}
	return -1
}
func sunTime(value string) string {
	t, err := time.Parse("2006-01-02T15:04", value)
	if err != nil {
		return "–"
	}
	return t.Format("15:04")
}

func render(now time.Time, t *theme, f *forecast, fresh bool) (*image.Gray, error) {
	p := painter{img: image.NewGray(image.Rect(0, 0, width, height))}
	var err error
	if p.regular, err = opentype.Parse(goregular.TTF); err != nil {
		return nil, err
	}
	if p.bold, err = opentype.Parse(gobold.TTF); err != nil {
		return nil, err
	}
	if p.italic, err = opentype.Parse(goitalic.TTF); err != nil {
		return nil, err
	}
	draw.Draw(p.img, p.img.Bounds(), paper, image.Point{}, draw.Src)
	p.rect(3, 3, width-6, height-6, 17)
	p.rect(6, 6, width-12, height-12, 255)
	p.text(536, 66, 1000, 68, t.Title, p.regular, ink)
	draw.Draw(p.img, image.Rect(8, 125, 1064, 353), t.header, t.header.Bounds().Min, draw.Src)
	p.rect(8, 353, 1056, 77, 48)
	day := func(d time.Time) string { return t.Days[(int(d.Weekday())+6)%7] }
	date := fmt.Sprintf("%s, %d. %s %d", day(now), now.Day(), t.Months[now.Month()-1], now.Year())
	p.text(536, 391, 1024, 46, date, p.bold, paper)
	p.rect(680, 458, 2, 270, 96)
	p.text(344, 489, 620, 36, "ORTSZEIT", p.bold, ink)
	p.text(344, 623, 645, 230, now.Format("15:04"), p.bold, ink)
	temp, feels, condition, stamp := "–", "–", "Wetter fehlt", "Keine Wetterdaten"
	if f != nil {
		issued, _ := time.ParseInLocation("2006-01-02T15:04", f.Current.Time, now.Location())
		stamp = "Wetterstand " + issued.Format("02.01. 15:04")
		if age := now.Sub(issued); age >= -15*time.Minute && age <= 2*time.Hour {
			temp, feels, condition = amount(f.Current.Temp, "°"), amount(f.Current.Feels, "°"), t.condition(f.Current.Code)
		}
	}
	if !fresh && f != nil {
		stamp = "Gespeichert · " + stamp
	}
	p.text(869, 489, 350, 44, condition, p.bold, ink)
	p.text(869, 611, 350, 170, temp, p.bold, ink)
	p.text(869, 708, 356, 40, "Gefühlt "+feels, p.regular, ink)
	p.rect(20, 757, 1032, 2, 70)
	for i := 0; i < 3; i++ {
		next := now.AddDate(0, 0, i+1)
		k := dayIndex(f, next)
		x := width * (2*i + 1) / 6
		if i > 0 {
			p.rect(width*i/3, 778, 2, 245, 112)
		}
		weekday := []rune(day(next))
		label := string(weekday[:min(2, len(weekday))]) + " · " + next.Format("02.01.")
		p.text(x, 805, 334, 46, label, p.bold, ink)
		hi, lo, sky, rain := "–", "–", "–", "–"
		if k >= 0 {
			hi, lo, sky, rain = amount(f.Daily.High[k], "°"), amount(f.Daily.Low[k], "°"), t.condition(f.Daily.Code[k]), amount(f.Daily.Rain[k], " %")
		}
		p.text(x, 890, 330, 77, hi+" / "+lo, p.bold, ink)
		p.text(x, 967, 330, 42, sky, p.regular, ink)
		p.text(x, 1023, 330, 36, "Regen "+rain, p.bold, ink)
	}
	p.rect(20, 1066, 1032, 2, 70)
	rise, set := "–", "–"
	if k := dayIndex(f, now); k >= 0 {
		rise, set = sunTime(f.Daily.Sunrise[k]), sunTime(f.Daily.Sunset[k])
	}
	p.text(536, 1123, 1000, 44, "Sonnenaufgang "+rise+"   ·   Untergang "+set, p.regular, ink)
	p.rect(20, 1176, 1032, 2, 70)
	ordinal := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Unix()/86400 + 719163
	words := strings.Fields("„" + t.Quotes[ordinal%int64(len(t.Quotes))] + "“")
	cut, best := len(words), math.MaxInt
	for i := 1; i < len(words); i++ {
		gap := len(strings.Join(words[:i], " ")) - len(strings.Join(words[i:], " "))
		if gap < 0 {
			gap = -gap
		}
		if gap < best {
			cut, best = i, gap
		}
	}
	p.text(536, 1238, 1005, 53, strings.Join(words[:cut], " "), p.italic, ink)
	p.text(536, 1306, 1005, 53, strings.Join(words[cut:], " "), p.italic, ink)
	p.text(536, 1402, 1020, 30, stamp+"   ·   Open-Meteo", p.bold, ink)
	for i, v := range p.img.Pix {
		p.img.Pix[i] = uint8((int(v) + 8) / 17 * 17)
	}
	return p.img, p.err
}
