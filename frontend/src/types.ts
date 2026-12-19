export interface DisplayMode {
  width: number;
  height: number;
  refreshRate: number;
}

export interface DisplayInfo {
  id: string;
  index: number;
  name: string;
  friendlyName: string;
  deviceName: string;
  isPrimary: boolean;
  width: number;
  height: number;
  refreshRate: number;
  bitsPerColor: number;
  colorFormat: string;
  colorSpace: string;
  peakNits: number;
  sdrWhiteNits: number;
  hdrSupported: boolean;
  hdrEnabled: boolean;
  supportedModes: DisplayMode[];
  availableRates: number[];
  statusMessage?: string;
}

export interface PowerPlan {
  guid: string;
  name: string;
  active: boolean;
}

export interface Game {
  id: string;
  title: string;
  executable: string;
  installDir: string;
  launchArgs: string;
  launchUri?: string;
  platform: string;
  platformAppId?: string;
  coverUrl?: string;
  heroUrl?: string;
  isFavorite: boolean;
  isInstalled: boolean;
  hdrSupport: string; // HDR | Auto HDR | SDR
  playtimeHours: number;
  lastPlayedAt?: string;
  processName?: string;
  presetId?: string;
  autoHdrEnabled?: boolean | null;
  targetRefresh?: number;
  targetPower?: string;
  isRunning: boolean;
  createdAt: string;
}

export interface Preset {
  id: string;
  name: string;
  icon: string;
  description: string;
  isDefault: boolean;
  isBuiltin: boolean;
  enabled: boolean;
  hdrEnabled: boolean;
  autoHdr: boolean;
  peakNits: number;
  toneMapping: string;
  colorTempK: number;
  blueLightFilter: boolean;
  resolution: string;
  refreshRate: number;
  powerPlan: string;
}

export interface GameAutomation {
  id: string;
  gameId: string;
  gameTitle: string;
  gamePlatform: string;
  presetId: string;
  presetName: string;
  enabled: boolean;
  autoHdr: boolean;
  hdrEnabled: boolean;
  refreshRate: number;
  powerPlan: string;
  peakNits: number;
}

export interface PlatformStatus {
  id: string;
  name: string;
  connected: boolean;
  gamesFound: number;
  autoSync: boolean;
  supportsOAuth: boolean;
  statusNote?: string;
}

export interface DisplayTuning {
  peakBrightnessNits: number;
  colorSaturation: number;
  blackLevelLift: number;
  toneCurveSharpness: number;
  sdrWhiteLevelApplied: boolean;
  hardwareNote: string;
}

export interface AppSettings {
  targetDisplayId: string;
  globalAutoHdr: boolean;
  restoreStateOnExit: boolean;
  autoSwitchPowerPlan: string;
  autoRefreshRateMatching: boolean;
  processMonitoringHook: boolean;
  exitRestoreDelaySec: number;
  startWithWindows: boolean;
  minimizeToTrayOnClose: boolean;
  closeAction: 'ask' | 'tray' | 'exit';
  showDesktopNotifications: boolean;
  globalHotkeyHdr: string;
  appTheme: string;
  desktopBackdrop: boolean;
  backdropStyle: 'acrylic' | 'mica';
  proxyMode: 'system' | 'direct' | 'custom';
  customProxyUrl: string;
  autoCheckUpdates: boolean;
  customGameDirectories: string[];
  platformAutoSync: Record<string, boolean>;
  displayTuning: DisplayTuning;
}

export interface AppStatus {
  currentVersion?: string;
  connected: boolean;
  gamesReady: number;
  windowsHdrState: string;
  activeGameTitle?: string;
  scanning: boolean;
  scanMessage?: string;
}

export interface ScanResult {
  totalFound: number;
  added: number;
  updated: number;
  byPlatform: Record<string, number>;
  message: string;
}

export interface UpdateInfo {
  currentVersion: string;
  latestVersion: string;
  updateAvailable: boolean;
  releaseUrl: string;
  downloadUrl?: string;
  assetName?: string;
  assetSize?: number;
  releaseNotes?: string;
  summary: string;
  checkedAt: string;
  proxyUsed?: string;
}

export interface UpdateProgress {
  stage: 'idle' | 'downloading' | 'extracting' | 'ready' | 'error';
  percent: number;
  downloadedBytes: number;
  totalBytes: number;
  speedBps: number;
  filePath?: string;
  message: string;
}

export interface AddGameRequest {
  title: string;
  executable: string;
  launchArgs: string;
  platform: string;
  hdrSupport: string;
  coverUrl: string;
  presetId: string;
}

export interface UpdateGameRequest {
  id: string;
  title?: string;
  launchArgs?: string;
  hdrSupport?: string;
  coverUrl?: string;
  processName?: string;
  isFavorite?: boolean;
  presetId?: string;
  autoHdrEnabled?: boolean;
  clearAutoHdr?: boolean;
  targetRefresh?: number;
  targetPower?: string;
}

export type NavTab = 'library' | 'favorites' | 'presets' | 'settings';
export type SettingsTab = 'display' | 'automation' | 'platforms' | 'general' | 'about';
