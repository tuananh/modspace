package main

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (l *launcher) openWeather() {
	l.weatherOpen.Set(true)
	l.weatherPicker.Set(false)
	l.weatherSelected.Set(0)
	l.weatherErr = ""
	l.aiOpen.Set(false)
	l.extOpen.Set(false)
	l.emojiOpen.Set(false)
	l.clipOpen.Set(false)
	l.menu.Set(menuNone)
	if l.cfg.WeatherPlace == nil {
		l.openWeatherPicker()
		return
	}
	l.loadWeather(false)
}

func (l *launcher) closeWeather() {
	l.weatherOpen.Set(false)
	l.weatherPicker.Set(false)
	l.weatherReq++
	l.weatherSearchReq++
}

func (l *launcher) loadWeather(force bool) {
	place := l.cfg.WeatherPlace
	if place == nil {
		return
	}
	if !force && l.weatherData != nil && sameWeatherPlace(l.weatherData.Place, *place) &&
		time.Since(l.weatherData.Fetched) < 10*time.Minute {
		l.weatherLoading.Set(false)
		l.weatherErr = ""
		l.weatherRev.Update(func(n int) int { return n + 1 })
		return
	}
	l.weatherLoading.Set(true)
	l.weatherErr = ""
	l.weatherRev.Update(func(n int) int { return n + 1 })
	l.weatherReq++
	req := l.weatherReq
	placeCopy := *place
	go func() {
		data, err := fetchWeather(context.Background(), placeCopy)
		l.extensionUpdate(func() {
			if req != l.weatherReq || !l.weatherOpen.Peek() {
				return
			}
			l.weatherLoading.Set(false)
			if err != nil {
				l.weatherErr = err.Error()
			} else {
				l.weatherData = &data
				l.weatherErr = ""
				l.weatherChart = nil
				l.weatherChartKey = ""
			}
			l.weatherRev.Update(func(n int) int { return n + 1 })
		})
	}()
}

func sameWeatherPlace(a, b weatherPlace) bool {
	return a.Lat == b.Lat && a.Lon == b.Lon
}

func (l *launcher) openWeatherPicker() {
	l.weatherPicker.Set(true)
	l.weatherSearch.Set("")
	l.weatherResults.Set(nil)
	l.weatherSearching.Set(false)
	l.after(30*time.Millisecond, func() {
		if l.panel != nil {
			l.panel.Update(func() {
				if l.weatherInput.Valid() {
					l.weatherInput.Focus()
				}
			})
		}
	})
}

func (l *launcher) closeWeatherPicker() {
	l.weatherPicker.Set(false)
	l.weatherSearchReq++
	l.weatherSearching.Set(false)
}

func (l *launcher) scheduleWeatherSearch(query string) {
	l.weatherSearchReq++
	req := l.weatherSearchReq
	query = strings.TrimSpace(query)
	if query == "" {
		l.weatherResults.Set(nil)
		l.weatherSearching.Set(false)
		return
	}
	l.weatherSearching.Set(true)
	l.after(300*time.Millisecond, func() {
		go func() {
			places, err := geocodeWeather(context.Background(), query)
			l.extensionUpdate(func() {
				if req != l.weatherSearchReq || !l.weatherPicker.Peek() {
					return
				}
				l.weatherSearching.Set(false)
				if err != nil {
					l.weatherResults.Set(nil)
					return
				}
				l.weatherResults.Set(places)
			})
		}()
	})
}

func (l *launcher) submitWeatherSearch() {
	if places := l.weatherResults.Peek(); len(places) > 0 {
		l.chooseWeatherPlace(places[0])
		return
	}
	l.scheduleWeatherSearch(l.weatherSearch.Peek())
}

func (l *launcher) chooseWeatherPlace(place weatherPlace) {
	l.cfg.WeatherPlace = &place
	_ = l.cfg.save()
	l.weatherPicker.Set(false)
	l.weatherData = nil
	l.weatherSelected.Set(0)
	l.loadWeather(true)
}

func (l *launcher) moveWeather(by int) {
	if l.weatherPicker.Peek() {
		return
	}
	maxIndex := 0
	if l.weatherData != nil {
		maxIndex = len(l.weatherData.Days)
	}
	i := l.weatherSelected.Peek() + by
	if i < 0 {
		i = 0
	}
	if i > maxIndex {
		i = maxIndex
	}
	l.weatherSelected.Set(i)
}

func (l *launcher) weatherAnswer() string {
	data := l.weatherData
	if data == nil {
		return ""
	}
	i := l.weatherSelected.Peek()
	if i <= 0 || i > len(data.Days) {
		return fmt.Sprintf("%s: %s, %s. High %s, low %s.",
			data.Place.Label(), l.weatherTempUnit(data.Now.Temp), weatherLabel(data.Now.Code),
			l.weatherTemp(data.Now.High), l.weatherTemp(data.Now.Low))
	}
	day := data.Days[i-1]
	return fmt.Sprintf("%s, %s: %s, high %s, low %s.",
		day.Date.Format("Monday"), data.Place.Label(), weatherLabel(day.Code),
		l.weatherTemp(day.High), l.weatherTemp(day.Low))
}

func (l *launcher) copyWeatherAnswer() {
	if text := l.weatherAnswer(); text != "" {
		mygo.Clipboard.WriteText(text)
		l.showToast("Weather answer copied", toastPlain)
	}
}

func (l *launcher) weatherFahrenheit() bool {
	return l.cfg.WeatherUnits == "f"
}

func weatherConvertTemp(celsius float64, fahrenheit bool) float64 {
	if fahrenheit {
		return celsius*9/5 + 32
	}
	return celsius
}

func (l *launcher) weatherTemp(value float64) string {
	return fmt.Sprintf("%.0f°", weatherConvertTemp(value, l.weatherFahrenheit()))
}

func (l *launcher) weatherTempUnit(value float64) string {
	return fmt.Sprintf("%.0f°%s", weatherConvertTemp(value, l.weatherFahrenheit()), l.weatherUnitLetter())
}

func (l *launcher) weatherSpeed(value float64) string {
	if l.weatherFahrenheit() {
		return fmt.Sprintf("%.0f mph", value*0.621371)
	}
	return fmt.Sprintf("%.0f km/h", value)
}

func (l *launcher) weatherUnitLetter() string {
	if l.weatherFahrenheit() {
		return "F"
	}
	return "C"
}

func (l *launcher) weatherUnitLabel() string {
	if l.weatherFahrenheit() {
		return "°F · mph"
	}
	return "°C · km/h"
}

func (l *launcher) toggleWeatherUnits() {
	if l.weatherFahrenheit() {
		l.cfg.WeatherUnits = "c"
	} else {
		l.cfg.WeatherUnits = "f"
	}
	_ = l.cfg.save()
	l.weatherRev.Update(func(n int) int { return n + 1 })
}

func (l *launcher) weatherPlaceLabel() string {
	if l.cfg.WeatherPlace == nil {
		return "Set location"
	}
	return l.cfg.WeatherPlace.Label()
}

func (l *launcher) weatherView() {
	m := l.metrics
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Radius(m.radius), s.Overflow(s.Clip),
		ui.GradientFill(ui.LinearGradient{Angle: 180, From: colors.panelTop, To: colors.panelBottom}),
	).Children(func() {
		ui.Dynamic(func() {
			l.themeRev.Get()
			l.weatherRev.Get()
			l.weatherHeader(m)
		})
		ui.Dynamic(func() {
			l.themeRev.Get()
			l.weatherRev.Get()
			l.weatherSelected.Get()
			switch {
			case l.cfg.WeatherPlace == nil:
				l.weatherNoLocation(m)
			case l.weatherLoading.Peek() && l.weatherData == nil:
				l.weatherLoadingState(m)
			case l.weatherErr != "" && l.weatherData == nil:
				l.weatherErrorState(m)
			case l.weatherData == nil:
				l.weatherLoadingState(m)
			default:
				l.weatherBody(m)
			}
		})
		ui.Dynamic(func() {
			l.themeRev.Get()
			l.weatherRev.Get()
			l.weatherFooter(m)
		})
		ui.Show(func() bool { return l.weatherPicker.Get() }, l.weatherPickerOverlay)
	})
}

func (l *launcher) weatherHeader(m paletteMetrics) {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(m.v(52)), s.Padding(0, m.v(15)),
		s.Align(s.Center), s.Gap(m.v(11)),
	).Children(func() {
		back := ui.Row().Style(
			s.Width(m.v(26)), s.Height(m.v(26)), s.Radius(m.v(14)),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(colors.controlHover)),
		).Role(ui.RoleButton).Label("Back to launcher").OnClick(l.closeWeather)
		back.Children(func() {
			ui.Icon(glyphArrowLeft).Style(s.Width(m.v(20)), s.Height(m.v(20)), s.TextColor(colors.textPrimary))
		})
		title := "Weather"
		if l.weatherData != nil {
			title = l.weatherData.Place.Label()
		} else if l.cfg.WeatherPlace != nil {
			title = l.cfg.WeatherPlace.Label()
		}
		ui.Column().Style(s.Grow(1), s.Gap(m.v(1)), s.Overflow(s.Clip)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(m.v(15)), s.FontWeight(s.Semibold), s.TextColor(colors.textPrimary),
				s.SingleLine(true),
			)
			ui.Text("Weather").Style(s.FontSize(m.v(11)), s.TextColor(colors.textTertiary))
		})
		place := ui.Row().Style(
			s.Height(m.v(32)), s.MaxWidth(m.v(220)), s.Padding(0, m.v(10)),
			s.Radius(m.v(8)), s.Background(colors.controlFill),
			s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
			s.Align(s.Center), s.Gap(m.v(5)), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(colors.controlHover)),
		).Role(ui.RoleButton).Label("Default weather location").OnClick(l.openWeatherPicker)
		place.Children(func() {
			ui.Icon(glyphPin).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.textSecondary), s.NoShrink(true))
			ui.Text(l.weatherPlaceLabel()).Style(
				s.FontSize(m.v(12)), s.TextColor(colors.textPrimary), s.SingleLine(true), s.Grow(1),
			)
			ui.Icon(glyphChevronDown).Style(s.Width(m.v(13)), s.Height(m.v(13)), s.TextColor(colors.textTertiary), s.NoShrink(true))
		})
		unit := ui.Row().Style(
			s.Height(m.v(30)), s.MinWidth(m.v(68)), s.Padding(0, m.v(7)),
			s.Radius(m.v(8)), s.Background(colors.controlFill),
			s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(colors.controlHover)),
		).Role(ui.RoleButton).Label("Toggle temperature units").OnClick(l.toggleWeatherUnits)
		unit.Children(func() {
			ui.Text(l.weatherUnitLabel()).Style(
				s.FontSize(m.v(11.5)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary),
			)
		})
	})
}

func (l *launcher) weatherBody(m paletteMetrics) {
	data := l.weatherData
	if data == nil {
		return
	}
	ui.Row().Style(
		s.Grow(1), s.Width(s.Fill), s.Padding(0, m.v(15)), s.Gap(m.v(13)), s.Align(s.Start),
	).Children(func() {
		l.weatherLeft(m, data)
		l.weatherRight(m, data)
	})
}

func (l *launcher) weatherLeft(m paletteMetrics, data *weatherForecast) {
	ui.Column().Style(s.Width(m.v(246)), s.Height(s.Fill), s.Gap(m.v(3))).Children(func() {
		ui.Text("RIGHT NOW").Style(
			s.FontSize(m.v(10.5)), s.FontWeight(s.Medium), s.TextColor(colors.textSecondary),
			s.Padding(m.v(4), m.v(8), m.v(3)),
		)
		l.weatherNowRow(m, data)
		ui.Text("7-DAY FORECAST").Style(
			s.FontSize(m.v(10.5)), s.FontWeight(s.Medium), s.TextColor(colors.textSecondary),
			s.Padding(m.v(8), m.v(8), m.v(3)),
		)
		for i, day := range data.Days {
			l.weatherDayRow(m, data, i, day)
		}
	})
}

func (l *launcher) weatherNowRow(m paletteMetrics, data *weatherForecast) {
	row := ui.Row().Style(
		s.Width(s.Fill), s.Height(m.v(42)), s.Padding(0, m.v(8)), s.Radius(m.v(8)),
		s.Align(s.Center), s.Gap(m.v(7)), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colors.rowHover)),
		s.When(func() bool { return l.weatherSelected.Get() == 0 }, s.Background(colors.selection)),
	).OnClick(func() {
		l.weatherSelected.Set(0)
	})
	row.Children(func() {
		ui.Text(weatherEmoji(data.Now.Code)).Style(s.FontSize(m.v(19)))
		ui.Text("Now").Style(s.FontSize(m.v(13)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary))
		ui.Text(weatherLabel(data.Now.Code)).Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textSecondary), s.Grow(1), s.SingleLine(true))
		ui.Text(l.weatherTemp(data.Now.Temp)).Style(s.FontSize(m.v(13.5)), s.TextColor(colors.textPrimary))
	})
}

func (l *launcher) weatherDayRow(m paletteMetrics, data *weatherForecast, index int, day weatherDay) {
	label := day.Date.Format("Mon")
	today := time.Now()
	if sameDate(day.Date, today) {
		label = "Today"
	} else if sameDate(day.Date, today.AddDate(0, 0, 1)) {
		label = "Tomorrow"
	}
	row := ui.Row().Style(
		s.Width(s.Fill), s.Height(m.v(36)), s.Padding(0, m.v(7)), s.Radius(m.v(7)),
		s.Align(s.Center), s.Gap(m.v(4)), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colors.rowHover)),
		s.When(func() bool { return l.weatherSelected.Get() == index+1 }, s.Background(colors.selection)),
	).OnClick(func() { l.weatherSelected.Set(index + 1) })
	row.Children(func() {
		ui.Text(label).Style(s.Width(m.v(56)), s.FontSize(m.v(10.5)), s.TextColor(colors.textSecondary), s.SingleLine(true))
		ui.Text(weatherEmoji(day.Code)).Style(s.FontSize(m.v(15)))
		ui.Text(weatherLabel(day.Code)).Style(s.FontSize(m.v(10.5)), s.TextColor(colors.textPrimary), s.Grow(1), s.SingleLine(true))
		if day.Precip >= 30 {
			ui.Text(fmt.Sprintf("%d%%", day.Precip)).Style(
				s.FontSize(m.v(10)), s.TextColor(colors.primary), s.Padding(m.v(1), m.v(4)),
				s.Radius(m.v(4)), s.Background(colors.controlFill),
			)
		}
		ui.Text(l.weatherTemp(day.High)+"/"+l.weatherTemp(day.Low)).Style(
			s.FontSize(m.v(10.5)), s.TextColor(colors.textSecondary), s.NoShrink(true),
		)
		_ = data
	})
}

func (l *launcher) weatherRight(m paletteMetrics, data *weatherForecast) {
	ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Gap(m.v(10))).Children(func() {
		l.weatherHero(m, data)
		l.weatherDetails(m, data)
	})
}

func (l *launcher) weatherHero(m paletteMetrics, data *weatherForecast) {
	selected := l.weatherSelected.Get()
	temp := data.Now.Temp
	feels := data.Now.Feels
	code := data.Now.Code
	high, low := data.Now.High, data.Now.Low
	label := "Now"
	if selected > 0 && selected <= len(data.Days) {
		day := data.Days[selected-1]
		temp, high, low, code = day.High, day.High, day.Low, day.Code
		label = day.Date.Format("Monday")
	}
	from, to := weatherHeroGradient(!data.Now.IsDay)
	card := ui.Column().Style(
		s.Width(s.Fill), s.Height(m.v(178)), s.Padding(m.v(14)), s.Gap(m.v(3)),
		s.Radius(m.v(13)), s.Overflow(s.Clip),
		ui.GradientFill(ui.LinearGradient{Angle: 135, From: from, To: to}),
		s.BorderWidth(m.v(1)), s.BorderColor(s.RGBA(255, 255, 255, 0.12)),
	)
	card.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(m.v(6))).Children(func() {
			ui.Text(data.Place.Name).Style(s.FontSize(m.v(12.5)), s.FontWeight(s.Semibold), s.TextColor(s.RGBA(255, 255, 255, 0.96)), s.Grow(1), s.SingleLine(true))
			ui.Text(weatherEmoji(code)).Style(s.FontSize(m.v(23)))
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Gap(m.v(6))).Children(func() {
			ui.Text(l.weatherTemp(temp)).Style(
				s.FontSize(m.v(42)), s.FontWeight(s.Bold), s.TextColor(s.RGBA(255, 255, 255, 0.98)),
			)
			ui.Column().Style(s.Gap(m.v(1)), s.Padding(0, 0, m.v(5), 0)).Children(func() {
				ui.Text(weatherLabel(code)).Style(s.FontSize(m.v(13)), s.FontWeight(s.Medium), s.TextColor(s.RGBA(255, 255, 255, 0.90)))
				ui.Text("Feels like "+l.weatherTemp(feels)+"  ·  H "+l.weatherTemp(high)+"  L "+l.weatherTemp(low)).Style(
					s.FontSize(m.v(10.5)), s.TextColor(s.RGBA(255, 255, 255, 0.82)),
				)
			})
			ui.Spacer()
			ui.Text(label).Style(s.FontSize(m.v(10.5)), s.TextColor(s.RGBA(255, 255, 255, 0.78)))
		})
		ui.Spacer()
		if chart := l.weatherChartFor(selected); chart != nil {
			ui.Image(chart).Style(s.Width(s.Fill), s.Height(m.v(42)))
			l.weatherChartLabels(data, m)
		}
	})
}

func (l *launcher) weatherChartLabels(_ *weatherForecast, m paletteMetrics) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		for _, label := range []string{"Now", "6h", "12h", "18h"} {
			ui.Text(label).Style(s.FontSize(m.v(9.5)), s.TextColor(s.RGBA(255, 255, 255, 0.72)))
		}
	})
}

func (l *launcher) weatherDetails(m paletteMetrics, data *weatherForecast) {
	rows := []struct {
		label string
		value string
	}{
		{"Humidity", fmt.Sprintf("%.0f%%", data.Now.Humidity)},
		{"Wind", l.weatherSpeed(data.Now.Wind)},
		{"Gusts", l.weatherSpeed(data.Now.Gusts)},
		{"Pressure", fmt.Sprintf("%.0f hPa", data.Now.Pressure)},
		{"Cloud cover", fmt.Sprintf("%.0f%%", data.Now.Cloud)},
		{"UV index", fmt.Sprintf("%.0f", data.Now.UV)},
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(m.v(1))).Children(func() {
		for _, row := range rows {
			ui.Row().Style(
				s.Width(s.Fill), s.Height(m.v(24)), s.Padding(0, m.v(8)),
				s.Align(s.Center), s.Background(colors.rowHover), s.Radius(m.v(4)),
			).Children(func() {
				ui.Text(row.label).Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textSecondary), s.Grow(1))
				ui.Text(row.value).Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textPrimary))
			})
		}
	})
}

func (l *launcher) weatherFooter(m paletteMetrics) {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(m.v(48)), s.Padding(0, m.v(15)),
		s.Align(s.Center), s.Gap(m.v(8)),
	).Children(func() {
		ui.Text("🌤️").Style(s.FontSize(m.v(17)))
		ui.Text("Weather").Style(s.FontSize(m.v(12.5)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary))
		ui.Text("Open-Meteo").Style(s.FontSize(m.v(10.5)), s.TextColor(colors.textTertiary))
		ui.Spacer()
		if l.weatherData != nil {
			ui.Row().Style(l.look.barButton, s.Hover(l.look.barHover)).OnClick(l.copyWeatherAnswer).Children(func() {
				ui.Text("Copy Answer").Style(s.FontSize(m.v(12.5)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary))
				ui.Text("↵").Style(l.look.keyCap)
			})
		}
		ui.Row().Style(l.look.barButton, s.Hover(l.look.barHover)).OnClick(func() { l.loadWeather(true) }).Children(func() {
			ui.Text("Refresh").Style(s.FontSize(m.v(12.5)), s.TextColor(colors.textSecondary))
		})
	})
}

func (l *launcher) weatherLoadingState(m paletteMetrics) {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(m.v(8))).Children(func() {
		ui.Spinner().Style(s.Width(m.v(23)), s.Height(m.v(23)), s.TextColor(colors.loader))
		ui.Text("Loading weather…").Style(s.FontSize(m.v(12.5)), s.TextColor(colors.textSecondary))
	})
}

func (l *launcher) weatherErrorState(m paletteMetrics) {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(m.v(8))).Children(func() {
		ui.Icon(glyphInfo).Style(s.Width(m.v(20)), s.Height(m.v(20)), s.TextColor(colors.danger))
		ui.Text("Couldn’t load weather").Style(s.FontSize(m.v(13)), s.TextColor(colors.textPrimary))
		ui.Text(l.weatherErr).Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary), s.TextAlign(s.Center), s.MaxWidth(m.v(360)))
		ui.Row().Style(l.look.barButton, s.Hover(l.look.barHover)).OnClick(func() { l.loadWeather(true) }).Children(func() {
			ui.Text("Try Again").Style(s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary))
		})
	})
}

func (l *launcher) weatherNoLocation(m paletteMetrics) {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(m.v(10))).Children(func() {
		ui.Text("🌤️").Style(s.FontSize(m.v(32)))
		ui.Text("Set a default location").Style(s.FontSize(m.v(15)), s.FontWeight(s.Semibold), s.TextColor(colors.textPrimary))
		ui.Text("Choose a city to show the forecast.").Style(s.FontSize(m.v(12)), s.TextColor(colors.textTertiary))
		ui.Row().Style(l.look.barButton, s.Hover(l.look.barHover), s.Padding(0, m.v(13))).OnClick(l.openWeatherPicker).Children(func() {
			ui.Text("Search City").Style(s.FontSize(m.v(12.5)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary))
		})
	})
}

func (l *launcher) weatherPickerOverlay() {
	m := l.metrics
	fill := s.Of(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0))
	ui.Box().Style(fill, s.Background(colors.overlay), s.Align(s.Center), s.Justify(s.Center)).OnClick(l.closeWeatherPicker).Children(func() {
		card := ui.Column().Style(
			s.Width(m.v(430)), s.MaxHeight(m.v(360)), s.Padding(m.v(15)), s.Gap(m.v(8)),
			s.Radius(m.v(13)), s.Background(colors.menu),
			s.BorderWidth(m.v(1)), s.BorderColor(colors.menuBorder),
			s.Shadow(s.BoxShadow{Y: m.v(13), Blur: m.v(36), Color: colors.shadow}),
			s.Overflow(s.Clip),
		)
		card = l.glassify(card, false)
		card.Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(m.v(7))).Children(func() {
				ui.Icon(glyphPin).Style(s.Width(m.v(16)), s.Height(m.v(16)), s.TextColor(colors.textSecondary))
				ui.Text("Default location").Style(s.FontSize(m.v(13.5)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary), s.Grow(1))
				closeButton := ui.Row().Style(
					s.Width(m.v(23)), s.Height(m.v(23)), s.Radius(m.v(12)),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
					s.Hover(s.Background(colors.controlHover)),
				).Role(ui.RoleButton).Label("Close location picker").OnClick(l.closeWeatherPicker)
				closeButton.Children(func() {
					ui.Icon(glyphClose).Style(s.Width(m.v(15)), s.Height(m.v(15)), s.TextColor(colors.textSecondary))
				})
			})
			input := ui.TextInput(l.weatherSearch).
				Placeholder("Search city…").
				OnSubmit(l.submitWeatherSearch).
				Label("Weather location").
				Style(
					s.Width(s.Fill), s.Height(m.v(34)), s.Padding(0, m.v(10)),
					s.Radius(m.v(7)), s.Background(colors.controlFill),
					s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
					s.FontSize(m.v(14)), s.TextColor(colors.textPrimary),
					s.PlaceholderColor(colors.textTertiary),
				)
			l.weatherInput = input
			ui.Dynamic(func() {
				l.weatherSearching.Get()
				l.weatherResults.Get()
				if l.weatherSearching.Peek() {
					ui.Row().Style(s.Width(s.Fill), s.Height(m.v(32)), s.Align(s.Center), s.Gap(m.v(7))).Children(func() {
						ui.Spinner().Style(s.Width(m.v(15)), s.Height(m.v(15)), s.TextColor(colors.loader))
						ui.Text("Searching…").Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary))
					})
					return
				}
				places := l.weatherResults.Peek()
				if len(places) == 0 {
					ui.Text("Type a city name and press Enter.").Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary), s.Padding(m.v(3), 0))
					return
				}
				for _, place := range places {
					place := place
					ui.Row().Style(
						s.Width(s.Fill), s.Height(m.v(34)), s.Padding(0, m.v(7)), s.Radius(m.v(6)),
						s.Align(s.Center), s.Gap(m.v(7)), s.Cursor(s.CursorPointer),
						s.Hover(s.Background(colors.rowHover)),
					).OnClick(func() { l.chooseWeatherPlace(place) }).Children(func() {
						ui.Icon(glyphPin).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.textSecondary))
						ui.Column().Style(s.Grow(1), s.Gap(m.v(0))).Children(func() {
							ui.Text(place.Name).Style(s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary), s.SingleLine(true))
							ui.Text(strings.TrimLeft(strings.Join([]string{place.Admin1, place.Country}, ", "), ", ")).
								Style(s.FontSize(m.v(10.5)), s.TextColor(colors.textTertiary), s.SingleLine(true))
						})
					})
				}
			})
		})
	})
}

func sameDate(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func (l *launcher) weatherChartFor(selected int) *ui.Bitmap {
	data := l.weatherData
	if data == nil || len(data.Hours) < 2 {
		return nil
	}
	key := fmt.Sprintf("%s|%.4f,%.4f,%d,%d", activeTheme.ID, data.Place.Lat, data.Place.Lon, selected, data.Fetched.Unix())
	if l.weatherChart != nil && l.weatherChartKey == key {
		return l.weatherChart
	}
	start := data.Now.Time
	if start.IsZero() {
		start = time.Now()
	}
	var points []weatherHour
	if selected > 0 && selected <= len(data.Days) {
		day := data.Days[selected-1]
		for _, h := range data.Hours {
			if sameDate(h.Time, day.Date) {
				points = append(points, h)
			}
		}
	} else {
		hour := start.Truncate(time.Hour)
		for _, h := range data.Hours {
			if !h.Time.Before(hour) {
				points = append(points, h)
				if len(points) == 24 {
					break
				}
			}
		}
	}
	if len(points) < 2 {
		return nil
	}
	l.weatherChart = weatherLineChart(points, 400, 84)
	l.weatherChartKey = key
	return l.weatherChart
}

func themeMix(a, b s.Color, amount float32) s.Color {
	mix := func(x, y uint8) uint8 {
		return uint8(float32(x) + (float32(y)-float32(x))*amount)
	}
	return s.RGBA(mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 1)
}

func weatherHeroGradient(night bool) (s.Color, s.Color) {
	accent := colors.primary
	if accent.A == 0 {
		accent = colors.accent
	}
	if accent.A == 0 {
		accent = s.Hex("#539bf5")
	}
	if night {
		return themeMix(accent, s.Hex("#08050f"), 0.62), themeMix(accent, s.Hex("#24112f"), 0.42)
	}
	return themeMix(accent, s.Hex("#06101c"), 0.52), themeMix(accent, s.Hex("#21112f"), 0.36)
}

func weatherLineChart(hours []weatherHour, w, h int) *ui.Bitmap {
	if len(hours) < 2 {
		return nil
	}
	minT, maxT := hours[0].Temp, hours[0].Temp
	for _, hour := range hours[1:] {
		if hour.Temp < minT {
			minT = hour.Temp
		}
		if hour.Temp > maxT {
			maxT = hour.Temp
		}
	}
	if maxT-minT < 1 {
		maxT = minT + 1
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.NRGBA{0, 0, 0, 0}}, image.Point{}, draw.Src)
	lineColor := themeMix(colors.primary, s.RGB(255, 255, 255), 0.35)
	line := color.NRGBA{R: lineColor.R, G: lineColor.G, B: lineColor.B, A: 255}
	fill := color.NRGBA{R: lineColor.R, G: lineColor.G, B: lineColor.B, A: 42}
	at := func(i int) (int, int) {
		x := 0
		if len(hours) > 1 {
			x = i * (w - 1) / (len(hours) - 1)
		}
		y := h - 8 - int((hours[i].Temp-minT)/(maxT-minT)*float64(h-18))
		return x, y
	}
	// Build a continuous translucent area under the curve. Filling column by
	// column avoids the gaps that per-segment rectangles produce.
	for x := 0; x < w; x++ {
		pos := float64(x) * float64(len(hours)-1) / float64(w-1)
		i := int(pos)
		if i >= len(hours)-1 {
			i = len(hours) - 2
		}
		frac := pos - float64(i)
		temp := hours[i].Temp + (hours[i+1].Temp-hours[i].Temp)*frac
		y := h - 8 - int((temp-minT)/(maxT-minT)*float64(h-18))
		if y < 0 {
			y = 0
		}
		for yy := y; yy < h-2; yy++ {
			img.Set(x, yy, fill)
		}
	}
	for i := 0; i < len(hours)-1; i++ {
		x0, y0 := at(i)
		x1, y1 := at(i + 1)
		weatherLine(img, x0, y0, x1, y1, line, 2)
	}
	return ui.NewBitmap(img)
}

func weatherLine(img *image.RGBA, x0, y0, x1, y1 int, c color.NRGBA, width int) {
	dx := x1 - x0
	dy := y1 - y0
	steps := dx
	if dy < 0 {
		steps = -dy
	}
	if steps < 1 {
		steps = 1
	}
	for i := 0; i <= steps; i++ {
		x := x0 + dx*i/steps
		y := y0 + dy*i/steps
		for ox := -width / 2; ox <= width/2; ox++ {
			for oy := -width / 2; oy <= width/2; oy++ {
				if x+ox >= 0 && x+ox < img.Bounds().Dx() && y+oy >= 0 && y+oy < img.Bounds().Dy() {
					img.Set(x+ox, y+oy, c)
				}
			}
		}
	}
}
