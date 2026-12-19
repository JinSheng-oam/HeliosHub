import React, { useEffect, useState } from 'react';
import {
  CheckCircle2,
  Download,
  ExternalLink,
  FolderPlus,
  Globe,
  Monitor,
  RefreshCw,
  RotateCw,
  Sun,
  Trash2,
  Upload,
} from 'lucide-react';
import type {
  AppSettings,
  DisplayInfo,
  PlatformStatus,
  SettingsTab,
  UpdateInfo,
  UpdateProgress,
} from '../types';
import { api, isWailsRuntime } from '../api';
import { Modal, Select, Toggle } from '../components/ui';

interface Props {
  currentVersion: string;
  displays: DisplayInfo[];
  platforms: PlatformStatus[];
  settings: AppSettings;
  onSaveSettings: (next: AppSettings) => Promise<void>;
  onNotify?: (msg: string, tone?: 'info' | 'error') => void;
  onConfigImported?: () => void;
  onSelectTargetDisplay: (displayId: string) => Promise<void>;
  onOpenHDRCalibration: () => Promise<void>;
  onIdentifyDisplays: () => Promise<void>;
  onAddCustomDir: () => Promise<void>;
  onRemoveCustomDir: (dir: string) => Promise<void>;
  onCheckUpdates: () => Promise<UpdateInfo>;
  onOpenURL: (url: string) => Promise<void>;
}

const subTabs: Array<{ id: SettingsTab; label: string }> = [
  { id: 'display', label: '显示与 HDR' },
  { id: 'automation', label: '自动化规则' },
  { id: 'platforms', label: '游戏库与平台' },
  { id: 'general', label: '通用' },
  { id: 'about', label: '关于' },
];

function renderInlineMd(text: string): React.ReactNode[] {
  const parts = text.split(/(\*\*[^*]+\*\*|`[^`]+`)/g);
  return parts.map((part, i) => {
    if (part.startsWith('**') && part.endsWith('**')) {
      return (
        <strong key={i} className="font-semibold text-slate-900">
          {part.slice(2, -2)}
        </strong>
      );
    }
    if (part.startsWith('`') && part.endsWith('`')) {
      return (
        <code
          key={i}
          className="rounded bg-slate-100 px-1 py-0.5 font-mono text-[10px] text-amber-800"
        >
          {part.slice(1, -1)}
        </code>
      );
    }
    return <span key={i}>{part}</span>;
  });
}

function renderReleaseNotes(md: string): React.ReactNode {
  const lines = md.split(/\r?\n/);
  return (
    <div className="space-y-1.5 text-[11px] leading-relaxed text-slate-600">
      {lines.map((raw, idx) => {
        const line = raw.trim();
        if (!line) return null;
        if (line.startsWith('### ')) {
          return (
            <div key={idx} className="pt-1 text-[11px] font-bold text-slate-800">
              {renderInlineMd(line.slice(4))}
            </div>
          );
        }
        if (line.startsWith('## ')) {
          return (
            <div key={idx} className="text-xs font-bold text-slate-900">
              {renderInlineMd(line.slice(3))}
            </div>
          );
        }
        if (line.startsWith('- ') || line.startsWith('* ')) {
          return (
            <div key={idx} className="flex items-start gap-2 pl-1">
              <span className="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-amber-400" />
              <div className="min-w-0 flex-1">{renderInlineMd(line.slice(2))}</div>
            </div>
          );
        }
        return <div key={idx}>{renderInlineMd(line)}</div>;
      })}
    </div>
  );
}

export function SettingsPage({
  currentVersion,
  displays,
  platforms,
  settings,
  onSaveSettings,
  onNotify,
  onConfigImported,
  onSelectTargetDisplay,
  onOpenHDRCalibration,
  onIdentifyDisplays,
  onAddCustomDir,
  onRemoveCustomDir,
  onCheckUpdates,
  onOpenURL,
}: Props) {
  const [tab, setTab] = useState<SettingsTab>('display');
  const [showTestHDR, setShowTestHDR] = useState(false);
  const [updateInfo, setUpdateInfo] = useState<UpdateInfo | null>(null);
  const [checkingUpdate, setCheckingUpdate] = useState(false);
  const [updateProgress, setUpdateProgress] = useState<UpdateProgress | null>(null);
  const [downloadedExe, setDownloadedExe] = useState<string>('');
  const [installing, setInstalling] = useState(false);
  const [systemProxy, setSystemProxy] = useState<string>('');
  const [customProxyDraft, setCustomProxyDraft] = useState<string>(settings.customProxyUrl ?? '');

  useEffect(() => {
    setCustomProxyDraft(settings.customProxyUrl ?? '');
  }, [settings.customProxyUrl]);

  useEffect(() => {
    if (!isWailsRuntime()) return;
    void api.getSystemProxy().then((p) => setSystemProxy(p || '')).catch(() => {});
    const unsub = api.onEvent('update:progress', (data) => {
      if (data && typeof data === 'object') {
        const p = data as UpdateProgress;
        setUpdateProgress(p);
        if (p.stage === 'ready' && p.filePath) {
          setDownloadedExe(p.filePath);
        }
      }
    });
    return () => unsub();
  }, []);

  const targetDisplay =
    displays.find((d) => d.deviceName === settings.targetDisplayId) ?? displays[0];

  function formatBytes(bytes?: number): string {
    if (!bytes || bytes <= 0) return '0 B';
    const units = ['B', 'KB', 'MB', 'GB'];
    let i = 0;
    let val = bytes;
    while (val >= 1024 && i < units.length - 1) {
      val /= 1024;
      i++;
    }
    return `${val.toFixed(i >= 2 ? 1 : 0)} ${units[i]}`;
  }

  async function handleCheckUpdates() {
    setCheckingUpdate(true);
    setUpdateProgress(null);
    setDownloadedExe('');
    try {
      if (isWailsRuntime()) {
        void api.getSystemProxy().then((p) => setSystemProxy(p || '')).catch(() => {});
      }
      const info = await onCheckUpdates();
      setUpdateInfo(info);
    } finally {
      setCheckingUpdate(false);
    }
  }

  async function handleDownloadUpdate() {
    if (!updateInfo) return;
    setUpdateProgress({
      stage: 'downloading',
      percent: 0,
      downloadedBytes: 0,
      totalBytes: updateInfo.assetSize ?? 0,
      speedBps: 0,
      message: '正在准备下载...',
    });
    try {
      const filePath = await api.downloadUpdate(updateInfo);
      if (filePath) setDownloadedExe(filePath);
    } catch (err) {
      setUpdateProgress({
        stage: 'error',
        percent: 0,
        downloadedBytes: 0,
        totalBytes: updateInfo.assetSize ?? 0,
        speedBps: 0,
        message: `下载失败：${String(err)}`,
      });
    }
  }

  async function handleInstallAndRestart() {
    const target = downloadedExe || updateProgress?.filePath;
    if (!target) return;
    setInstalling(true);
    try {
      await api.installUpdateAndRestart(target);
    } catch (err) {
      setInstalling(false);
      setUpdateProgress({
        stage: 'error',
        percent: 100,
        downloadedBytes: updateProgress?.downloadedBytes ?? 0,
        totalBytes: updateProgress?.totalBytes ?? 0,
        speedBps: 0,
        message: `安装启动失败：${String(err)}`,
      });
    }
  }

  return (
    <div className="flex flex-col gap-5 pb-4">
      {/* Header + Sub-tabs */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-2xl font-bold text-slate-900">设置</h1>
        <div className="flex flex-wrap items-center gap-1 rounded-xl border border-slate-200/80 bg-white/70 p-1">
          {subTabs.map((t) => (
            <button
              key={t.id}
              type="button"
              onClick={() => setTab(t.id)}
              className={`cursor-pointer rounded-lg px-3 py-1.5 text-xs font-medium transition ${
                tab === t.id
                  ? 'bg-amber-50 text-amber-700 shadow-sm ring-1 ring-amber-300/70'
                  : 'text-slate-500 hover:text-slate-800'
              }`}
            >
              {t.label}
            </button>
          ))}
        </div>
      </div>

      {/* Display & HDR */}
      {tab === 'display' && (
        <div className="glass-card rounded-2xl p-5">
          <h2 className="text-sm font-bold text-slate-900">已连接显示器与 HDR 状态</h2>
          <div className="mt-4 flex flex-wrap items-start gap-4 rounded-xl border border-slate-200/70 bg-slate-50/70 p-4">
            <div className="flex h-16 w-20 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br from-slate-800 to-slate-950 text-amber-400 shadow-inner">
              <Monitor className="h-8 w-8" />
            </div>
            <div className="min-w-[240px] flex-1">
              <div className="flex flex-wrap items-center gap-2">
                <div className="text-sm font-bold text-slate-900">
                  {targetDisplay ? `${targetDisplay.name}: ${targetDisplay.friendlyName}` : '未检测到显示器'}
                </div>
                {targetDisplay && (
                  <span
                    className={`inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-[11px] font-semibold ${
                      targetDisplay.hdrEnabled
                        ? 'bg-amber-100 text-amber-700'
                        : 'bg-slate-200 text-slate-600'
                    }`}
                  >
                    <Sun className="h-3 w-3" />
                    {targetDisplay.hdrEnabled
                      ? `HDR 已开启${targetDisplay.peakNits ? ` (HDR${targetDisplay.peakNits})` : ''}`
                      : targetDisplay.hdrSupported
                        ? '支持 HDR（已关闭）'
                        : '仅支持 SDR'}
                  </span>
                )}
              </div>
              {targetDisplay && (
                <div className="mt-1.5 space-y-0.5 text-xs text-slate-600">
                  <div>
                    分辨率: {targetDisplay.width} × {targetDisplay.height} • 刷新率:{' '}
                    {targetDisplay.refreshRate}Hz • 色彩格式: {targetDisplay.colorFormat}
                  </div>
                  <div>
                    亮度: {targetDisplay.peakNits || targetDisplay.sdrWhiteNits} nits • 色彩空间:{' '}
                    {targetDisplay.colorSpace}
                  </div>
                </div>
              )}

              <div className="mt-4 flex flex-wrap gap-2">
                <button
                  type="button"
                  onClick={onOpenHDRCalibration}
                  className="cursor-pointer rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:border-amber-300 hover:text-amber-700"
                >
                  Windows HDR 校准
                </button>
                <button
                  type="button"
                  onClick={() => setShowTestHDR(true)}
                  className="cursor-pointer rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:border-amber-300 hover:text-amber-700"
                >
                  测试 HDR 显示
                </button>
                <button
                  type="button"
                  onClick={onIdentifyDisplays}
                  className="cursor-pointer rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:border-amber-300 hover:text-amber-700"
                >
                  识别显示器
                </button>
              </div>
            </div>
          </div>

          <div className="mt-4 flex flex-wrap items-center gap-3">
            <span className="text-xs font-medium text-slate-700">目标显示器：</span>
            <Select
              value={settings.targetDisplayId || targetDisplay?.deviceName || ''}
              onChange={(v) => onSelectTargetDisplay(v)}
              placeholder="未检测到可用显示器"
              className="min-w-[260px]"
              options={displays.map((d) => ({
                value: d.deviceName,
                label: `${d.name} — ${d.friendlyName} (${d.width}×${d.height} @ ${d.refreshRate}Hz)`,
              }))}
            />
          </div>
        </div>
      )}

      {/* Automation Rules */}
      {tab === 'automation' && (
        <div className="glass-card rounded-2xl p-5">
          <h2 className="text-sm font-bold text-slate-900">全局自动化与触发规则</h2>
          <div className="mt-4 divide-y divide-slate-200/70">
            <div className="flex items-center justify-between py-3">
              <div>
                <div className="text-xs font-semibold text-slate-900">启动游戏时自动开启 HDR</div>
                <div className="text-[11px] text-slate-500">启动支持 HDR 的游戏时自动打开目标显示器 HDR。</div>
              </div>
              <Toggle
                checked={settings.globalAutoHdr}
                onChange={(v) => onSaveSettings({ ...settings, globalAutoHdr: v })}
              />
            </div>

            <div className="flex items-center justify-between py-3">
              <div>
                <div className="text-xs font-semibold text-slate-900">退出游戏时自动恢复系统显示状态</div>
                <div className="text-[11px] text-slate-500">游戏完全退出后自动回滚 HDR、刷新率与电源计划。</div>
              </div>
              <Toggle
                checked={settings.restoreStateOnExit}
                onChange={(v) => onSaveSettings({ ...settings, restoreStateOnExit: v })}
              />
            </div>

            <div className="flex items-center justify-between py-3">
              <div>
                <div className="text-xs font-semibold text-slate-900">启动时自动切换电源计划</div>
                <div className="text-[11px] text-slate-500">当游戏未绑定预设时使用的默认 Windows 电源计划。</div>
              </div>
              <Select
                align="right"
                value={settings.autoSwitchPowerPlan}
                onChange={(v) => onSaveSettings({ ...settings, autoSwitchPowerPlan: v })}
                options={[
                  { value: 'Balanced', label: '平衡' },
                  { value: 'High Performance', label: '高性能' },
                  { value: 'Ultimate Performance', label: '卓越性能' },
                ]}
              />
            </div>

            <div className="flex items-center justify-between py-3">
              <div>
                <div className="text-xs font-semibold text-slate-900">自动匹配刷新率</div>
                <div className="text-[11px] text-slate-500">启动时自动切换为游戏预设指定的目标刷新率。</div>
              </div>
              <Toggle
                checked={settings.autoRefreshRateMatching}
                onChange={(v) => onSaveSettings({ ...settings, autoRefreshRateMatching: v })}
              />
            </div>

            <div className="flex items-center justify-between py-3">
              <div>
                <div className="text-xs font-semibold text-slate-900">后台进程监控 Hook</div>
                <div className="text-[11px] text-slate-500">直接从 Steam / Epic / Xbox 启动游戏时自动触发规则。</div>
              </div>
              <Toggle
                checked={settings.processMonitoringHook}
                onChange={(v) => onSaveSettings({ ...settings, processMonitoringHook: v })}
              />
            </div>
          </div>
        </div>
      )}

      {/* Library & Platforms */}
      {tab === 'platforms' && (
        <div className="glass-card rounded-2xl p-5">
          <h2 className="text-sm font-bold text-slate-900">游戏库与平台集成</h2>
          <div className="mt-4 divide-y divide-slate-200/70">
            {platforms.map((p) => (
              <div key={p.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                <div>
                  <div className="flex items-center gap-2">
                    <span className="text-xs font-semibold text-slate-900">{p.name}</span>
                    <span
                      className={`rounded-full px-2 py-0.5 text-[10px] font-semibold ${
                        p.connected
                          ? 'bg-emerald-100 text-emerald-700'
                          : 'bg-slate-100 text-slate-500'
                      }`}
                    >
                      {p.connected ? '已连接' : '未连接'}
                    </span>
                    <span className="text-[11px] text-slate-500">• 发现 {p.gamesFound} 款游戏</span>
                  </div>
                  {p.statusNote && <div className="mt-0.5 text-[11px] text-slate-400">{p.statusNote}</div>}
                </div>
                <div className="flex items-center gap-3">
                  <span className="text-[11px] text-slate-500">自动同步</span>
                  <Toggle
                    size="sm"
                    checked={Boolean(settings.platformAutoSync?.[p.id])}
                    onChange={(v) =>
                      onSaveSettings({
                        ...settings,
                        platformAutoSync: { ...(settings.platformAutoSync ?? {}), [p.id]: v },
                      })
                    }
                  />
                </div>
              </div>
            ))}
          </div>

          <div className="mt-5 border-t border-slate-200/70 pt-4">
            <div className="mb-2 flex items-center justify-between">
              <h3 className="text-xs font-semibold text-slate-800">自定义游戏目录</h3>
              <button
                type="button"
                onClick={onAddCustomDir}
                className="inline-flex cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:border-amber-300 hover:text-amber-700"
              >
                <FolderPlus className="h-3.5 w-3.5" />
                添加自定义游戏目录
              </button>
            </div>
            {settings.customGameDirectories.length === 0 ? (
              <p className="text-xs text-slate-400">尚未添加自定义游戏目录。</p>
            ) : (
              <div className="space-y-1.5">
                {settings.customGameDirectories.map((dir) => (
                  <div
                    key={dir}
                    className="flex items-center justify-between rounded-xl bg-slate-50 px-3 py-2 text-xs text-slate-700"
                  >
                    <span className="truncate">{dir}</span>
                    <button
                      type="button"
                      onClick={() => onRemoveCustomDir(dir)}
                      className="cursor-pointer text-slate-400 hover:text-rose-500"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      )}

      {/* General */}
      {tab === 'general' && (
        <div className="glass-card rounded-2xl p-5">
          <h2 className="text-sm font-bold text-slate-900">应用偏好设置</h2>
          <div className="mt-4 divide-y divide-slate-200/70">
            <div className="flex items-center justify-between py-3">
              <div>
                <div className="text-xs font-semibold text-slate-900">随 Windows 开机自启</div>
                <div className="text-[11px] text-slate-500">登录系统时自动启动 HeliosHub。</div>
              </div>
              <Toggle
                checked={settings.startWithWindows}
                onChange={(v) => onSaveSettings({ ...settings, startWithWindows: v })}
              />
            </div>

            <div className="flex items-center justify-between py-3">
              <div>
                <div className="text-xs font-semibold text-slate-900">点击关闭按钮时</div>
                <div className="text-[11px] text-slate-500">选择退出方式；缩小到托盘可保持后台监控与热键可用。</div>
              </div>
              <Select
                align="right"
                value={settings.closeAction || 'ask'}
                onChange={(v) =>
                  onSaveSettings({
                    ...settings,
                    closeAction: v as 'ask' | 'tray' | 'exit',
                    minimizeToTrayOnClose: v === 'tray',
                  })
                }
                options={[
                  { value: 'ask', label: '每次询问' },
                  { value: 'tray', label: '缩小到系统托盘' },
                  { value: 'exit', label: '直接退出程序' },
                ]}
              />
            </div>

            <div className="flex items-center justify-between py-3">
              <div>
                <div className="text-xs font-semibold text-slate-900">显示桌面通知</div>
                <div className="text-[11px] text-slate-500">HDR 或电源计划自动切换时弹出提示。</div>
              </div>
              <Toggle
                checked={settings.showDesktopNotifications}
                onChange={(v) => onSaveSettings({ ...settings, showDesktopNotifications: v })}
              />
            </div>

            <div className="flex items-center justify-between py-3">
              <div>
                <div className="text-xs font-semibold text-slate-900">全局 HDR 切换热键</div>
                <div className="text-[11px] text-slate-500">在任意界面一键切换目标显示器 HDR。</div>
              </div>
              <Select
                align="right"
                value={settings.globalHotkeyHdr}
                onChange={(v) => onSaveSettings({ ...settings, globalHotkeyHdr: v })}
                options={[
                  { value: 'Win + Alt + H', label: 'Win + Alt + H' },
                  { value: 'Ctrl + Alt + H', label: 'Ctrl + Alt + H' },
                  { value: 'Ctrl + Shift + H', label: 'Ctrl + Shift + H' },
                  { value: '', label: '已禁用' },
                ]}
              />
            </div>

            <div className="py-3">
              <div className="flex items-center justify-between gap-4">
                <div>
                  <div className="text-xs font-semibold text-slate-900">磨砂玻璃穿透桌面背景</div>
                  <div className="text-[11px] text-slate-500">
                    开启后调用 Windows 11 原生亚克力 / 云母材质，实时模糊透出软件底部的桌面壁纸与窗口色彩。
                  </div>
                </div>
                <Toggle
                  checked={settings.desktopBackdrop !== false}
                  onChange={(v) => onSaveSettings({ ...settings, desktopBackdrop: v })}
                />
              </div>
              {settings.desktopBackdrop !== false && (
                <div className="mt-2.5 flex flex-wrap gap-2">
                  {[
                    {
                      id: 'acrylic' as const,
                      title: '亚克力（强穿透）',
                      desc: '实时模糊透出桌面壁纸与底部窗口',
                    },
                    {
                      id: 'mica' as const,
                      title: '云母（柔和）',
                      desc: '柔和融合桌面壁纸主色调，更克制省电',
                    },
                  ].map((opt) => {
                    const active = (settings.backdropStyle ?? 'acrylic') === opt.id;
                    return (
                      <button
                        key={opt.id}
                        type="button"
                        onClick={() => onSaveSettings({ ...settings, backdropStyle: opt.id })}
                        className={`flex-1 min-w-[180px] cursor-pointer rounded-xl border px-3 py-2 text-left transition ${
                          active
                            ? 'border-amber-400 bg-amber-50/75 ring-2 ring-amber-400/20'
                            : 'border-slate-200/80 bg-white/70 hover:border-amber-300/70'
                        }`}
                      >
                        <div className="text-[11px] font-semibold text-slate-900">{opt.title}</div>
                        <div className="text-[10px] text-slate-500">{opt.desc}</div>
                      </button>
                    );
                  })}
                </div>
              )}
            </div>

            <div className="py-3">
              <div className="flex items-center justify-between">
                <div>
                  <div className="text-xs font-semibold text-slate-900">背景渐变与毛玻璃主题（实时渲染）</div>
                  <div className="text-[11px] text-slate-500">点击任意色卡，整个软件背景会立即实时渐变切换。</div>
                </div>
                <Select
                  align="right"
                  value={settings.appTheme === '浅色（毛玻璃）' ? '晨曦琥珀（默认）' : settings.appTheme}
                  onChange={(v) => onSaveSettings({ ...settings, appTheme: v })}
                  options={[
                    { value: '晨曦琥珀（默认）', label: '晨曦琥珀（默认）' },
                    { value: '冰川极光', label: '冰川极光' },
                    { value: '暮光樱霞', label: '暮光樱霞' },
                    { value: '纯净霜白', label: '纯净霜白' },
                  ]}
                />
              </div>
              <div className="mt-3 grid grid-cols-2 gap-2.5 sm:grid-cols-4">
                {[
                  {
                    value: '晨曦琥珀（默认）',
                    label: '晨曦琥珀',
                    desc: '参考图暖金 + 银雾',
                    swatch:
                      'radial-gradient(circle at 20% 20%, rgba(253,186,116,0.9), transparent 62%), radial-gradient(circle at 82% 28%, rgba(191,219,254,0.85), transparent 60%), linear-gradient(135deg, #fbf7f0, #e9eef6)',
                  },
                  {
                    value: '冰川极光',
                    label: '冰川极光',
                    desc: '清透冰蓝 + 淡紫',
                    swatch:
                      'radial-gradient(circle at 20% 20%, rgba(125,211,252,0.9), transparent 62%), radial-gradient(circle at 82% 28%, rgba(196,181,253,0.75), transparent 60%), linear-gradient(135deg, #f0f9ff, #e7eef8)',
                  },
                  {
                    value: '暮光樱霞',
                    label: '暮光樱霞',
                    desc: '柔粉桃曦 + 薰衣草',
                    swatch:
                      'radial-gradient(circle at 20% 20%, rgba(253,164,175,0.85), transparent 62%), radial-gradient(circle at 82% 28%, rgba(216,180,254,0.78), transparent 60%), linear-gradient(135deg, #fff5f5, #eceef7)',
                  },
                  {
                    value: '纯净霜白',
                    label: '纯净霜白',
                    desc: '极简冷白 + 柔灰',
                    swatch:
                      'radial-gradient(circle at 20% 20%, rgba(226,232,240,0.95), transparent 65%), linear-gradient(135deg, #f8fafc, #e2e8f0)',
                  },
                ].map((item) => {
                  const normalized =
                    settings.appTheme === '浅色（毛玻璃）' ? '晨曦琥珀（默认）' : settings.appTheme;
                  const active = normalized === item.value;
                  return (
                    <button
                      key={item.value}
                      type="button"
                      onClick={() => onSaveSettings({ ...settings, appTheme: item.value })}
                      className={`group cursor-pointer overflow-hidden rounded-xl border p-1.5 text-left transition ${
                        active
                          ? 'border-amber-400 bg-amber-50/70 ring-2 ring-amber-400/25'
                          : 'border-slate-200/80 bg-white/75 hover:border-amber-300/70'
                      }`}
                    >
                      <div
                        className="h-11 w-full rounded-lg border border-white/80 shadow-inner"
                        style={{ background: item.swatch }}
                      />
                      <div className="mt-1.5 px-0.5">
                        <div className="text-[11px] font-semibold text-slate-900">{item.label}</div>
                        <div className="text-[10px] text-slate-500">{item.desc}</div>
                      </div>
                    </button>
                  );
                })}
              </div>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-3 py-3">
              <div>
                <div className="text-xs font-semibold text-slate-900">配置备份与恢复</div>
                <div className="text-[11px] text-slate-500">将全部游戏参数、HDR 规则、预设与设置导出为 JSON 文件。</div>
              </div>
              <div className="flex items-center gap-2">
                <button
                  type="button"
                  onClick={async () => {
                    try {
                      const path = await api.exportConfig();
                      if (path) onNotify?.(`配置已导出至 ${path}`);
                    } catch (err) {
                      onNotify?.(`导出失败：${String(err)}`, 'error');
                    }
                  }}
                  className="inline-flex cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:border-amber-300 hover:text-amber-700"
                >
                  <Download className="h-3.5 w-3.5" />
                  导出配置
                </button>
                <button
                  type="button"
                  onClick={async () => {
                    try {
                      const msg = await api.importConfig();
                      if (msg) {
                        onNotify?.(msg);
                        onConfigImported?.();
                      }
                    } catch (err) {
                      onNotify?.(`导入失败：${String(err)}`, 'error');
                    }
                  }}
                  className="inline-flex cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:border-amber-300 hover:text-amber-700"
                >
                  <Upload className="h-3.5 w-3.5" />
                  导入配置
                </button>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* About & Auto-Update */}
      {tab === 'about' && (
        <div className="space-y-4">
          <div className="glass-card rounded-2xl p-5">
            <div className="flex flex-wrap items-center justify-between gap-4">
              <div>
                <h2 className="text-base font-bold text-slate-900">HeliosHub v{currentVersion}</h2>
                <p className="mt-1 text-xs text-slate-500">
                  轻量开源的 Windows HDR 与系统环境自动化游戏启动器（Wails v3 + Go + React）。
                </p>
              </div>
              <div className="flex items-center gap-2">
                <button
                  type="button"
                  onClick={handleCheckUpdates}
                  disabled={checkingUpdate || updateProgress?.stage === 'downloading' || updateProgress?.stage === 'extracting'}
                  className="inline-flex cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 transition hover:border-amber-300 hover:text-amber-700 disabled:opacity-50"
                >
                  <RefreshCw className={`h-3.5 w-3.5 ${checkingUpdate ? 'animate-spin' : ''}`} />
                  {checkingUpdate ? '正在检查...' : '检查更新'}
                </button>
                <button
                  type="button"
                  onClick={() => onOpenURL('https://github.com/JinSheng-oam/HeliosHub')}
                  className="inline-flex cursor-pointer items-center gap-1.5 rounded-xl bg-amber-500 px-3.5 py-2 text-xs font-semibold text-white transition hover:bg-amber-400"
                >
                  <ExternalLink className="h-3.5 w-3.5" />
                  GitHub
                </button>
              </div>
            </div>

            {/* Check result banner */}
            {updateInfo && (
              <div
                className={`mt-4 rounded-xl border p-4 ${
                  updateInfo.updateAvailable
                    ? 'border-amber-300/80 bg-amber-50/75'
                    : 'border-emerald-200/80 bg-emerald-50/60'
                }`}
              >
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div className="min-w-[200px] flex-1">
                    <div className="flex flex-wrap items-center gap-2">
                      {updateInfo.updateAvailable ? (
                        <span className="rounded-full bg-amber-500 px-2 py-0.5 text-[10px] font-bold text-white">
                          新版本 {updateInfo.latestVersion}
                        </span>
                      ) : (
                        <span className="inline-flex items-center gap-1 rounded-full bg-emerald-100 px-2 py-0.5 text-[10px] font-semibold text-emerald-700">
                          <CheckCircle2 className="h-3 w-3" />
                          已是最新
                        </span>
                      )}
                      {updateInfo.assetName && (
                        <span className="text-[11px] text-slate-600">
                          {updateInfo.assetName}
                          {updateInfo.assetSize ? ` • ${formatBytes(updateInfo.assetSize)}` : ''}
                        </span>
                      )}
                    </div>
                    <p className="mt-1.5 text-xs font-medium text-slate-800">{updateInfo.summary}</p>
                    <p className="mt-1 text-[10px] text-slate-500">
                      检查于 {updateInfo.checkedAt}
                      {updateInfo.proxyUsed ? ` • 网络通道：${updateInfo.proxyUsed}` : ''}
                    </p>
                    {updateInfo.updateAvailable && updateInfo.releaseNotes && (
                      <div className="mt-2.5 max-h-44 overflow-y-auto rounded-xl border border-amber-200/75 bg-white/85 px-3.5 py-2.5 shadow-inner">
                        {renderReleaseNotes(updateInfo.releaseNotes)}
                      </div>
                    )}
                  </div>

                  {updateInfo.updateAvailable && (
                    <div className="flex shrink-0 items-center gap-2">
                      {updateProgress?.stage === 'ready' ? (
                        <button
                          type="button"
                          onClick={handleInstallAndRestart}
                          disabled={installing}
                          className="inline-flex cursor-pointer items-center gap-1.5 rounded-xl bg-gradient-to-r from-amber-500 to-orange-500 px-4 py-2 text-xs font-bold text-white shadow-md shadow-amber-500/25 transition hover:brightness-105 disabled:opacity-60"
                        >
                          <RotateCw className={`h-3.5 w-3.5 ${installing ? 'animate-spin' : ''}`} />
                          {installing ? '正在重启安装...' : '立即重启并安装'}
                        </button>
                      ) : updateInfo.downloadUrl ? (
                        <button
                          type="button"
                          onClick={handleDownloadUpdate}
                          disabled={updateProgress?.stage === 'downloading' || updateProgress?.stage === 'extracting'}
                          className="inline-flex cursor-pointer items-center gap-1.5 rounded-xl bg-amber-500 px-4 py-2 text-xs font-bold text-white shadow-sm transition hover:bg-amber-400 disabled:opacity-60"
                        >
                          <Download className="h-3.5 w-3.5" />
                          {updateProgress?.stage === 'downloading'
                            ? '下载中...'
                            : updateProgress?.stage === 'extracting'
                              ? '解压中...'
                              : '下载并自动更新'}
                        </button>
                      ) : (
                        <button
                          type="button"
                          onClick={() => onOpenURL(updateInfo.releaseUrl)}
                          className="inline-flex cursor-pointer items-center gap-1.5 rounded-xl border border-amber-300 bg-white px-3.5 py-2 text-xs font-semibold text-amber-700 hover:bg-amber-50"
                        >
                          <ExternalLink className="h-3.5 w-3.5" />
                          前往 Release
                        </button>
                      )}
                    </div>
                  )}
                </div>

                {/* Progress bar */}
                {updateProgress && updateProgress.stage !== 'idle' && (
                  <div className="mt-3.5 space-y-1.5">
                    <div className="flex items-center justify-between text-[11px]">
                      <span
                        className={`font-medium ${
                          updateProgress.stage === 'error'
                            ? 'text-rose-600'
                            : updateProgress.stage === 'ready'
                              ? 'text-emerald-700'
                              : 'text-amber-800'
                        }`}
                      >
                        {updateProgress.message}
                      </span>
                      {updateProgress.stage !== 'error' && (
                        <span className="tabular-nums text-slate-600">
                          {updateProgress.percent.toFixed(1)}%
                          {updateProgress.totalBytes > 0
                            ? ` • ${formatBytes(updateProgress.downloadedBytes)} / ${formatBytes(updateProgress.totalBytes)}`
                            : updateProgress.downloadedBytes > 0
                              ? ` • ${formatBytes(updateProgress.downloadedBytes)}`
                              : ''}
                          {updateProgress.stage === 'downloading' && updateProgress.speedBps > 0
                            ? ` • ${formatBytes(updateProgress.speedBps)}/s`
                            : ''}
                        </span>
                      )}
                    </div>
                    <div className="relative h-2.5 w-full overflow-hidden rounded-full bg-white/85 ring-1 ring-amber-200/70">
                      <div
                        className={`h-full rounded-full transition-all duration-150 ${
                          updateProgress.stage === 'error'
                            ? 'bg-rose-500'
                            : updateProgress.stage === 'ready'
                              ? 'bg-gradient-to-r from-emerald-400 to-emerald-500'
                              : 'bg-gradient-to-r from-amber-400 via-amber-500 to-orange-400 shadow-[0_0_12px_rgba(245,158,11,0.55)]'
                        }`}
                        style={{
                          width: `${Math.max(
                            updateProgress.stage === 'downloading' ? 3 : 0,
                            Math.min(100, updateProgress.percent),
                          )}%`,
                        }}
                      />
                    </div>
                  </div>
                )}
              </div>
            )}
          </div>

          {/* Update & Proxy settings card */}
          <div className="glass-card rounded-2xl p-5">
            <div className="flex items-center gap-2">
              <Globe className="h-4 w-4 text-amber-500" />
              <h3 className="text-sm font-bold text-slate-900">更新与网络代理设置</h3>
            </div>
            <div className="mt-3 divide-y divide-slate-200/70">
              <div className="flex items-center justify-between py-3">
                <div>
                  <div className="text-xs font-semibold text-slate-900">启动时自动检查更新</div>
                  <div className="text-[11px] text-slate-500">每次打开软件后在后台静默检查 GitHub 新版本。</div>
                </div>
                <Toggle
                  checked={settings.autoCheckUpdates !== false}
                  onChange={(v) => onSaveSettings({ ...settings, autoCheckUpdates: v })}
                />
              </div>

              <div className="py-3">
                <div className="text-xs font-semibold text-slate-900">检查与下载代理</div>
                <div className="mt-0.5 text-[11px] text-slate-500">
                  默认跟随 Windows 系统代理；若使用自定义代理端口可在此指定。
                </div>
                <div className="mt-2.5 grid grid-cols-1 gap-2 sm:grid-cols-3">
                  {[
                    {
                      id: 'system' as const,
                      title: '跟随系统代理（默认）',
                      desc: systemProxy ? `当前：${systemProxy}` : '未检测到系统代理（将直连）',
                    },
                    {
                      id: 'direct' as const,
                      title: '直连（不使用代理）',
                      desc: '直接连接 GitHub API 与下载源',
                    },
                    {
                      id: 'custom' as const,
                      title: '自定义代理',
                      desc: '手动输入 HTTP / SOCKS5 地址',
                    },
                  ].map((opt) => {
                    const active = (settings.proxyMode ?? 'system') === opt.id;
                    return (
                      <button
                        key={opt.id}
                        type="button"
                        onClick={() => onSaveSettings({ ...settings, proxyMode: opt.id })}
                        className={`cursor-pointer rounded-xl border px-3 py-2 text-left transition ${
                          active
                            ? 'border-amber-400 bg-amber-50/75 ring-2 ring-amber-400/20'
                            : 'border-slate-200/80 bg-white/70 hover:border-amber-300/70'
                        }`}
                      >
                        <div className="text-[11px] font-semibold text-slate-900">{opt.title}</div>
                        <div className="truncate text-[10px] text-slate-500">{opt.desc}</div>
                      </button>
                    );
                  })}
                </div>

                {(settings.proxyMode ?? 'system') === 'custom' && (
                  <div className="mt-3 flex flex-wrap items-center gap-2">
                    <input
                      type="text"
                      value={customProxyDraft}
                      onChange={(e) => setCustomProxyDraft(e.target.value)}
                      placeholder="例如：http://127.0.0.1:7897"
                      className="min-w-[240px] flex-1 rounded-xl border border-slate-200 bg-white/90 px-3 py-1.5 text-xs text-slate-800 outline-none focus:border-amber-400"
                    />
                    <button
                      type="button"
                      onClick={() =>
                        onSaveSettings({ ...settings, customProxyUrl: customProxyDraft.trim() })
                      }
                      className="cursor-pointer rounded-xl bg-amber-500 px-3.5 py-1.5 text-xs font-semibold text-white hover:bg-amber-400"
                    >
                      保存代理
                    </button>
                  </div>
                )}
              </div>
            </div>
          </div>
        </div>
      )}

      {/* HDR Test Pattern Modal */}
      <Modal open={showTestHDR} title="HDR 显示测试图案" onClose={() => setShowTestHDR(false)} maxWidth="max-w-2xl">
        <div className="space-y-3">
          <div className="grid h-56 grid-cols-5 overflow-hidden rounded-xl border border-slate-200">
            <div className="bg-black" />
            <div className="bg-neutral-800" />
            <div className="bg-neutral-500" />
            <div className="bg-neutral-200" />
            <div className="bg-white" />
          </div>
          <div className="grid h-12 grid-cols-3 overflow-hidden rounded-xl">
            <div className="bg-red-600" />
            <div className="bg-green-600" />
            <div className="bg-blue-600" />
          </div>
          <p className="text-xs text-slate-500">
            可配合 Windows HDR 校准工具使用此灰阶与三原色测试图，检查高光过曝、暗部死黑与广色域对比度。
          </p>
        </div>
      </Modal>
    </div>
  );
}
