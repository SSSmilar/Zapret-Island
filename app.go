package main

import (
	"context"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"zapret-island/internal/autostart"
	"zapret-island/internal/config"
	"zapret-island/internal/desktopwatch"
	"zapret-island/internal/netcheck"
	"zapret-island/internal/runner"
	"zapret-island/internal/theme"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ValorantSnapshot bundles the 3 Valorant server ping stats and the general host stats.
type ValorantSnapshot struct {
	Valorant []netcheck.ValorantResult `json:"valorant"`
	General  netcheck.PingStats        `json:"general"`
}

// App binds backend services to the Wails v2 frontend.
type App struct {
	ctx       context.Context
	cfgStore  *config.Store
	runner    *runner.Manager
	watcher   *desktopwatch.Watcher
	tray      *desktopwatch.Tray
	checker   *netcheck.Checker
	results   *netcheck.ResultsStore
	bench     *netcheck.Benchmark
	stress    *netcheck.StressTester
	traffic   *netcheck.TrafficMonitor
	themeRes        *theme.Resolver
	autostartLaunch bool
	isVisible       atomic.Bool
	expanded        atomic.Bool
	ownHWND         atomic.Uintptr

	themeMu   sync.Mutex
	lastTheme theme.Info
}

type runnerController struct {
	mgr *runner.Manager
}

func (c runnerController) Start(fileName string) error {
	return c.mgr.Start(fileName)
}

func (c runnerController) Stop() error {
	return c.mgr.Stop()
}

func (c runnerController) ActiveFileName() string {
	st := c.mgr.GetStatus()
	if !st.Running {
		return ""
	}
	return st.FileName
}

func (c runnerController) IsRunning() bool {
	return c.mgr.GetStatus().Running
}

// NewApp constructs the root application controller.
func NewApp(autostartLaunch bool) *App {
	a := &App{
		autostartLaunch: autostartLaunch,
	}
	a.expanded.Store(!autostartLaunch)
	return a
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	a.cfgStore = config.NewStore(config.AppDir())
	cfg, _ := a.cfgStore.Load()

	a.results = netcheck.NewResultsStore(a.cfgStore.ResultsPath())
	_, _ = a.results.Load()

	a.checker = &netcheck.Checker{Cfg: a.cfgStore.Get}
	a.traffic = netcheck.NewTrafficMonitor()
	a.stress = &netcheck.StressTester{
		Cfg: a.cfgStore.Get,
		StrategyInfo: func() (string, bool) {
			if a.runner == nil {
				return "Zapret ВЫКЛ", false
			}
			st := a.runner.GetStatus()
			if !st.Running {
				return "Zapret ВЫКЛ", false
			}
			label := strings.TrimSpace(st.StrategyName)
			if label == "" {
				label = strings.TrimSuffix(st.FileName, filepath.Ext(st.FileName))
			}
			if label == "" {
				label = "Zapret ВКЛ"
			}
			return label, true
		},
		OnTick: func(snap netcheck.StressSnapshot) {
			if a.ctx != nil && (a.isVisible.Load() || !snap.Running) {
				runtime.EventsEmit(a.ctx, "valorant:stress_tick", snap)
			}
		},
	}
	a.themeRes = theme.NewResolver()
	a.setLastTheme(a.themeRes.Resolve(cfg.Theme))

	extraVars := map[string]string{}
	if strings.TrimSpace(cfg.GameFilter) != "" {
		extraVars["GameFilter"] = cfg.GameFilter
	}

	runner.CleanupLegacyRobloxFix(cfg.ZapretDir)
	a.runner = runner.NewManager(cfg.ZapretDir, extraVars)
	a.bench = &netcheck.Benchmark{
		Ctrl:  runnerController{mgr: a.runner},
		Check: a.checker.RunBenchmarkCheck,
		Store: a.results,
		OnProgress: func(p netcheck.Progress) {
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, "bench:progress", p)
			}
		},
		OnDone: func(s netcheck.BenchSummary) {
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, "bench:done", s)
				runtime.EventsEmit(a.ctx, "results:updated", a.results.Get())
			}
		},
	}
	a.runner.SetCallbacks(
		func(st runner.Status) {
			a.syncTrayStatus(st)
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, "runner:status", st)
			}
		},
		func(list []runner.Strategy) {
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, "strategies:updated", list)
			}
		},
	)

	a.tray = desktopwatch.NewTray(desktopwatch.TrayCallbacks{
		OnToggleShow: func() {
			if a.watcher == nil {
				return
			}
			a.watcher.SetManualVisible(!a.watcher.IsVisible())
		},
		OnToggleActive: func() {
			_ = a.ToggleActive()
		},
		OnSelectStrategy: func(fileName string) {
			_ = a.StartStrategy(fileName)
		},
		OnExit: func() {
			if a.ctx != nil {
				runtime.Quit(a.ctx)
			}
		},
		IsRunning: func() bool {
			return a.runner != nil && a.runner.GetStatus().Running
		},
		GetStrategies: func() []desktopwatch.TrayStrategyItem {
			if a.runner == nil {
				return nil
			}
			st := a.runner.GetStatus()
			list := a.runner.GetStrategies()
			items := make([]desktopwatch.TrayStrategyItem, 0, len(list))
			for _, s := range list {
				items = append(items, desktopwatch.TrayStrategyItem{
					Name:     s.Name,
					FileName: s.FileName,
					Active:   st.Running && strings.EqualFold(st.FileName, s.FileName),
				})
			}
			return items
		},
	})
	a.tray.Start()
	a.syncTrayStatus(a.runner.GetStatus())

	if a.autostartLaunch {
		go a.runAutostartBoot(ctx)
	}
}

func (a *App) domReady(ctx context.Context) {
	hwnd := desktopwatch.FindOwnWindow("Zapret Island")
	a.ownHWND.Store(hwnd)
	desktopwatch.ConfigurePopupWindow(hwnd)
	a.applyTaskbarVisibility()
	desktopwatch.ApplyWindowShape(hwnd, !a.expanded.Load(), 28)
	go func() {
		time.Sleep(100 * time.Millisecond)
		h := a.ensureOwnHWND()
		desktopwatch.ConfigurePopupWindow(h)
		desktopwatch.ApplyWindowShape(h, !a.expanded.Load(), 28)
		if a.ctx != nil && h != 0 {
			runtime.EventsEmit(a.ctx, "window:layout", desktopwatch.GetWindowLayout(h))
		}
	}()

	a.watcher = desktopwatch.NewWatcher(func(visible bool) {
		a.isVisible.Store(visible)
		if visible {
			if a.traffic != nil {
				a.traffic.Start(func(sample netcheck.TrafficSample) {
					if a.ctx != nil {
						runtime.EventsEmit(a.ctx, "net:traffic", sample)
					}
				})
			}
			a.syncWallpaperThemeIfChanged()
		} else if a.traffic != nil {
			a.traffic.Stop()
		}

		if a.ctx == nil {
			return
		}
		if visible {
			runtime.WindowShow(a.ctx)
			h := a.ensureOwnHWND()
			desktopwatch.ConfigurePopupWindow(h)
			a.applyTaskbarVisibility()
			desktopwatch.ApplyWindowShape(h, !a.expanded.Load(), 28)
			runtime.EventsEmit(a.ctx, "window:layout", desktopwatch.GetWindowLayout(h))
		} else {
			runtime.WindowHide(a.ctx)
		}
		runtime.EventsEmit(a.ctx, "visibility:changed", visible)
	})
	a.watcher.SetOwnHWND(hwnd)
	a.watcher.SetLayoutCallback(func(l desktopwatch.WindowLayout) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "window:layout", l)
		}
	})
	a.watcher.Start()
}

func (a *App) beforeClose(ctx context.Context) bool {
	return false
}

func (a *App) shutdown(ctx context.Context) {
	if a.stress != nil {
		a.stress.Stop()
	}
	if a.bench != nil {
		a.bench.Cancel()
	}
	if a.traffic != nil {
		a.traffic.Stop()
	}
	if a.watcher != nil {
		a.watcher.Stop()
	}
	if a.tray != nil {
		a.tray.Stop()
	}
	if a.runner != nil {
		_ = a.runner.Close()
	}
}

func (a *App) syncTrayStatus(st runner.Status) {
	if a.tray == nil {
		return
	}
	switch {
	case st.Running && st.WinDivert.Running:
		a.tray.SetStatus(desktopwatch.TrayStatusOK, fmt.Sprintf("Zapret Island — %s (PID %d)", st.StrategyName, st.PID))
	case st.Running:
		a.tray.SetStatus(desktopwatch.TrayStatusWarn, fmt.Sprintf("Zapret Island — %s (инициализация)", st.StrategyName))
	case st.LastError != "":
		a.tray.SetStatus(desktopwatch.TrayStatusWarn, "Zapret Island — ошибка запуска")
	default:
		a.tray.SetStatus(desktopwatch.TrayStatusOff, "Zapret Island — остановлен")
	}
}

// GetConfig returns the current portable configuration.
func (a *App) GetConfig() config.Config {
	return a.cfgStore.Get()
}

// SaveConfig persists configuration changes and refreshes strategy directory if changed.
func (a *App) SaveConfig(cfg config.Config) error {
	prev := a.cfgStore.Get()
	if err := a.cfgStore.Save(cfg); err != nil {
		return err
	}
	if a.runner != nil && (!strings.EqualFold(prev.ZapretDir, cfg.ZapretDir) || prev.GameFilter != cfg.GameFilter) {
		runner.CleanupLegacyRobloxFix(cfg.ZapretDir)
		extra := map[string]string{}
		if strings.TrimSpace(cfg.GameFilter) != "" {
			extra["GameFilter"] = cfg.GameFilter
		}
		_, _ = a.runner.UpdateDir(cfg.ZapretDir, extra)
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "tweaks:updated", a.GetTweaksStatus())
		}
	}
	return nil
}

// GetStrategies returns all dynamically discovered winws.exe strategies.
func (a *App) GetStrategies() []runner.Strategy {
	if a.runner == nil {
		return nil
	}
	return a.runner.GetStrategies()
}

// RescanStrategies rescans zapret_dir for .bat strategies.
func (a *App) RescanStrategies() ([]runner.Strategy, error) {
	if a.runner == nil {
		return nil, fmt.Errorf("runner not initialized")
	}
	return a.runner.Rescan()
}

// StartStrategy stops any running winws.exe and starts the specified .bat strategy.
func (a *App) StartStrategy(fileName string) error {
	if a.runner == nil {
		return fmt.Errorf("runner not initialized")
	}
	if err := a.runner.Start(fileName); err != nil {
		return err
	}
	cfg := a.cfgStore.Get()
	cfg.LastStrategy = fileName
	_ = a.cfgStore.Save(cfg)
	return nil
}

// StopStrategy terminates the active winws.exe Job Object.
func (a *App) StopStrategy() error {
	if a.runner == nil {
		return nil
	}
	return a.runner.Stop()
}

// ToggleActive toggles winws.exe on or off using last_strategy (or the first discovered strategy).
func (a *App) ToggleActive() error {
	if a.runner == nil {
		return fmt.Errorf("runner not initialized")
	}
	st := a.runner.GetStatus()
	if st.Running {
		return a.runner.Stop()
	}

	target := a.cfgStore.Get().LastStrategy
	if target == "" {
		list := a.runner.GetStrategies()
		if len(list) == 0 {
			return fmt.Errorf("no strategies found in %s", a.cfgStore.Get().ZapretDir)
		}
		target = list[0].FileName
	}
	return a.StartStrategy(target)
}

// GetRunnerStatus returns live winws.exe + WinDivert SCM status.
func (a *App) GetRunnerStatus() runner.Status {
	if a.runner == nil {
		return runner.Status{WinDivert: runner.QueryWinDivertStatus()}
	}
	return a.runner.GetStatus()
}

// GetWinDivertStatus queries Windows SCM directly for WinDivert driver state.
func (a *App) GetWinDivertStatus() runner.WinDivertStatus {
	return runner.QueryWinDivertStatus()
}

// IsWidgetVisible reports whether the widget is currently shown on the desktop.
func (a *App) IsWidgetVisible() bool {
	return a.isVisible.Load()
}

// IsInitialExpanded reports whether the UI should boot expanded (false when launched via --autostart).
func (a *App) IsInitialExpanded() bool {
	return a.expanded.Load()
}

// GetAutostartMode returns the configured Windows Task Scheduler autostart mode.
func (a *App) GetAutostartMode() string {
	if a.cfgStore == nil {
		return config.AutostartOff
	}
	return a.cfgStore.Get().AutostartMode
}

// SetAutostartMode updates the ZapretIsland Task Scheduler task and persists autostart_mode.
func (a *App) SetAutostartMode(mode string) (string, error) {
	if a.cfgStore == nil {
		return config.AutostartOff, fmt.Errorf("config not initialized")
	}
	mode = strings.TrimSpace(mode)
	switch mode {
	case config.AutostartOff, config.AutostartLast, config.AutostartBest:
	default:
		return a.cfgStore.Get().AutostartMode, fmt.Errorf("неизвестный режим автозапуска: %s", mode)
	}

	if mode == config.AutostartOff {
		if err := autostart.Disable(); err != nil {
			return a.cfgStore.Get().AutostartMode, err
		}
	} else {
		if err := autostart.Enable(""); err != nil {
			return a.cfgStore.Get().AutostartMode, err
		}
	}

	cfg := a.cfgStore.Get()
	cfg.AutostartMode = mode
	cfg.AutoStart = mode != config.AutostartOff
	if err := a.cfgStore.Save(cfg); err != nil {
		return cfg.AutostartMode, err
	}
	return mode, nil
}

func (a *App) runAutostartBoot(ctx context.Context) {
	if a.cfgStore == nil || a.runner == nil {
		return
	}
	mode := a.cfgStore.Get().AutostartMode
	if mode == config.AutostartOff {
		return
	}

	if !waitForNetworkReady(ctx, 20*time.Second) {
		return
	}

	cfg := a.cfgStore.Get()
	strategies := a.runner.GetStrategies()
	if len(strategies) == 0 {
		return
	}

	switch mode {
	case config.AutostartLast:
		target := cfg.LastStrategy
		if _, ok := findStrategyByFile(strategies, target); !ok {
			target = strategies[0].FileName
		}
		_ = a.StartStrategy(target)

	case config.AutostartBest:
		if strat, ok := findStrategyByFile(strategies, cfg.LastStrategy); ok {
			if err := a.StartStrategy(strat.FileName); err == nil {
				select {
				case <-ctx.Done():
					return
				case <-time.After(1500 * time.Millisecond):
				}

				if a.checker != nil {
					rep := a.checker.RunBenchmarkCheck(ctx, strat.FileName)
					if ctx.Err() != nil {
						return
					}
					if a.results != nil {
						if err := a.results.Put(strat.FileName, strat.Name, rep); err == nil && a.ctx != nil {
							runtime.EventsEmit(a.ctx, "results:updated", a.results.Get())
						}
					}
					if isHealthyAutostartReport(rep) {
						return
					}
				}
			}
		}

		if a.bench == nil {
			return
		}
		files := make([]string, 0, len(strategies))
		for _, s := range strategies {
			files = append(files, s.FileName)
		}
		_ = a.bench.StartKeepBest(ctx, files, func(best string) {
			if best == "" || a.cfgStore == nil {
				return
			}
			c := a.cfgStore.Get()
			c.LastStrategy = best
			_ = a.cfgStore.Save(c)
		})
	}
}

func waitForNetworkReady(ctx context.Context, maxWait time.Duration) bool {
	deadline := time.Now().Add(maxWait)
	for {
		if ctx.Err() != nil {
			return false
		}
		conn, err := net.DialTimeout("tcp", "1.1.1.1:443", 1*time.Second)
		if err == nil {
			_ = conn.Close()
			return true
		}
		if time.Now().After(deadline) {
			return ctx.Err() == nil
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(1 * time.Second):
		}
	}
}

func findStrategyByFile(list []runner.Strategy, fileName string) (runner.Strategy, bool) {
	if strings.TrimSpace(fileName) == "" {
		return runner.Strategy{}, false
	}
	for _, s := range list {
		if strings.EqualFold(s.FileName, fileName) {
			return s, true
		}
	}
	return runner.Strategy{}, false
}

func isHealthyAutostartReport(rep netcheck.Report) bool {
	if rep.MaxScore <= 0 {
		return false
	}
	if float64(rep.Score)/float64(rep.MaxScore) < 0.90 {
		return false
	}
	if !serviceOKInReport(rep, "youtube", rep.YouTube.OK) {
		return false
	}
	if !serviceOKInReport(rep, "discord_web", rep.DiscordWeb.OK) || !rep.DiscordVoice.OK {
		return false
	}
	if !serviceOKInReport(rep, "spotify_web", true) || !serviceOKInReport(rep, "spotify_covers", true) {
		return false
	}
	return true
}

func serviceOKInReport(rep netcheck.Report, id string, fallback bool) bool {
	for _, s := range rep.Services {
		if s.ID == id {
			return s.OK
		}
	}
	return fallback
}

// CheckCurrent runs all parallel network checks for the currently active strategy (or raw connection).
func (a *App) CheckCurrent() (netcheck.Report, error) {
	if a.checker == nil {
		return netcheck.Report{}, fmt.Errorf("checker not initialized")
	}
	baseCtx := a.ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	ctx, cancel := context.WithTimeout(baseCtx, 15*time.Second)
	defer cancel()

	var stratFile, stratName string
	if a.runner != nil {
		st := a.runner.GetStatus()
		if st.Running {
			stratFile = st.FileName
			stratName = st.StrategyName
		}
	}

	rep := a.checker.RunFull(ctx, stratFile)
	if stratFile != "" && a.results != nil {
		if err := a.results.Put(stratFile, stratName, rep); err == nil && a.ctx != nil {
			runtime.EventsEmit(a.ctx, "results:updated", a.results.Get())
		}
	}
	return rep, nil
}

// MeasureValorant probes the 3 configured Valorant EU servers and the general ping host.
func (a *App) MeasureValorant() ValorantSnapshot {
	if a.checker == nil {
		return ValorantSnapshot{}
	}
	baseCtx := a.ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	ctx, cancel := context.WithTimeout(baseCtx, 15*time.Second)
	defer cancel()

	val, gen := a.checker.RunValorant(ctx)
	return ValorantSnapshot{
		Valorant: val,
		General:  gen,
	}
}

// StartValorantStress starts a 60s or 90s native ICMP stress test across the 3 Valorant servers.
func (a *App) StartValorantStress(durationSec int) error {
	if a.stress == nil {
		return fmt.Errorf("stress tester not initialized")
	}
	if durationSec >= 75 {
		durationSec = 90
	} else {
		durationSec = 60
	}
	baseCtx := a.ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	return a.stress.Start(baseCtx, durationSec)
}

// StopValorantStress cancels any running Valorant stress test.
func (a *App) StopValorantStress() {
	if a.stress != nil {
		a.stress.Stop()
	}
}

// GetValorantStressStatus returns the latest Valorant stress test snapshot.
func (a *App) GetValorantStressStatus() netcheck.StressSnapshot {
	if a.stress == nil {
		return netcheck.StressSnapshot{}
	}
	return a.stress.Status()
}

// StartBenchmark starts an automated sequential benchmark over all discovered .bat strategies.
func (a *App) StartBenchmark() error {
	if a.bench == nil || a.runner == nil {
		return fmt.Errorf("benchmark not initialized")
	}
	list := a.runner.GetStrategies()
	files := make([]string, 0, len(list))
	for _, s := range list {
		files = append(files, s.FileName)
	}
	baseCtx := a.ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	return a.bench.Start(baseCtx, files)
}

// StopBenchmark cancels an active benchmark run and restores the initial strategy.
func (a *App) StopBenchmark() {
	if a.bench != nil {
		a.bench.Cancel()
	}
}

// GetBenchmarkProgress returns the current automated benchmark progress.
func (a *App) GetBenchmarkProgress() netcheck.Progress {
	if a.bench == nil {
		return netcheck.Progress{}
	}
	return a.bench.Current()
}

// GetResults returns the persisted strategy benchmark and check results.
func (a *App) GetResults() netcheck.ResultsFile {
	if a.results == nil {
		return netcheck.ResultsFile{}
	}
	return a.results.Get()
}

// GetTheme resolves and returns the current dynamic accent and glass theme settings.
func (a *App) GetTheme() theme.Info {
	if a.themeRes == nil {
		return theme.Info{}
	}
	info := a.themeRes.Resolve(a.cfgStore.Get().Theme)
	a.setLastTheme(info)
	return info
}

// RefreshWallpaperTheme clears the wallpaper cache, re-extracts the dominant color, and emits theme:updated.
func (a *App) RefreshWallpaperTheme() theme.Info {
	if a.themeRes == nil {
		return theme.Info{}
	}
	a.themeRes.RefreshWallpaper()
	info := a.themeRes.Resolve(a.cfgStore.Get().Theme)
	a.setLastTheme(info)
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "theme:updated", info)
		if wp, err := a.themeRes.GetBlurredWallpaper(); err == nil {
			runtime.EventsEmit(a.ctx, "wallpaper:updated", wp)
		}
	}
	return info
}

// GetBlurredWallpaper returns the cached downscaled desktop wallpaper as a JPEG data URL.
func (a *App) GetBlurredWallpaper() string {
	if a.themeRes == nil {
		return ""
	}
	dataURL, err := a.themeRes.GetBlurredWallpaper()
	if err != nil {
		return ""
	}
	return dataURL
}

// GetWindowLayout returns DPI-aware logical coordinates of the window and its active monitor.
func (a *App) GetWindowLayout() desktopwatch.WindowLayout {
	return desktopwatch.GetWindowLayout(a.ensureOwnHWND())
}

// SaveTheme saves new theme settings to config.json, resolves the active theme, and emits theme:updated.
func (a *App) SaveTheme(t config.ThemeConfig) (theme.Info, error) {
	cfg := a.cfgStore.Get()
	cfg.Theme = t
	if err := a.cfgStore.Save(cfg); err != nil {
		return theme.Info{}, err
	}
	info := a.themeRes.Resolve(a.cfgStore.Get().Theme)
	a.setLastTheme(info)
	a.applyTaskbarVisibility()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "theme:updated", info)
	}
	return info, nil
}

func (a *App) setLastTheme(info theme.Info) {
	a.themeMu.Lock()
	a.lastTheme = info
	a.themeMu.Unlock()
}

func (a *App) syncWallpaperThemeIfChanged() {
	if a.themeRes == nil || a.cfgStore == nil {
		return
	}
	themeCfg := a.cfgStore.Get().Theme
	if themeCfg.Mode != "wallpaper" && themeCfg.Mode != "" {
		return
	}
	info := a.themeRes.Resolve(themeCfg)
	a.themeMu.Lock()
	changed := info.AccentHex != a.lastTheme.AccentHex || info.Source != a.lastTheme.Source
	if changed {
		a.lastTheme = info
	}
	a.themeMu.Unlock()

	if changed && a.ctx != nil {
		runtime.EventsEmit(a.ctx, "theme:updated", info)
	}
}

// SetIslandMode resizes the frameless window between pill (312x56) and card (420x540),
// keeping the top horizontal center anchored, clipping the window shape, and emitting layout.
func (a *App) SetIslandMode(expanded bool) {
	a.expanded.Store(expanded)
	if a.ctx == nil {
		return
	}
	targetW, targetH := 312, 56
	if expanded {
		targetW, targetH = 420, 540
	}
	curW, curH := runtime.WindowGetSize(a.ctx)
	x, y := runtime.WindowGetPosition(a.ctx)
	if curW != targetW || curH != targetH {
		newX := x + (curW-targetW)/2
		if newX < 0 {
			newX = 0
		}
		runtime.WindowSetSize(a.ctx, targetW, targetH)
		runtime.WindowSetPosition(a.ctx, newX, y)
	}
	if h := a.ensureOwnHWND(); h != 0 {
		desktopwatch.ApplyWindowShape(h, !expanded, 28)
		runtime.EventsEmit(a.ctx, "window:layout", desktopwatch.GetWindowLayout(h))
	}
}

// ApplyWindowShape clips the native HWND via CreateRoundRectRgn + SetWindowRgn.
func (a *App) ApplyWindowShape(isPill bool, radiusDIP int) {
	a.expanded.Store(!isPill)
	if h := a.ensureOwnHWND(); h != 0 {
		desktopwatch.ApplyWindowShape(h, isPill, radiusDIP)
	}
}

func (a *App) ensureOwnHWND() uintptr {
	hwnd := a.ownHWND.Load()
	if hwnd == 0 {
		hwnd = desktopwatch.FindOwnWindow("Zapret Island")
		if hwnd != 0 {
			a.ownHWND.Store(hwnd)
			if a.watcher != nil {
				a.watcher.SetOwnHWND(hwnd)
			}
		}
	}
	return hwnd
}

func (a *App) applyTaskbarVisibility() {
	hwnd := a.ensureOwnHWND()
	if hwnd == 0 {
		return
	}
	hideTaskbar := false
	if a.cfgStore != nil {
		hideTaskbar = a.cfgStore.Get().Theme.HideFromTaskbar
	}
	desktopwatch.SetHideFromTaskbar(hwnd, hideTaskbar)
	desktopwatch.ApplyWindowShape(hwnd, !a.expanded.Load(), 28)
}

// GetTweaksStatus returns whether the Spotify CDN fix and Game Filter are active.
func (a *App) GetTweaksStatus() runner.TweaksStatus {
	if a.cfgStore == nil {
		return runner.TweaksStatus{}
	}
	return runner.GetTweaksStatus(a.cfgStore.Get().ZapretDir)
}

// SetSpotifyFix toggles the marked Spotify & cover CDN domains block in the active hostlist
// and restarts the active winws process if one is running.
func (a *App) SetSpotifyFix(enabled bool) (runner.TweaksStatus, error) {
	if a.cfgStore == nil {
		return runner.TweaksStatus{}, fmt.Errorf("config not initialized")
	}
	zapDir := a.cfgStore.Get().ZapretDir
	if err := runner.SetSpotifyFix(zapDir, enabled); err != nil {
		return a.GetTweaksStatus(), err
	}
	st := a.GetTweaksStatus()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "tweaks:updated", st)
	}
	if a.runner != nil {
		rs := a.runner.GetStatus()
		if rs.Running && rs.FileName != "" {
			if err := a.runner.SwitchStrategy(rs.FileName); err != nil {
				return st, err
			}
		}
	}
	return st, nil
}

// SetGameFilter toggles utils/game_filter.enabled and GameFilter (1024-65535 vs 12),
// rescans .bat arguments, and restarts the active winws process if one is running.
func (a *App) SetGameFilter(enabled bool) (runner.TweaksStatus, error) {
	if a.cfgStore == nil {
		return runner.TweaksStatus{}, fmt.Errorf("config not initialized")
	}
	cfg := a.cfgStore.Get()
	if err := runner.SetGameFilter(cfg.ZapretDir, enabled); err != nil {
		return a.GetTweaksStatus(), err
	}

	gfVal := "12"
	if enabled {
		gfVal = "1024-65535"
	}
	cfg.GameFilter = gfVal
	_ = a.cfgStore.Save(cfg)

	if a.runner != nil {
		_, _ = a.runner.UpdateDir(cfg.ZapretDir, map[string]string{"GameFilter": gfVal})
	}
	st := a.GetTweaksStatus()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "tweaks:updated", st)
	}
	if a.runner != nil {
		rs := a.runner.GetStatus()
		if rs.Running && rs.FileName != "" {
			if err := a.runner.SwitchStrategy(rs.FileName); err != nil {
				return st, err
			}
		}
	}
	return st, nil
}

// TestStrategy temporarily switches to fileName (without overwriting LastStrategy),
// runs a full network check, saves the result to results.json, and restores the prior state.
func (a *App) TestStrategy(fileName string) (netcheck.Report, error) {
	if a.runner == nil || a.checker == nil {
		return netcheck.Report{}, fmt.Errorf("runner or checker not initialized")
	}
	if a.bench != nil && a.bench.IsRunning() {
		return netcheck.Report{}, fmt.Errorf("benchmark is running")
	}

	st := a.runner.GetStatus()
	if st.Running && strings.EqualFold(st.FileName, fileName) {
		return a.CheckCurrent()
	}

	wasRunning := st.Running
	prevFile := st.FileName

	if err := a.runner.Stop(); err != nil {
		return netcheck.Report{}, err
	}
	time.Sleep(400 * time.Millisecond)

	if err := a.runner.Start(fileName); err != nil {
		if wasRunning && prevFile != "" {
			time.Sleep(400 * time.Millisecond)
			_ = a.runner.Start(prevFile)
		}
		return netcheck.Report{}, err
	}
	time.Sleep(1500 * time.Millisecond)

	baseCtx := a.ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	ctx, cancel := context.WithTimeout(baseCtx, 15*time.Second)
	defer cancel()

	rep := a.checker.RunFull(ctx, fileName)
	stratName := strings.TrimSuffix(fileName, filepath.Ext(fileName))
	if strat, ok := a.runner.FindStrategy(fileName); ok {
		stratName = strat.Name
	}
	if a.results != nil {
		if err := a.results.Put(fileName, stratName, rep); err == nil && a.ctx != nil {
			runtime.EventsEmit(a.ctx, "results:updated", a.results.Get())
		}
	}

	_ = a.runner.Stop()
	if wasRunning && prevFile != "" {
		time.Sleep(400 * time.Millisecond)
		_ = a.runner.Start(prevFile)
	}
	return rep, nil
}

// SelectZapretDir opens a native folder picker dialog and updates zapret_dir in config.json.
func (a *App) SelectZapretDir() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("window context not ready")
	}
	cfg := a.cfgStore.Get()
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Выберите папку Zapret",
		DefaultDirectory: cfg.ZapretDir,
	})
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(dir) == "" {
		return "", nil
	}
	cfg.ZapretDir = dir
	if err := a.SaveConfig(cfg); err != nil {
		return "", err
	}
	return dir, nil
}
