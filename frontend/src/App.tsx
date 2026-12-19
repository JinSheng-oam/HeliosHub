import { useCallback, useEffect, useState } from 'react';
import {
  Heart,
  LayoutGrid,
  Minus,
  RefreshCw,
  Search,
  Settings,
  Sliders,
  Square,
  X,
} from 'lucide-react';
import type {
  AddGameRequest,
  AppSettings,
  AppStatus,
  DisplayInfo,
  DisplayTuning,
  Game,
  GameAutomation,
  NavTab,
  PlatformStatus,
  Preset,
  UpdateGameRequest,
} from './types';
import { api, isWailsRuntime } from './api';
import { BrandLogo, Modal } from './components/ui';
import { LibraryPage } from './pages/LibraryPage';
import { FavoritesPage } from './pages/FavoritesPage';
import { PresetsPage } from './pages/PresetsPage';
import { SettingsPage } from './pages/SettingsPage';

const defaultSettings: AppSettings = {
  targetDisplayId: '',
  globalAutoHdr: true,
  restoreStateOnExit: true,
  autoSwitchPowerPlan: 'Ultimate Performance',
  autoRefreshRateMatching: true,
  processMonitoringHook: true,
  exitRestoreDelaySec: 4,
  startWithWindows: false,
  minimizeToTrayOnClose: true,
  closeAction: 'ask',
  showDesktopNotifications: false,
  globalHotkeyHdr: 'Win + Alt + H',
  appTheme: '浅色（毛玻璃）',
  desktopBackdrop: true,
  backdropStyle: 'acrylic',
  proxyMode: 'system',
  customProxyUrl: '',
  autoCheckUpdates: true,
  customGameDirectories: [],
  platformAutoSync: { steam: true, epic: true, xbox: true, gog: false },
  displayTuning: {
    peakBrightnessNits: 1000,
    colorSaturation: 55,
    blackLevelLift: 10,
    toneCurveSharpness: 45,
    sdrWhiteLevelApplied: false,
    hardwareNote:
      '配置已保存在本地。Windows 公共 API 暂不开放任意显示器的 HDR 色调曲线、黑位或饱和度滑块，请使用 Windows HDR 校准工具生成 ICC 配置文件。',
  },
};

export default function App() {
  const [nav, setNav] = useState<NavTab>('library');
  const [search, setSearch] = useState('');
  const [displays, setDisplays] = useState<DisplayInfo[]>([]);
  const [games, setGames] = useState<Game[]>([]);
  const [presets, setPresets] = useState<Preset[]>([]);
  const [automations, setAutomations] = useState<GameAutomation[]>([]);
  const [platforms, setPlatforms] = useState<PlatformStatus[]>([]);
  const [settings, setSettings] = useState<AppSettings>(defaultSettings);
  const [status, setStatus] = useState<AppStatus>({
    connected: false,
    gamesReady: 0,
    windowsHdrState: '正在检测 Windows HDR 状态...',
    scanning: false,
  });
  const [toast, setToast] = useState<{ text: string; tone: 'info' | 'error' } | null>(null);
  const [availableUpdate, setAvailableUpdate] = useState<boolean>(false);
  const [showCloseModal, setShowCloseModal] = useState<boolean>(false);
  const [rememberCloseChoice, setRememberCloseChoice] = useState<boolean>(true);

  // Apply live glassmorphic theme & desktop backdrop attributes immediately
  useEffect(() => {
    const themeMap: Record<string, string> = {
      '浅色（毛玻璃）': 'amber',
      '晨曦琥珀（默认）': 'amber',
      '冰川极光': 'arctic',
      '暮光樱霞': 'sakura',
      '纯净霜白': 'frost',
    };
    const key = themeMap[settings.appTheme] ?? 'amber';
    document.documentElement.setAttribute('data-theme', key);
    document.documentElement.setAttribute(
      'data-backdrop',
      settings.desktopBackdrop !== false ? 'on' : 'off',
    );
    document.documentElement.setAttribute(
      'data-backdrop-style',
      settings.backdropStyle === 'mica' ? 'mica' : 'acrylic',
    );
  }, [settings.appTheme, settings.desktopBackdrop, settings.backdropStyle]);

  const cleanErr = (err: unknown): string => {
    const raw = err instanceof Error ? err.message : String(err ?? '');
    return raw.replace(/^(RuntimeError|Error):\s*/i, '').trim();
  };

  const showToast = useCallback((text: string, tone: 'info' | 'error' = 'info') => {
    setToast({ text, tone });
    window.setTimeout(
      () => setToast((cur) => (cur?.text === text ? null : cur)),
      tone === 'error' ? 5200 : 3200,
    );
  }, []);

  const refreshAll = useCallback(async () => {
    if (!isWailsRuntime()) {
      setStatus((s) => ({
        ...s,
        connected: false,
        windowsHdrState: '浏览器预览模式（请运行桌面客户端以启用 Win32 HDR 控制）',
      }));
      return;
    }
    try {
      const [st, disps, gs, ps, autos, plats, cfg] = await Promise.all([
        api.getAppStatus(),
        api.listDisplays(),
        api.listGames(),
        api.listPresets(),
        api.listGameAutomations(),
        api.listPlatforms(),
        api.getSettings(),
      ]);
      setStatus(st);
      setDisplays(disps ?? []);
      setGames(gs ?? []);
      setPresets(ps ?? []);
      setAutomations(autos ?? []);
      setPlatforms(plats ?? []);
      setSettings(cfg ?? defaultSettings);
    } catch (err) {
      showToast(`同步失败：${cleanErr(err)}`, 'error');
    }
  }, [showToast]);

  useEffect(() => {
    void refreshAll();
    if (!isWailsRuntime()) return;
    const unsubs = [
      api.onEvent('hdr:changed', () => void refreshAll()),
      api.onEvent('status:changed', (data) => {
        if (data && typeof data === 'object') setStatus(data as AppStatus);
      }),
      api.onEvent('game:state_changed', (data) => {
        const payload = data as { message?: string } | undefined;
        if (payload?.message) showToast(payload.message);
        void refreshAll();
      }),
      api.onEvent('library:scan_progress', (data) => {
        const payload = data as { scanning?: boolean; message?: string } | undefined;
        setStatus((prev) => ({
          ...prev,
          scanning: Boolean(payload?.scanning),
          scanMessage: payload?.message,
        }));
      }),
      api.onEvent('update:available', (data) => {
        const info = data as { latestVersion?: string } | undefined;
        setAvailableUpdate(true);
        if (info?.latestVersion) {
          showToast(`发现新版本 ${info.latestVersion}，可在「设置 → 关于」中一键更新`);
        }
      }),
      api.onEvent('app:confirm_close', () => {
        setRememberCloseChoice(true);
        setShowCloseModal(true);
      }),
      api.onEvent('hotkey:warning', (data) => {
        if (typeof data === 'string' && data) showToast(data, 'error');
      }),
    ];
    return () => unsubs.forEach((fn) => fn());
  }, [refreshAll, showToast]);

  const primaryDisplay =
    displays.find((d) => d.deviceName === settings.targetDisplayId) ?? displays[0];

  const handleToggleHDR = async () => {
    try {
      const updated = await api.togglePrimaryHDR();
      showToast(`已${updated.hdrEnabled ? '开启' : '关闭'} ${updated.friendlyName} 的 HDR`);
      await refreshAll();
    } catch (err) {
      showToast(cleanErr(err), 'error');
    }
  };

  const handleScanLibrary = async () => {
    try {
      setStatus((prev) => ({ ...prev, scanning: true }));
      const res = await api.scanLibrary();
      showToast(res.message);
      await refreshAll();
    } catch (err) {
      showToast(`扫描失败：${cleanErr(err)}`, 'error');
      setStatus((prev) => ({ ...prev, scanning: false }));
    }
  };

  const handleLaunch = async (gameId: string) => {
    try {
      await api.launchGame(gameId);
    } catch (err) {
      showToast(cleanErr(err), 'error');
    }
  };

  const handleAddGame = async (req: AddGameRequest) => {
    await api.addGame(req);
    showToast(`已添加「${req.title || '新游戏'}」到游戏库`);
    await refreshAll();
  };

  const handleUpdateGame = async (patch: UpdateGameRequest) => {
    await api.updateGame(patch);
    await refreshAll();
  };

  const handleDeleteGame = async (id: string) => {
    await api.deleteGame(id);
    showToast('已从游戏库移除');
    await refreshAll();
  };

  const handleSavePreset = async (p: Preset) => {
    await api.savePreset(p);
    await refreshAll();
  };

  const handleDeletePreset = async (id: string) => {
    await api.deletePreset(id);
    await refreshAll();
  };

  const handleLinkGame = async (gameId: string, presetId: string, enabled: boolean) => {
    await api.linkGameToPreset(gameId, presetId, enabled);
    await refreshAll();
  };

  const handleToggleAutomation = async (id: string, enabled: boolean) => {
    await api.toggleGameAutomation(id, enabled);
    await refreshAll();
  };

  const handleDeleteAutomation = async (id: string) => {
    await api.deleteGameAutomation(id);
    await refreshAll();
  };

  const handleSaveSettings = async (next: AppSettings) => {
    const saved = await api.saveSettings(next);
    setSettings(saved);
  };

  const handleSaveTuning = async (tuning: DisplayTuning) => {
    const next = { ...settings, displayTuning: tuning };
    setSettings(next);
    if (isWailsRuntime()) {
      await api.saveSettings(next);
    }
  };

  const handleAddCustomDir = async () => {
    const dir = await api.browseDirectory();
    if (!dir) return;
    const saved = await api.addCustomGameDirectory(dir);
    setSettings(saved);
    showToast('已添加自定义游戏目录');
  };

  const handleRemoveCustomDir = async (dir: string) => {
    const saved = await api.removeCustomGameDirectory(dir);
    setSettings(saved);
  };

  const navItems: Array<{ id: NavTab; label: string; icon: typeof LayoutGrid }> = [
    { id: 'library', label: '游戏库', icon: LayoutGrid },
    { id: 'favorites', label: '收藏', icon: Heart },
    { id: 'presets', label: '预设规则', icon: Sliders },
    { id: 'settings', label: '设置', icon: Settings },
  ];

  const ambientGlow = primaryDisplay?.hdrEnabled
    ? 'radial-gradient(640px circle at 76% 18%, rgba(251, 191, 36, 0.22), transparent 60%)'
    : 'radial-gradient(640px circle at 76% 18%, rgba(148, 163, 184, 0.14), transparent 60%)';

  return (
    <div className="app-shell relative flex h-screen w-screen overflow-hidden border border-white/55">
      {/* Subtle ambient glow responding to HDR state */}
      <div
        className="pointer-events-none fixed inset-0 -z-10 transition-all duration-700"
        style={{ background: ambientGlow }}
      />
      {/* Left Glassmorphic Sidebar */}
      <aside className="glass-sidebar flex w-[216px] shrink-0 flex-col justify-between p-4">
        <div>
          <div className="wails-drag mb-7 px-1 pt-1">
            <BrandLogo />
          </div>

          <nav className="space-y-1.5">
            {navItems.map((item) => {
              const Icon = item.icon;
              const active = nav === item.id;
              return (
                <button
                  key={item.id}
                  type="button"
                  onClick={() => setNav(item.id)}
                  className={`relative flex w-full cursor-pointer items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition ${
                    active
                      ? 'bg-amber-100/75 font-semibold text-slate-900 shadow-sm'
                      : 'text-slate-600 hover:bg-white/60 hover:text-slate-900'
                  }`}
                >
                  {active && (
                    <span className="absolute top-2 bottom-2 left-0 w-[3px] rounded-r-full bg-amber-500" />
                  )}
                  <Icon className={`h-4 w-4 ${active ? 'text-amber-500' : 'text-slate-400'}`} />
                  {item.label}
                  {item.id === 'settings' && availableUpdate && (
                    <span className="ml-auto h-2 w-2 rounded-full bg-amber-500 shadow-[0_0_6px_rgba(245,158,11,0.8)]" />
                  )}
                </button>
              );
            })}
          </nav>
        </div>

        <button
          type="button"
          onClick={handleScanLibrary}
          disabled={status.scanning}
          className="flex w-full cursor-pointer items-center justify-center gap-2 rounded-xl border border-slate-200/90 bg-white/80 py-2.5 text-xs font-semibold text-slate-700 shadow-sm transition hover:border-amber-300 hover:bg-white disabled:opacity-60"
        >
          <RefreshCw className={`h-3.5 w-3.5 ${status.scanning ? 'animate-spin text-amber-500' : ''}`} />
          {status.scanning ? '扫描中...' : '扫描游戏库'}
        </button>
      </aside>

      {/* Main Content Area */}
      <div className="flex min-w-0 flex-1 flex-col">
        {/* Top Global Bar */}
        <header className="wails-drag glass-topbar flex h-14 shrink-0 items-center justify-between gap-4 px-6">
          <div className="wails-no-drag relative w-full max-w-sm">
            <Search className="pointer-events-none absolute top-1/2 left-3.5 h-4 w-4 -translate-y-1/2 text-slate-400" />
            <input
              type="text"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="搜索游戏、预设规则..."
              className="w-full rounded-full border border-slate-200/80 bg-white/85 py-2 pr-4 pl-10 text-xs text-slate-800 placeholder-slate-400 outline-none transition focus:border-amber-400 focus:bg-white"
            />
          </div>

          <div className="wails-no-drag flex items-center gap-2.5">
            <button
              type="button"
              onClick={handleToggleHDR}
              className={`inline-flex cursor-pointer items-center gap-2 rounded-full px-3.5 py-1.5 text-xs font-bold transition ${
                primaryDisplay?.hdrEnabled
                  ? 'hdr-pill-on text-amber-900'
                  : 'border border-slate-200 bg-white/90 text-slate-600 hover:border-amber-300'
              }`}
              title="点击切换目标显示器 HDR 状态"
            >
              <span
                className={`h-2 w-2 rounded-full ${
                  primaryDisplay?.hdrEnabled
                    ? 'bg-amber-500 shadow-[0_0_8px_rgba(245,158,11,0.9)]'
                    : 'bg-slate-400'
                }`}
              />
              HDR: {primaryDisplay?.hdrEnabled ? '开' : '关'}
            </button>

            <div className="hidden rounded-full border border-slate-200/90 bg-white/85 px-3 py-1.5 text-xs font-medium text-slate-700 sm:block">
              {primaryDisplay
                ? `显示器 ${primaryDisplay.index}: ${primaryDisplay.width >= 3840 ? '4K' : `${primaryDisplay.height}p`}${primaryDisplay.hdrSupported ? ' HDR' : ''}`
                : '显示器 1'}
            </div>

            <div className="ml-1 flex items-center">
              <button
                type="button"
                onClick={() => api.windowMinimize()}
                className="cursor-pointer rounded-lg p-1.5 text-slate-500 hover:bg-slate-200/70"
                title="最小化"
              >
                <Minus className="h-3.5 w-3.5" />
              </button>
              <button
                type="button"
                onClick={() => api.windowToggleMaximize()}
                className="cursor-pointer rounded-lg p-1.5 text-slate-500 hover:bg-slate-200/70"
                title="最大化"
              >
                <Square className="h-3 w-3" />
              </button>
              <button
                type="button"
                onClick={() => api.windowClose()}
                className="cursor-pointer rounded-lg p-1.5 text-slate-500 hover:bg-rose-500 hover:text-white"
                title="关闭"
              >
                <X className="h-3.5 w-3.5" />
              </button>
            </div>
          </div>
        </header>

        {/* Scrollable Route Content */}
        <main className="flex-1 overflow-y-auto px-6 pt-4">
          {nav === 'library' && (
            <LibraryPage
              games={games}
              presets={presets}
              search={search}
              primaryDisplay={primaryDisplay}
              onLaunch={handleLaunch}
              onAddGame={handleAddGame}
              onBrowseExe={api.browseExecutable}
              onBrowseImage={api.browseImage}
              onUpdateGame={handleUpdateGame}
              onDeleteGame={handleDeleteGame}
              onCreateShortcut={async (id) => {
                try {
                  const lnk = await api.createGameShortcut(id);
                  const name = lnk ? lnk.split(/[\\/]/).pop() : '';
                  showToast(name ? `已创建桌面快捷方式：${name}` : '已创建桌面快捷方式');
                } catch (err) {
                  showToast(cleanErr(err), 'error');
                }
              }}
            />
          )}
          {nav === 'favorites' && (
            <FavoritesPage
              games={games}
              search={search}
              onLaunch={handleLaunch}
              onToggleFavorite={(id, next) => handleUpdateGame({ id, isFavorite: next })}
            />
          )}
          {nav === 'presets' && (
            <PresetsPage
              presets={presets}
              games={games}
              automations={automations}
              settings={settings}
              primaryDisplay={primaryDisplay}
              onSavePreset={handleSavePreset}
              onDeletePreset={handleDeletePreset}
              onSyncPresetsToDisplay={async () => {
                const updated = await api.syncPresetsToDisplay();
                setPresets(updated);
                showToast('已按当前显示器参数适配内置预设');
              }}
              onLinkGame={handleLinkGame}
              onToggleAutomation={handleToggleAutomation}
              onDeleteAutomation={handleDeleteAutomation}
              onSaveTuning={handleSaveTuning}
            />
          )}
          {nav === 'settings' && (
            <SettingsPage
              currentVersion={status.currentVersion || '1.2.4'}
              displays={displays}
              platforms={platforms}
              settings={settings}
              onSaveSettings={handleSaveSettings}
              onNotify={(msg, tone) => showToast(msg, tone)}
              onConfigImported={() => void refreshAll()}
              onSelectTargetDisplay={async (displayId) => {
                const saved = await api.setTargetDisplay(displayId);
                setSettings(saved);
                await refreshAll();
                showToast('已切换目标显示器，建议前往「预设规则」点击「适配当前显示器」');
              }}
              onOpenHDRCalibration={api.openHDRCalibration}
              onIdentifyDisplays={api.identifyDisplays}
              onAddCustomDir={handleAddCustomDir}
              onRemoveCustomDir={handleRemoveCustomDir}
              onCheckUpdates={api.checkForUpdates}
              onOpenURL={api.openURL}
            />
          )}
        </main>

        {/* Bottom Status Bar */}
        <footer className="glass-footer flex h-8 shrink-0 items-center justify-between px-6 text-[11px] text-slate-500">
          <div className="truncate whitespace-nowrap">
            {status.connected ? '已连接' : '预览模式'} • {status.gamesReady} 款游戏就绪 • {status.windowsHdrState}
            {status.activeGameTitle ? ` • 正在运行：${status.activeGameTitle}` : ''}
          </div>
          {status.activeGameTitle && (
            <button
              type="button"
              onClick={async () => {
                try {
                  await api.restoreSystemState();
                  showToast('已手动恢复系统显示状态');
                  await refreshAll();
                } catch (err) {
                  showToast(cleanErr(err), 'error');
                }
              }}
              className="shrink-0 cursor-pointer rounded-md border border-amber-300/80 bg-amber-50/90 px-2 py-0.5 text-[10px] font-semibold text-amber-800 hover:bg-amber-100"
            >
              恢复显示状态
            </button>
          )}
        </footer>
      </div>

      {/* Floating Glassmorphic Toast */}
      {toast && (
        <div
          role="status"
          className={`fixed right-5 bottom-11 z-50 flex max-w-md items-start gap-2.5 rounded-xl border px-3.5 py-2.5 text-xs shadow-lg backdrop-blur-xl transition ${
            toast.tone === 'error'
              ? 'border-rose-300/85 bg-rose-50/92 text-rose-800'
              : 'border-amber-300/80 bg-white/90 text-slate-800'
          }`}
        >
          <span
            className={`mt-1 h-2 w-2 shrink-0 rounded-full ${
              toast.tone === 'error' ? 'bg-rose-500' : 'bg-amber-500'
            }`}
          />
          <span className="leading-relaxed break-words">{toast.text}</span>
          <button
            type="button"
            onClick={() => setToast(null)}
            className="ml-1 shrink-0 cursor-pointer rounded p-0.5 text-slate-400 hover:bg-black/5 hover:text-slate-700"
            aria-label="关闭提示"
          >
            <X className="h-3.5 w-3.5" />
          </button>
        </div>
      )}

      {/* First-time Close Confirmation Modal */}
      <Modal
        open={showCloseModal}
        title="关闭 HeliosHub"
        onClose={() => setShowCloseModal(false)}
        maxWidth="max-w-md"
      >
        <div className="space-y-4">
          <p className="text-xs leading-relaxed text-slate-600">
            请选择点击关闭按钮时的默认行为。缩小到系统托盘后，后台进程监控与全局 HDR 切换热键将继续保持可用。
          </p>
          <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
            <button
              type="button"
              onClick={async () => {
                setShowCloseModal(false);
                if (rememberCloseChoice) {
                  setSettings((prev) => ({ ...prev, closeAction: 'tray', minimizeToTrayOnClose: true }));
                }
                await api.confirmClose('tray', rememberCloseChoice);
              }}
              className="cursor-pointer rounded-xl border border-amber-400 bg-amber-50/80 px-3.5 py-3 text-left transition hover:bg-amber-100/80"
            >
              <div className="text-xs font-bold text-amber-900">缩小到系统托盘</div>
              <div className="mt-0.5 text-[11px] text-amber-800/80">推荐，后台保持自动化监控</div>
            </button>
            <button
              type="button"
              onClick={async () => {
                setShowCloseModal(false);
                if (rememberCloseChoice) {
                  setSettings((prev) => ({ ...prev, closeAction: 'exit', minimizeToTrayOnClose: false }));
                }
                await api.confirmClose('exit', rememberCloseChoice);
              }}
              className="cursor-pointer rounded-xl border border-slate-200 bg-white/85 px-3.5 py-3 text-left transition hover:border-rose-300 hover:bg-rose-50/70"
            >
              <div className="text-xs font-bold text-slate-900">直接退出程序</div>
              <div className="mt-0.5 text-[11px] text-slate-500">停止监控并完全关闭应用</div>
            </button>
          </div>
          <label className="flex cursor-pointer items-center gap-2 text-xs text-slate-600 select-none">
            <input
              type="checkbox"
              checked={rememberCloseChoice}
              onChange={(e) => setRememberCloseChoice(e.target.checked)}
              className="h-3.5 w-3.5 rounded accent-amber-500"
            />
            记住我的选择（可在「设置 → 通用」中随时修改）
          </label>
        </div>
      </Modal>
    </div>
  );
}
