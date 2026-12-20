package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"modspace/internal/calculator"
)

// calcResult is the result of evaluating the current calculator input.
type calcResult struct {
	Expression string
	Result     string
	Error      string
}

var (
	compactHourPattern = regexp.MustCompile(
		`(?i)^\s*(\d+(?:\.\d+)?)\s*h(?:ours?|rs?)?\s*(?:(\d+(?:\.\d+)?)\s*m(?:in(?:utes?)?)?)?\s*(?:in\s+([a-z]+))?\s*$`,
	)
	compactMinutePattern = regexp.MustCompile(
		`(?i)^\s*(\d+(?:\.\d+)?)\s*m(?:in(?:utes?)?)?\s*(?:in\s+([a-z]+))?\s*$`,
	)
	compactSecondPattern = regexp.MustCompile(
		`(?i)^\s*(\d+(?:\.\d+)?)\s*s(?:ec(?:onds?)?)?\s*(?:in\s+([a-z]+))?\s*$`,
	)
)

func compactDurationResult(q string) (string, bool) {
	seconds := 0.0
	target := ""
	switch {
	case compactHourPattern.MatchString(q):
		m := compactHourPattern.FindStringSubmatch(q)
		hours, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			return "", false
		}
		seconds = hours * 3600
		if m[2] != "" {
			minutes, err := strconv.ParseFloat(m[2], 64)
			if err != nil {
				return "", false
			}
			seconds += minutes * 60
		}
		target = strings.ToLower(m[3])
	case compactMinutePattern.MatchString(q):
		m := compactMinutePattern.FindStringSubmatch(q)
		minutes, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			return "", false
		}
		seconds = minutes * 60
		target = strings.ToLower(m[2])
	case compactSecondPattern.MatchString(q):
		m := compactSecondPattern.FindStringSubmatch(q)
		value, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			return "", false
		}
		seconds = value
		target = strings.ToLower(m[2])
	default:
		return "", false
	}
	value, unit := seconds, "seconds"
	switch target {
	case "minute", "minutes", "min", "mins", "m":
		value, unit = seconds/60, "minutes"
	case "hour", "hours", "hr", "hrs", "h":
		value, unit = seconds/3600, "hours"
	case "day", "days", "d":
		value, unit = seconds/86400, "days"
	case "", "second", "seconds", "sec", "secs", "s":
		if target == "" {
			switch {
			case compactHourPattern.MatchString(q):
				value, unit = seconds/3600, "hours"
			case compactMinutePattern.MatchString(q):
				value, unit = seconds/60, "minutes"
			}
		}
	case "week", "weeks", "w":
		value, unit = seconds/604800, "weeks"
	default:
		return "", false
	}
	return fmt.Sprintf("%g %s", value, unit), true
}

func calcEvaluateQuery(q string, engine *calculator.Engine) calcResult {
	q = strings.TrimSpace(q)
	if q == "" {
		return calcResult{}
	}
	if duration, ok := compactDurationResult(q); ok {
		return calcResult{Expression: q, Result: duration}
	}
	result, err := engine.EvaluateLine(q)
	if err != nil {
		return calcResult{Expression: q, Error: err.Error()}
	}
	return calcResult{Expression: q, Result: result}
}

func (l *launcher) evalInlineCalc(query string) {
	if strings.TrimSpace(query) == "" {
		l.calcInline.Set(calcResult{})
		return
	}
	if _, ok := terminalCommandFromQuery(query); ok {
		l.calcInline.Set(calcResult{})
		return
	}
	l.calcInline.Set(calcEvaluateQuery(query, l.calcInlineEngine))
}

func (l *launcher) inlineCalcVisible() bool {
	if _, ok := terminalCommandFromQuery(l.query.Get()); ok {
		return false
	}
	return strings.TrimSpace(l.calcInline.Get().Result) != ""
}

func (l *launcher) inlineCalcAvailable() bool {
	if _, ok := terminalCommandFromQuery(l.query.Peek()); ok {
		return false
	}
	return strings.TrimSpace(l.calcInline.Peek().Result) != ""
}

func (l *launcher) copyInlineCalc() {
	state := l.calcInline.Peek()
	if strings.TrimSpace(state.Result) == "" {
		l.showToast("Nothing to copy", toastPlain)
		return
	}
	l.clipWriteText(state.Result)
	l.showToast("Answer copied", toastSuccess)
}

type calcDisplay struct {
	Left       string
	LeftUnit   string
	Right      string
	RightUnit  string
	Currency   bool
	Conversion bool
}

var calculatorConversionPattern = regexp.MustCompile(`(?i)^(.+?)\s+(?:in|to)\s+([a-z$€£¥]+)\s*$`)
var calculatorUnitAtEnd = regexp.MustCompile(`(?i)([a-z$€£¥]+)\s*$`)

var calculatorCurrencyCodes = map[string]bool{
	"usd": true, "eur": true, "gbp": true, "jpy": true, "cny": true, "inr": true,
	"cad": true, "aud": true, "chf": true, "krw": true, "rub": true, "brl": true,
	"mxn": true, "sgd": true, "hkd": true, "nzd": true, "sek": true, "nok": true,
	"pln": true, "zar": true, "thb": true, "ils": true, "vnd": true, "php": true,
	"uah": true, "try": true, "aed": true, "sar": true, "idr": true, "myr": true,
}

var calculatorUnitNames = map[string]string{
	"usd": "US Dollar", "eur": "Euro", "gbp": "British Pound", "jpy": "Japanese Yen",
	"cny": "Chinese Yuan", "inr": "Indian Rupee", "cad": "Canadian Dollar", "aud": "Australian Dollar",
	"chf": "Swiss Franc", "krw": "South Korean Won", "rub": "Russian Ruble", "brl": "Brazilian Real",
	"mxn": "Mexican Peso", "sgd": "Singapore Dollar", "hkd": "Hong Kong Dollar", "nzd": "New Zealand Dollar",
	"sek": "Swedish Krona", "nok": "Norwegian Krone", "pln": "Polish Zloty", "zar": "South African Rand",
	"km": "Kilometer", "kilometer": "Kilometer", "kilometers": "Kilometer",
	"m": "Meter", "meter": "Meter", "meters": "Meter",
	"cm": "Centimeter", "millimeter": "Millimeter", "mm": "Millimeter",
	"mi": "Mile", "mile": "Mile", "miles": "Mile",
	"ft": "Foot", "foot": "Foot", "feet": "Foot",
	"in": "Inch", "inch": "Inch", "inches": "Inch",
	"kg": "Kilogram", "kilogram": "Kilogram", "kilograms": "Kilogram",
	"g": "Gram", "gram": "Gram", "grams": "Gram",
	"lb": "Pound", "lbs": "Pound", "pound": "Pound", "pounds": "Pound",
	"oz": "Ounce", "ounce": "Ounce", "ounces": "Ounce",
	"l": "Liter", "liter": "Liter", "liters": "Liter",
	"ml": "Milliliter", "milliliter": "Milliliter", "milliliters": "Milliliter",
	"c": "Celsius", "celsius": "Celsius", "f": "Fahrenheit", "fahrenheit": "Fahrenheit",
	"minute": "Minute", "minutes": "Minute", "hour": "Hour", "hours": "Hour",
	"second": "Second", "seconds": "Second", "day": "Day", "days": "Day",
	"week": "Week", "weeks": "Week",
}

func calculatorUnitName(unit string) string {
	unit = strings.Trim(strings.ToLower(unit), ".,")
	if name, ok := calculatorUnitNames[unit]; ok {
		return name
	}
	if unit == "" {
		return ""
	}
	return strings.ToUpper(unit[:1]) + unit[1:]
}

func calculatorLastUnit(s string) string {
	if m := calculatorUnitAtEnd.FindStringSubmatch(s); m != nil {
		return m[1]
	}
	return ""
}

func calculatorDisplay(state calcResult) calcDisplay {
	d := calcDisplay{Left: state.Expression, Right: state.Result}
	if d.Right == "" {
		d.Right = "…"
	}
	if m := calculatorConversionPattern.FindStringSubmatch(state.Expression); m != nil {
		d.Conversion = true
		d.Left = strings.TrimSpace(m[1])
		sourceUnit := calculatorLastUnit(d.Left)
		targetUnit := m[2]
		d.LeftUnit = calculatorUnitName(sourceUnit)
		d.RightUnit = calculatorUnitName(calculatorLastUnit(state.Result))
		if compactHourPattern.MatchString(d.Left) || compactMinutePattern.MatchString(d.Left) || compactSecondPattern.MatchString(d.Left) {
			d.LeftUnit = "Duration"
		}
		if d.LeftUnit != "" {
			d.Left = strings.TrimSuffix(d.Left, sourceUnit) + strings.ToUpper(sourceUnit)
		}
		if d.RightUnit != "" && calculatorLastUnit(state.Result) != "" {
			target := calculatorLastUnit(state.Result)
			d.Right = strings.TrimSuffix(d.Right, target) + strings.ToUpper(target)
			d.RightUnit = calculatorUnitName(target)
		} else {
			d.RightUnit = calculatorUnitName(targetUnit)
		}
		d.Currency = calculatorCurrencyCodes[strings.ToLower(sourceUnit)] ||
			calculatorCurrencyCodes[strings.ToLower(calculatorLastUnit(state.Result))]
	} else {
		d.LeftUnit = calculatorUnitName(calculatorLastUnit(d.Left))
		d.RightUnit = calculatorUnitName(calculatorLastUnit(d.Right))
	}
	if d.LeftUnit == "" {
		d.LeftUnit = "Expression"
	}
	if d.RightUnit == "" {
		d.RightUnit = "Result"
	}
	return d
}

func (l *launcher) calcBadge(m paletteMetrics, text string) {
	ui.Text(text).Style(
		s.FontSize(m.v(9.5)), s.TextColor(colors.textTertiary), s.Padding(m.v(3), m.v(7)),
		s.Radius(m.v(5)), s.Background(colors.controlFill),
	)
}

func (l *launcher) inlineCalcCard(m paletteMetrics, state calcResult) {
	display := calculatorDisplay(state)
	ui.Column().Style(s.Width(s.Fill), s.Gap(m.v(5))).Children(func() {
		ui.Text("Calculator").Style(l.look.section)
		card := ui.Row().Style(
			s.Width(s.Fill), s.Height(m.v(104)), s.Padding(0, m.v(20)),
			s.Align(s.Center), s.Gap(m.v(10)), s.Radius(m.v(12)),
			s.Background(colors.card), s.BorderWidth(m.v(1)), s.BorderColor(colors.cardBorder),
			s.Cursor(s.CursorPointer),
		).OnClick(l.copyInlineCalc)
		card.Children(func() {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(m.v(7))).Children(func() {
				ui.Text(display.Left).Style(
					s.FontSize(m.v(23)), s.FontWeight(s.Semibold), s.TextColor(colors.textPrimary),
					s.SingleLine(true), s.TextAlign(s.Center), s.MaxWidth(m.v(280)),
				)
				l.calcBadge(m, display.LeftUnit)
			})
			ui.Icon(glyphArrowRight).Style(s.Width(m.v(18)), s.Height(m.v(18)), s.TextColor(colors.textTertiary))
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(m.v(7))).Children(func() {
				ui.Text(display.Right).Style(
					s.FontSize(m.v(23)), s.FontWeight(s.Semibold), s.TextColor(colors.textPrimary),
					s.SingleLine(true), s.TextAlign(s.Center), s.MaxWidth(m.v(280)),
				)
				l.calcBadge(m, display.RightUnit)
				if display.Currency {
					ui.Row().Style(s.Align(s.Center), s.Gap(m.v(4))).Children(func() {
						ui.Text(calcRateNote(l.calcRatesAt)).Style(
							s.FontSize(m.v(9.5)), s.TextColor(colors.textTertiary), s.TextAlign(s.Center),
						)
						if !l.calcRatesAt.IsZero() {
							ui.Icon(glyphRefresh).Style(
								s.Width(m.v(9)), s.Height(m.v(9)), s.TextColor(colors.textTertiary),
							)
						}
					})
				}
			})
		})
	})
}
