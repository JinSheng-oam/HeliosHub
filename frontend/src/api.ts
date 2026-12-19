import { Events, Window } from '@wailsio/runtime';
import * as HeliosService from '../bindings/github.com/JinSheng-oam/HeliosHub/internal/app/heliosservice';
import type {
  AddGameRequest,
  AppSettings,
  AppStatus,
  DisplayInfo,
  Game,
  GameAutomation,
  PlatformStatus,
  PowerPlan,
  Preset,
  ScanResult,
  UpdateGameRequest,
  UpdateInfo,
} from './types';

type WailsGlobal = {
  _wails?: {
    invoke?: (req: unknown) => Promise<unknown>;
  };
  wails?: unknown;
};

export function isWailsRuntime(): boolean {
  const w = window as unknown as WailsGlobal;
  return typeof w._wails?.invoke === 'function' || Boolean(w.wails);
}

export const api = {
  getAppStatus: () => HeliosService.GetAppStatus() as unknown as Promise<AppStatus>,
  listDisplays: () => HeliosService.ListDisplays() as unknown as Promise<DisplayInfo[]>,
  togglePrimaryHDR: () => HeliosService.TogglePrimaryHDR() as unknown as Promise<DisplayInfo>,
  setDisplayHDR: (displayId: string, enable: boolean) =>
    HeliosService.SetDisplayHDR(displayId, enable) as unknown as Promise<DisplayInfo>,
  setTargetDisplay: (displayId: string) =>
    HeliosService.SetTargetDisplay(displayId) as unknown as Promise<AppSettings>,
  openHDRCalibration: () => HeliosService.OpenHDRCalibration(),
  identifyDisplays: () => HeliosService.IdentifyDisplays(),
  listPowerPlans: () => HeliosService.ListPowerPlans() as unknown as Promise<PowerPlan[]>,

  listGames: () => HeliosService.ListGames() as unknown as Promise<Game[]>,
  scanLibrary: () => HeliosService.ScanLibrary() as unknown as Promise<ScanResult>,
  browseExecutable: () => HeliosService.BrowseExecutable(),
  browseDirectory: () => HeliosService.BrowseDirectory(),
  browseImage: () => HeliosService.BrowseImage(),
  addGame: (req: AddGameRequest) =>
    HeliosService.AddGame(req as unknown as Parameters<typeof HeliosService.AddGame>[0]) as unknown as Promise<Game>,
  updateGame: (req: UpdateGameRequest) =>
    HeliosService.UpdateGame(
      req as unknown as Parameters<typeof HeliosService.UpdateGame>[0],
    ) as unknown as Promise<Game>,
  deleteGame: (id: string) => HeliosService.DeleteGame(id),
  launchGame: (id: string) => HeliosService.LaunchGame(id),
  createGameShortcut: (id: string) => HeliosService.CreateGameShortcut(id),
  restoreSystemState: () => HeliosService.RestoreSystemState(),
  listPlatforms: () => HeliosService.ListPlatforms() as unknown as Promise<PlatformStatus[]>,

  listPresets: () => HeliosService.ListPresets() as unknown as Promise<Preset[]>,
  savePreset: (p: Preset) =>
    HeliosService.SavePreset(
      p as unknown as Parameters<typeof HeliosService.SavePreset>[0],
    ) as unknown as Promise<Preset>,
  deletePreset: (id: string) => HeliosService.DeletePreset(id),
  syncPresetsToDisplay: () => HeliosService.SyncPresetsToDisplay() as unknown as Promise<Preset[]>,
  listGameAutomations: () =>
    HeliosService.ListGameAutomations() as unknown as Promise<GameAutomation[]>,
  linkGameToPreset: (gameId: string, presetId: string, enabled: boolean) =>
    HeliosService.LinkGameToPreset(gameId, presetId, enabled),
  toggleGameAutomation: (id: string, enabled: boolean) =>
    HeliosService.ToggleGameAutomation(id, enabled),
  deleteGameAutomation: (id: string) => HeliosService.DeleteGameAutomation(id),

  getSettings: () => HeliosService.GetSettings() as unknown as Promise<AppSettings>,
  saveSettings: (s: AppSettings) =>
    HeliosService.SaveSettings(
      s as unknown as Parameters<typeof HeliosService.SaveSettings>[0],
    ) as unknown as Promise<AppSettings>,
  addCustomGameDirectory: (dir: string) =>
    HeliosService.AddCustomGameDirectory(dir) as unknown as Promise<AppSettings>,
  removeCustomGameDirectory: (dir: string) =>
    HeliosService.RemoveCustomGameDirectory(dir) as unknown as Promise<AppSettings>,
  checkForUpdates: () => HeliosService.CheckForUpdates() as unknown as Promise<UpdateInfo>,
  getSystemProxy: () => HeliosService.GetSystemProxy() as unknown as Promise<string>,
  exportConfig: () => HeliosService.ExportConfig(),
  importConfig: () => HeliosService.ImportConfig(),
  downloadUpdate: (info: UpdateInfo) =>
    HeliosService.DownloadUpdate(
      info as unknown as Parameters<typeof HeliosService.DownloadUpdate>[0],
    ) as unknown as Promise<string>,
  installUpdateAndRestart: (filePath: string) => HeliosService.InstallUpdateAndRestart(filePath),
  confirmClose: (action: 'tray' | 'exit', remember: boolean) => HeliosService.ConfirmClose(action, remember),
  openURL: (url: string) => HeliosService.OpenURL(url),

  onEvent: (name: string, cb: (data: unknown) => void): (() => void) => {
    try {
      return Events.On(name, (ev) => cb(ev.data));
    } catch {
      return () => {};
    }
  },

  windowMinimize: () => {
    try {
      void Window.Minimise();
    } catch {
      // ignore in browser preview
    }
  },
  windowToggleMaximize: () => {
    try {
      void Window.ToggleMaximise();
    } catch {
      // ignore in browser preview
    }
  },
  windowClose: () => {
    try {
      void Window.Close();
    } catch {
      // ignore in browser preview
    }
  },
};

export function formatPowerPlan(name?: string): string {
  if (!name) return '平衡';
  const lower = name.trim().toLowerCase();
  if (lower === 'balanced' || lower === 'standard') return '平衡';
  if (lower === 'high performance') return '高性能';
  if (lower === 'ultimate performance') return '卓越性能';
  if (lower === 'power saver') return '节能';
  return name;
}

export function formatToneMapping(mode?: string): string {
  if (!mode) return '标准';
  if (mode.trim().toLowerCase() === 'standard') return '标准';
  return mode;
}

export function formatRelativeTime(iso?: string): string {
  if (!iso) return '从未游玩';
  const diffMs = Date.now() - new Date(iso).getTime();
  if (diffMs < 0) return '刚刚';
  const mins = Math.floor(diffMs / 60000);
  if (mins < 60) return `${Math.max(1, mins)} 分钟前`;
  const hrs = Math.floor(mins / 60);
  if (hrs < 24) return `${hrs} 小时前`;
  const days = Math.floor(hrs / 24);
  if (days === 1) return '昨天';
  if (days < 7) return `${days} 天前`;
  const wks = Math.floor(days / 7);
  return `${wks} 周前`;
}
