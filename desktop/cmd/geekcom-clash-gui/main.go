// geekcom-clash-gui is the Desktop Mode window: the welcome screen while there
// are no subscriptions, then connection, servers, routing mode and settings.
package main

import (
	_ "embed"
	"fmt"
	"image/color"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/skip2/go-qrcode"

	"geekcom-clash/internal/clashapi"
	"geekcom-clash/internal/config"
	"geekcom-clash/internal/service"
	"geekcom-clash/internal/sharelink"
	"geekcom-clash/internal/subscription"
	"geekcom-clash/internal/webimport"
)

//go:embed logo.png
var logoBytes []byte
var logoRes = fyne.NewStaticResource("logo.png", logoBytes)

type srv struct {
	name string
	ping int
}

func main() {
	// Fyne takes the Deck's small screen for a high density one and makes the
	// window almost twice as large, wider than the screen.
	os.Setenv("FYNE_DISABLE_DPI_DETECTION", "true")
	// The app id ties the window to geekcom-clash.desktop, or the taskbar shows a blank icon.
	a := app.NewWithID("geekcom-clash")
	loadLang()
	a.Settings().SetTheme(geekcomTheme{})
	w := a.NewWindow("Geekcom Clash")
	w.SetIcon(logoRes)
	w.Resize(fyne.NewSize(960, 640))

	var show func()
	stop := func() {}
	show = func() {
		stop()
		stop = func() {}
		c, _ := config.Load()
		if len(c.Subscriptions) == 0 {
			w.SetContent(buildWelcome(w, show))
			return
		}
		content, start, stopMain := buildMain(w, show)
		stop = stopMain
		w.SetContent(content)
		start()
	}
	show()
	// Fyne keeps a stale scroll layout when the window manager maximizes the
	// window at start; a resize by one pixel makes it lay out again.
	go func() {
		time.Sleep(600 * time.Millisecond)
		fyne.Do(func() {
			if sz := w.Canvas().Size(); sz.Width > 1 && sz.Height > 1 {
				w.Resize(sz.Subtract(fyne.NewSize(0, 1)))
				w.Resize(sz)
			}
		})
	}()
	w.ShowAndRun()
}

func logo(size float32) fyne.CanvasObject {
	img := canvas.NewImageFromResource(logoRes)
	img.FillMode = canvas.ImageFillContain
	return container.NewGridWrap(fyne.NewSize(size, size), img)
}

// page puts the header above and the links below the content of every screen.
func page(content fyne.CanvasObject, header ...fyne.CanvasObject) fyne.CanvasObject {
	top := container.NewHBox(container.NewCenter(logo(44)),
		container.NewCenter(newText("Geekcom Clash", cText, 22, true)), layout.NewSpacer())
	for _, o := range header {
		top.Add(container.NewCenter(o))
	}
	bottom := container.NewHBox(layout.NewSpacer(),
		link(tr("Новости", "News"), "https://t.me/geekcomdeck_news"),
		link(tr("Чат", "Chat"), "https://t.me/Geekcom_hub"),
		link("Boosty", "https://boosty.to/steamdecks"),
		container.NewCenter(newText(version(), cMuted, 14, false)))
	return pad(12, 16, container.NewBorder(top, bottom, nil, nil, pad(6, 0, content)))
}

func link(label, address string) fyne.CanvasObject {
	u, _ := url.Parse(address)
	return widget.NewHyperlink(label, u)
}

// version is what the deploy script wrote next to the executable.
func version() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	v, _ := os.ReadFile(filepath.Join(filepath.Dir(exe), ".deployed-version"))
	return strings.TrimSpace(string(v))
}

// ── No subscriptions yet ──
func buildWelcome(w fyne.Window, onChanged func()) fyne.CanvasObject {
	title := newText(tr("Добавьте подписку", "Add a subscription"), cText, 22, true)
	sub := newText(tr("Нужна ссылка от вашего VPN", "You need a link from your VPN provider"), cMuted, 15, false)
	title.Alignment, sub.Alignment = fyne.TextAlignCenter, fyne.TextAlignCenter
	return page(container.NewCenter(container.NewVBox(
		container.NewCenter(logo(96)), title, sub, pad(8, 0, addButtons(w, onChanged)))),
		langSwitch(onChanged))
}

func addButtons(w fyne.Window, onChanged func()) fyne.CanvasObject {
	paste := widget.NewButtonWithIcon(tr("Вставить ссылку", "Paste a link"), theme.ContentPasteIcon(),
		func() { askLink(w, onChanged) })
	paste.Importance = widget.HighImportance
	phone := widget.NewButtonWithIcon(tr("С телефона", "From a phone"), theme.ComputerIcon(),
		func() { phoneImport(w, onChanged) })
	return container.NewGridWithColumns(2, paste, phone)
}

// steamKeyboard opens or closes the on-screen keyboard. Without Steam running
// the steam:// link would start it, so ask first.
func steamKeyboard(action string) {
	go func() {
		if exec.Command("pgrep", "-x", "steam").Run() == nil {
			exec.Command("xdg-open", "steam://"+action+"/keyboard").Run()
		}
	}()
}

func askLink(w fyne.Window, onChanged func()) {
	entry := widget.NewMultiLineEntry()
	entry.Wrapping = fyne.TextWrapBreak
	entry.SetPlaceHolder("https://…  vless://…  ss://…  trojan://…  hysteria2://…")
	entry.SetMinRowsVisible(3)
	clip := strings.TrimSpace(fyne.CurrentApp().Clipboard().Content())
	if strings.HasPrefix(clip, "http") || sharelink.LooksLikeSharelink(clip) {
		entry.SetText(clip)
	}
	keyboard := widget.NewButton(tr("Показать клавиатуру", "Show keyboard"), func() {
		w.Canvas().Focus(entry)
		steamKeyboard("open")
	})
	d := dialog.NewCustomConfirm(tr("Ссылка на подписку", "Subscription link"), tr("Добавить", "Add"),
		tr("Отмена", "Cancel"), container.NewVBox(entry, keyboard), func(ok bool) {
			steamKeyboard("close")
			link := strings.TrimSpace(entry.Text)
			if !ok || link == "" {
				return
			}
			go func() {
				c, _ := config.Load()
				res, err := subscription.Add(link, c.Subscriptions)
				if err == nil {
					err = config.RegisterSub(res.Name, res.URL)
				}
				fyne.Do(func() {
					if err != nil {
						dialog.ShowError(err, w)
						return
					}
					onChanged()
				})
			}()
		}, w)
	d.Resize(fyne.NewSize(560, 280))
	d.Show()
	if entry.Text == "" {
		w.Canvas().Focus(entry)
		steamKeyboard("open")
	}
}

func phoneImport(w fyne.Window, onChanged func()) {
	var d dialog.Dialog
	address, stop, err := webimport.Start(func(string) {
		fyne.Do(func() {
			d.Hide()
			onChanged()
		})
	})
	if err != nil {
		dialog.ShowError(err, w)
		return
	}
	body := container.NewVBox(newText(tr("Откройте на телефоне и вставьте ссылку там:", "Open this on your phone and paste the link there:"), cMuted, 15, false))
	if png, err := qrcode.Encode(address, qrcode.Medium, 200); err == nil {
		img := canvas.NewImageFromResource(fyne.NewStaticResource("qr.png", png))
		img.FillMode = canvas.ImageFillContain
		body.Add(container.NewCenter(container.NewGridWrap(fyne.NewSize(180, 180), img)))
	}
	body.Add(container.NewCenter(newText(address, cText, 17, true)))
	d = dialog.NewCustom(tr("Добавить с телефона", "Add from a phone"), tr("Закрыть", "Close"), body, w)
	d.SetOnClosed(stop)
	d.Show()
}

// ── Settings ──
func buildSettings(w fyne.Window, back func()) fyne.CanvasObject {
	c, _ := config.Load()
	// Everything but autostart is read by the core when it starts.
	apply := func(key string, value any) {
		go func() {
			err := config.Set(key, value)
			if err == nil && service.IsActive() {
				err = service.Restart()
			}
			showError(w, err)
		}()
	}
	toggle := func(on bool, set func(bool)) fyne.CanvasObject {
		t := newToggleSwitch()
		t.On = on
		t.OnTap = func() {
			t.On = !t.On
			t.Refresh()
			set(t.On)
		}
		return t
	}

	modes := []string{"fake-ip", "redir-host"}
	var dns *segments
	dns = newSegments([]string{"Fake-IP", "Redir-Host"}, func(i int) {
		dns.Select(i)
		apply("enhanced_mode", modes[i])
	})
	dns.Select(slices.Index(modes, c.EnhancedMode))

	panel := widget.NewSelect([]string{"metacubexd", "yacd", "zashboard"}, nil)
	panel.PlaceHolder = tr("Выберите", "Choose")
	panel.SetSelected(c.Dashboard)
	panel.OnChanged = func(v string) { apply("dashboard", v) }
	open := widget.NewButton(tr("Открыть", "Open"), func() {
		if panel.Selected == "" || !service.IsActive() {
			dialog.ShowInformation(tr("Веб-панель", "Web panel"),
				tr("Выберите панель и включите VPN", "Choose a panel and turn the VPN on"), w)
			return
		}
		c, _ := config.Load()
		u, _ := url.Parse(fmt.Sprintf("http://127.0.0.1:%d/ui/%s/?hostname=127.0.0.1&port=%d&secret=%s",
			c.ControllerPort, panel.Selected, c.ControllerPort, url.QueryEscape(c.Secret)))
		fyne.CurrentApp().OpenURL(u)
	})

	body := column(
		row(tr("Включать VPN вместе с системой", "Turn the VPN on at startup"), toggle(c.Autostart, func(v bool) {
			go func() { showError(w, service.SetAutostart(v)) }()
		})),
		row(tr("Веб-панель", "Web panel"), container.NewHBox(panel, open)),
		row(tr("Веб-панель доступна из домашней сети", "Web panel is open to the home network"),
			toggle(c.AllowRemoteAccess, func(v bool) { apply("allow_remote_access", v) })),
		row(tr("Режим DNS", "DNS mode"), dns.box),
	)
	return page(body, langSwitch(func() { w.SetContent(buildSettings(w, back)) }),
		widget.NewButtonWithIcon(tr("Назад", "Back"), theme.NavigateBackIcon(), back))
}

func showError(w fyne.Window, err error) {
	if err != nil {
		fyne.Do(func() { dialog.ShowError(err, w) })
	}
}

// ── Main screen ──
func buildMain(w fyne.Window, onChanged func()) (content fyne.CanvasObject, start, stop func()) {
	api := clashapi.New()

	dot := canvas.NewCircle(cMuted)
	status := newText("", cText, 20, true)
	server := newText("", cMuted, 15, false)
	power := widget.NewButton("", nil)

	serverList := container.NewVBox()
	var servers []srv
	var current string
	var refresh, rebuildSubs func()
	subs := container.NewVBox()
	var shownSubs string

	rebuildServers := func() {
		serverList.Objects = nil
		for _, s := range servers {
			ping := newText("", cMuted, 14, false)
			if s.ping > 0 {
				ping.Text = fmt.Sprintf(tr("%d мс", "%d ms"), s.ping)
				ping.Color = cWarning
				if s.ping < 80 {
					ping.Color = cPositive
				}
			}
			r := newTapCard(container.NewBorder(nil, nil, newText(displayName(s.name), cText, 15, s.name == current), ping),
				rowFill(s.name == current), 10, 14)
			r.OnTap = func() {
				go func() {
					// While the core is off the choice waits in the config, see clashapi.ApplySaved.
					err := config.Set("current_node", s.name)
					if err == nil && service.IsActive() {
						err = api.Select(s.name)
					}
					showError(w, err)
					fyne.Do(refresh)
				}()
			}
			serverList.Add(r)
		}
		serverList.Refresh()
	}

	modes := []string{"rule", "global", "direct"}
	modeHint := newText("", cMuted, 14, false)
	mode := newSegments([]string{tr("Правила", "Rules"), tr("Всё через VPN", "Everything"), tr("Напрямую", "Direct")}, func(i int) {
		go func() {
			err := config.Set("mode", modes[i])
			if err == nil && service.IsActive() {
				err = api.SetMode(modes[i])
			}
			showError(w, err)
			fyne.Do(refresh)
		}()
	})
	hints := map[string]string{
		"rule":   tr("Что идёт через VPN, решают правила подписки", "The subscription rules decide what uses the VPN"),
		"global": tr("Весь трафик идёт через VPN", "All traffic uses the VPN"),
		"direct": tr("VPN не используется", "The VPN is not used"),
	}

	// Asking systemd and the core can block, so only the widgets are touched on the UI thread.
	refresh = func() {
		go func() {
			connected := service.IsActive()
			c, _ := config.Load()
			var g clashapi.GroupInfo
			if connected {
				g, _ = api.Servers()
			}
			if g.All == nil {
				g, _ = clashapi.SavedServers()
			}
			fyne.Do(func() {
				old := map[string]int{}
				for _, s := range servers {
					old[s.name] = s.ping
				}
				servers = nil
				for _, n := range g.All {
					servers = append(servers, srv{n, old[n]})
				}
				sort.SliceStable(servers, func(i, j int) bool {
					return servers[i].name == clashapi.AutoNode && servers[j].name != clashapi.AutoNode
				})
				current = g.Now
				if shown := fmt.Sprint(c.Current, c.Subscriptions); shown != shownSubs {
					shownSubs = shown
					rebuildSubs()
				}

				dot.FillColor = cMuted
				status.Text = tr("VPN выключен", "VPN is off")
				power.SetText(tr("Включить", "Turn on"))
				power.Importance = widget.HighImportance
				if connected {
					dot.FillColor = cPositive
					status.Text = tr("VPN включён", "VPN is on")
					power.SetText(tr("Выключить", "Turn off"))
					power.Importance = widget.MediumImportance
				}
				server.Text = displayName(g.Now)
				power.Enable()
				dot.Refresh()
				status.Refresh()
				server.Refresh()
				power.Refresh()
				mode.Select(slices.Index(modes, c.Mode))
				modeHint.Text = hints[c.Mode]
				modeHint.Refresh()
				rebuildServers()
			})
		}()
	}

	pingAll := func() {
		if !service.IsActive() {
			return
		}
		g, err := api.Servers()
		if err != nil {
			return
		}
		for _, n := range g.All {
			ping := api.Delay(n)
			fyne.Do(func() {
				if i := slices.IndexFunc(servers, func(s srv) bool { return s.name == n }); i >= 0 {
					servers[i].ping = ping
					rebuildServers()
				}
			})
		}
	}

	power.OnTapped = func() {
		power.Disable()
		status.Text = tr("Минутку…", "One moment…")
		status.Refresh()
		go func() {
			var err error
			if service.IsActive() {
				err = service.Stop()
			} else {
				err = service.Start()
			}
			showError(w, err)
			fyne.Do(refresh)
			pingAll()
		}()
	}

	changed := func() {
		shownSubs = ""
		refresh()
	}
	rebuildSubs = func() {
		c, _ := config.Load()
		names := make([]string, 0, len(c.Subscriptions))
		for n := range c.Subscriptions {
			names = append(names, n)
		}
		sort.Strings(names)
		subs.Objects = nil
		for _, name := range names {
			restartCurrent := func() error {
				if c, _ := config.Load(); c.Current == name && service.IsActive() {
					return service.Restart()
				}
				return nil
			}
			tools := container.NewHBox()
			if address := c.Subscriptions[name]; strings.HasPrefix(address, "http") {
				var update *widget.Button
				update = widget.NewButtonWithIcon("", theme.ViewRefreshIcon(), func() {
					update.Disable()
					go func() {
						err := subscription.Update(name, address)
						if err == nil {
							err = restartCurrent()
						}
						showError(w, err)
						fyne.Do(changed)
					}()
				})
				update.Importance = widget.LowImportance
				tools.Add(update)
			}
			del := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
				dialog.ShowCustomConfirm(tr("Удалить подписку?", "Delete the subscription?"), tr("Удалить", "Delete"),
					tr("Отмена", "Cancel"), widget.NewLabel(name), func(ok bool) {
						if !ok {
							return
						}
						go func() {
							err := config.RemoveSub(name)
							showError(w, err)
							c, _ := config.Load()
							if len(c.Subscriptions) == 0 {
								// Nothing is left to connect with.
								showError(w, service.Stop())
								fyne.Do(onChanged)
								return
							}
							if service.IsActive() {
								showError(w, service.Restart())
							}
							fyne.Do(changed)
						}()
					}, w)
			})
			del.Importance = widget.LowImportance
			tools.Add(del)
			r := newTapCard(container.NewBorder(nil, nil,
				container.NewCenter(newText(name, cText, 15, name == c.Current)), tools), rowFill(name == c.Current), 2, 14)
			r.OnTap = func() {
				go func() {
					err := config.SetCurrent(name)
					if err == nil {
						err = restartCurrent()
					}
					showError(w, err)
					fyne.Do(changed)
				}()
			}
			subs.Add(r)
		}
		subs.Refresh()
	}

	connection := card(container.NewBorder(nil, nil, nil,
		container.NewCenter(container.NewGridWrap(fyne.NewSize(150, 48), power)),
		container.NewVBox(container.NewHBox(container.NewCenter(container.NewGridWrap(fyne.NewSize(10, 10), dot)), status), server)))
	left := column(
		connection,
		card(container.NewVBox(newText(tr("Маршруты", "Routing"), cText, 17, true), mode.box, modeHint)),
		card(container.NewVBox(newText(tr("Подписки", "Subscriptions"), cText, 17, true), subs, addButtons(w, changed))),
	)
	ping := widget.NewButton(tr("Проверить", "Test"), func() { go pingAll() })
	right := card(container.NewBorder(
		container.NewBorder(nil, nil, container.NewCenter(newText(tr("Серверы", "Servers"), cText, 17, true)), ping),
		nil, nil, nil, container.NewVScroll(serverList)))

	var root fyne.CanvasObject
	settings := widget.NewButtonWithIcon(tr("Настройки", "Settings"), theme.SettingsIcon(), func() {
		w.SetContent(buildSettings(w, onChanged))
	})
	root = page(container.NewGridWithColumns(2, left, right), langSwitch(onChanged), settings)

	quit := make(chan struct{})
	start = func() {
		refresh()
		go pingAll()
		go func() {
			t := time.NewTicker(4 * time.Second)
			defer t.Stop()
			for {
				select {
				case <-quit:
					return
				case <-t.C:
					refresh()
				}
			}
		}()
	}
	return root, start, func() { close(quit) }
}

// ── helpers ──
func rowFill(selected bool) color.Color {
	if selected {
		return cSelected
	}
	return cBackground
}

func displayName(n string) string {
	if n == clashapi.AutoNode {
		return tr("Авто, самый быстрый", "Auto, the fastest")
	}
	return n
}
