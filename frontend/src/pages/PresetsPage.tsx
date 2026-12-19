import React, { useMemo, useState } from 'react';
import { Columns2, Monitor, Moon, Pencil, Plus, RefreshCw, Sliders, Sun, Trash2, Zap } from 'lucide-react';
import type { AppSettings, DisplayInfo, DisplayTuning, Game, GameAutomation, Preset } from '../types';
import { formatPowerPlan, formatToneMapping } from '../api';
import { Modal, Select, Toggle } from '../components/ui';
import { TuningPreviewModal } from '../components/TuningPreviewModal';

interface Props {
  presets: Preset[];
  games: Game[];
  automations: GameAutomation[];
  settings: AppSettings;
  primaryDisplay?: DisplayInfo;
  onSavePreset: (p: Preset) => Promise<void>;
  onDeletePreset: (id: string) => Promise<void>;
  onSyncPresetsToDisplay: () => Promise<void>;
  onLinkGame: (gameId: string, presetId: string, enabled: boolean) => Promise<void>;
  onToggleAutomation: (id: string, enabled: boolean) => Promise<void>;
  onDeleteAutomation: (id: string) => Promise<void>;
  onSaveTuning: (tuning: DisplayTuning) => Promise<void>;
}

function PresetIcon({ name, active }: { name: string; active: boolean }) {
  const cls = `h-4 w-4 ${active ? 'text-amber-500' : 'text-slate-500'}`;
  switch (name) {
    case 'sun':
      return <Sun className={cls} />;
    case 'zap':
      return <Zap className={cls} />;
    case 'moon':
      return <Moon className={cls} />;
    case 'monitor':
      return <Monitor className={cls} />;
    default:
      return <Sliders className={cls} />;
  }
}

export function PresetsPage({
  presets,
  games,
  automations,
  settings,
  primaryDisplay,
  onSavePreset,
  onDeletePreset,
  onSyncPresetsToDisplay,
  onLinkGame,
  onToggleAutomation,
  onDeleteAutomation,
  onSaveTuning,
}: Props) {
  const [selectedPresetId, setSelectedPresetId] = useState<string>(presets[0]?.id ?? '');
  const [showPresetModal, setShowPresetModal] = useState(false);
  const [isEditingExisting, setIsEditingExisting] = useState(false);
  const [showLink, setShowLink] = useState(false);
  const [showPreview, setShowPreview] = useState(false);
  const [linkGameId, setLinkGameId] = useState('');
  const [linkPresetId, setLinkPresetId] = useState(presets[0]?.id ?? '');

  const nativeRes =
    primaryDisplay && primaryDisplay.width > 0 && primaryDisplay.height > 0
      ? `${primaryDisplay.width}x${primaryDisplay.height}`
      : '';
  const defaultHz = primaryDisplay?.refreshRate || 144;

  const rateOptions = useMemo(() => {
    const raw =
      primaryDisplay?.availableRates && primaryDisplay.availableRates.length > 0
        ? primaryDisplay.availableRates
        : [60, 120, 144, 165, 240];
    const unique = Array.from(new Set(raw)).sort((a, b) => a - b);
    return [
      { value: 0, label: '保持当前' },
      ...unique.map((hz) => ({ value: hz, label: `${hz}Hz` })),
    ];
  }, [primaryDisplay]);

  const [draftPreset, setDraftPreset] = useState<Preset>({
    id: '',
    name: '',
    icon: 'sliders',
    description: '',
    isDefault: false,
    isBuiltin: false,
    enabled: true,
    hdrEnabled: true,
    autoHdr: true,
    peakNits: primaryDisplay?.peakNits || 1000,
    toneMapping: 'HGIG',
    colorTempK: 6500,
    blueLightFilter: false,
    resolution: nativeRes,
    refreshRate: defaultHz,
    powerPlan: 'High Performance',
  });

  const tuning = settings.displayTuning;

  function updateSlider(key: keyof DisplayTuning, value: number) {
    onSaveTuning({ ...tuning, [key]: value });
  }

  function openCreatePreset() {
    setIsEditingExisting(false);
    setDraftPreset({
      id: '',
      name: '',
      icon: 'sliders',
      description: '',
      isDefault: false,
      isBuiltin: false,
      enabled: true,
      hdrEnabled: true,
      autoHdr: true,
      peakNits: primaryDisplay?.peakNits || 1000,
      toneMapping: 'HGIG',
      colorTempK: 6500,
      blueLightFilter: false,
      resolution: nativeRes,
      refreshRate: defaultHz,
      powerPlan: 'High Performance',
    });
    setShowPresetModal(true);
  }

  function openEditPreset(p: Preset) {
    setIsEditingExisting(true);
    setDraftPreset({ ...p });
    setShowPresetModal(true);
  }

  async function handleSavePresetForm(e: React.FormEvent) {
    e.preventDefault();
    if (!draftPreset.name.trim()) return;
    await onSavePreset(draftPreset);
    setShowPresetModal(false);
  }

  async function handleLinkSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!linkGameId || !linkPresetId) return;
    await onLinkGame(linkGameId, linkPresetId, true);
    setShowLink(false);
  }

  return (
    <div className="flex flex-col gap-3.5 pb-2">
      {/* Header */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-[22px] font-bold leading-tight text-slate-900">预设与自动化规则</h1>
          <p className="mt-0.5 text-xs text-slate-500">
            管理启动游戏时自动应用的显示、HDR、刷新率与电源计划配置。
          </p>
        </div>
        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={() => void onSyncPresetsToDisplay()}
            className="inline-flex cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs font-semibold text-slate-700 shadow-sm transition hover:border-amber-300 hover:text-amber-700"
            title="按当前显示器原生分辨率与最高刷新率更新内置预设"
          >
            <RefreshCw className="h-3.5 w-3.5" />
            适配当前显示器
          </button>
          <button
            type="button"
            onClick={openCreatePreset}
            className="inline-flex cursor-pointer items-center gap-1.5 rounded-xl bg-amber-500 px-3.5 py-2 text-xs font-semibold text-white shadow-sm transition hover:bg-amber-400"
          >
            <Plus className="h-3.5 w-3.5" />
            新建预设
          </button>
        </div>
      </div>

      {/* 4-column Preset Cards */}
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
        {presets.map((p) => {
          const active = selectedPresetId === p.id || (!selectedPresetId && p.isDefault);
          return (
            <div
              key={p.id}
              onClick={() => setSelectedPresetId(p.id)}
              className={`glass-card cursor-pointer rounded-2xl p-3.5 transition ${
                active
                  ? 'border-amber-400/90 bg-amber-50/40 shadow-[0_6px_22px_rgba(245,158,11,0.14)]'
                  : 'hover:border-slate-300'
              }`}
            >
              <div className="flex items-start justify-between gap-2">
                <div className="flex items-center gap-2">
                  <div className={`rounded-xl p-1.5 ${active ? 'bg-amber-100' : 'bg-slate-100'}`}>
                    <PresetIcon name={p.icon} active={active} />
                  </div>
                  <div className="min-w-0">
                    <div className="truncate text-xs font-bold text-slate-900">{p.name}</div>
                    {p.isDefault && (
                      <span className="mt-0.5 inline-block rounded bg-amber-100 px-1.5 py-0.5 text-[10px] font-semibold text-amber-700">
                        默认
                      </span>
                    )}
                  </div>
                </div>
                <div onClick={(e) => e.stopPropagation()} className="flex items-center gap-1">
                  <Toggle
                    size="sm"
                    checked={p.enabled}
                    onChange={(next) => onSavePreset({ ...p, enabled: next })}
                    label={`启用 ${p.name}`}
                  />
                </div>
              </div>

              <div className="mt-3 space-y-1 text-[11px] text-slate-600">
                <div>
                  峰值: {p.peakNits} nits • {p.hdrEnabled ? `色调映射: ${formatToneMapping(p.toneMapping)}` : 'HDR 关 • sRGB'}
                </div>
                <div>
                  显示: {p.refreshRate > 0 ? `${p.refreshRate}Hz` : '保持当前'} {p.resolution || '原生'}
                </div>
                <div className="flex items-center justify-between">
                  <span>电源: {formatPowerPlan(p.powerPlan)}</span>
                  <div className="flex items-center gap-1">
                    <button
                      type="button"
                      onClick={(e) => {
                        e.stopPropagation();
                        openEditPreset(p);
                      }}
                      className="cursor-pointer rounded p-0.5 text-slate-400 hover:bg-slate-100 hover:text-amber-600"
                      title="编辑预设"
                    >
                      <Pencil className="h-3.5 w-3.5" />
                    </button>
                    {!p.isBuiltin && (
                      <button
                        type="button"
                        onClick={(e) => {
                          e.stopPropagation();
                          onDeletePreset(p.id);
                        }}
                        className="cursor-pointer rounded p-0.5 text-slate-400 hover:bg-rose-50 hover:text-rose-500"
                        title="删除自定义预设"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    )}
                  </div>
                </div>
              </div>
            </div>
          );
        })}
      </div>

      {/* Bottom Split: Active Game Automations (72%) + Global Display Tuning (28%) */}
      <div className="grid grid-cols-1 gap-3.5 lg:grid-cols-12">
        {/* Left: Active Game Automations */}
        <div className="glass-card rounded-2xl p-3.5 lg:col-span-8">
          <div className="mb-3 flex items-center justify-between">
            <h2 className="text-sm font-bold text-slate-900">已激活的游戏自动化</h2>
            <span className="text-xs text-slate-500">{automations.length} 条规则</span>
          </div>

          {automations.length === 0 ? (
            <div className="rounded-xl border border-dashed border-slate-200 py-10 text-center text-xs text-slate-500">
              尚未绑定任何游戏规则，点击下方按钮快速关联。
            </div>
          ) : (
            <div className="divide-y divide-slate-200/70">
              {automations.map((a) => (
                <div key={a.id} className="flex flex-wrap items-center justify-between gap-2 py-2.5">
                  <div className="flex min-w-0 flex-wrap items-center gap-2">
                    <span className="text-xs font-semibold text-slate-900">{a.gameTitle}</span>
                    <span className="text-xs text-slate-400">→</span>
                    <span className="rounded-lg bg-amber-100 px-2 py-0.5 text-[11px] font-medium text-amber-800">
                      {a.presetName}
                    </span>
                    <span className="rounded-lg bg-slate-100 px-2 py-0.5 text-[11px] text-slate-600">
                      Auto HDR: {a.autoHdr ? '开' : '关'}
                    </span>
                    {a.refreshRate > 0 && (
                      <span className="rounded-lg bg-slate-100 px-2 py-0.5 text-[11px] text-slate-600">
                        刷新率: {a.refreshRate}Hz
                      </span>
                    )}
                    <span className="rounded-lg bg-slate-100 px-2 py-0.5 text-[11px] text-slate-600">
                      电源: {formatPowerPlan(a.powerPlan)}
                    </span>
                  </div>
                  <div className="flex items-center gap-2">
                    <Toggle
                      size="sm"
                      checked={a.enabled}
                      onChange={(next) => onToggleAutomation(a.id, next)}
                      label={`切换 ${a.gameTitle} 自动化`}
                    />
                    <button
                      type="button"
                      onClick={() => onDeleteAutomation(a.id)}
                      className="cursor-pointer rounded-lg p-1 text-slate-400 hover:bg-slate-100 hover:text-rose-500"
                      title="解除绑定"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}

          <button
            type="button"
            onClick={() => {
              setLinkGameId(games[0]?.id ?? '');
              setLinkPresetId(presets[0]?.id ?? '');
              setShowLink(true);
            }}
            className="mt-4 inline-flex cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 transition hover:border-amber-300 hover:text-amber-700"
          >
            <Plus className="h-3.5 w-3.5" />
            绑定游戏到预设
          </button>
        </div>

        {/* Right: Global Display Tuning */}
        <div className="glass-card rounded-2xl p-3.5 lg:col-span-4">
          <div className="flex items-center justify-between gap-2">
            <h2 className="text-sm font-bold text-slate-900">全局显示微调</h2>
            <button
              type="button"
              onClick={() => setShowPreview(true)}
              className="inline-flex cursor-pointer items-center gap-1 rounded-lg border border-amber-200 bg-amber-50/80 px-2.5 py-1 text-[11px] font-semibold text-amber-700 transition hover:bg-amber-100"
            >
              <Columns2 className="h-3.5 w-3.5" />
              对比预览
            </button>
          </div>
          <div className="mt-2.5 space-y-2.5">
            <div>
              <div className="mb-1 flex justify-between text-xs text-slate-700">
                <span title="决定太阳、爆炸、霓虹灯等最亮高光的上限亮度">HDR 峰值亮度（Nits）</span>
                <span className="font-semibold text-amber-600">{tuning.peakBrightnessNits}</span>
              </div>
              <input
                type="range"
                min={400}
                max={2000}
                step={50}
                value={tuning.peakBrightnessNits}
                onChange={(e) => updateSlider('peakBrightnessNits', Number(e.target.value))}
                className="helios-slider"
              />
            </div>

            <div>
              <div className="mb-1 flex justify-between text-xs text-slate-700">
                <span title="控制画面颜色鲜艳程度，50% 接近原色">色彩饱和度</span>
                <span className="font-semibold text-amber-600">{tuning.colorSaturation}%</span>
              </div>
              <input
                type="range"
                min={0}
                max={100}
                value={tuning.colorSaturation}
                onChange={(e) => updateSlider('colorSaturation', Number(e.target.value))}
                className="helios-slider"
              />
            </div>

            <div>
              <div className="mb-1 flex justify-between text-xs text-slate-700">
                <span title="提亮夜景与暗部细节，但过高会让纯黑发灰">黑位抬升</span>
                <span className="font-semibold text-amber-600">{tuning.blackLevelLift}%</span>
              </div>
              <input
                type="range"
                min={0}
                max={100}
                value={tuning.blackLevelLift}
                onChange={(e) => updateSlider('blackLevelLift', Number(e.target.value))}
                className="helios-slider"
              />
            </div>

            <div>
              <div className="mb-1 flex justify-between text-xs text-slate-700">
                <span title="调节明暗过渡陡峭程度，越高对比越锐利通透">HDR 色调曲线锐度</span>
                <span className="font-semibold text-amber-600">{tuning.toneCurveSharpness}%</span>
              </div>
              <input
                type="range"
                min={0}
                max={100}
                value={tuning.toneCurveSharpness}
                onChange={(e) => updateSlider('toneCurveSharpness', Number(e.target.value))}
                className="helios-slider"
              />
            </div>
          </div>

          <p className="mt-3 rounded-xl bg-slate-100/80 p-2 text-[11px] leading-snug text-slate-500">
            {tuning.hardwareNote && !tuning.hardwareNote.startsWith('Values persist') && !tuning.hardwareNote.startsWith('Saved locally')
              ? tuning.hardwareNote
              : '配置仅保存在本地。Windows 公共 API 不直接开放任意显示器的硬件色调曲线、黑位或饱和度滑块，请使用 Windows HDR 校准工具调整 ICC 配置。'}
          </p>
        </div>
      </div>

      {/* Create / Edit Preset Modal */}
      <Modal
        open={showPresetModal}
        title={isEditingExisting ? '编辑预设' : '新建自定义预设'}
        onClose={() => setShowPresetModal(false)}
      >
        <form onSubmit={handleSavePresetForm} className="space-y-3">
          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">预设名称</label>
            <input
              type="text"
              required
              value={draftPreset.name}
              onChange={(e) => setDraftPreset({ ...draftPreset, name: e.target.value })}
              placeholder="例如：OLED 影院 120Hz"
              className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-xs outline-none focus:border-amber-400"
            />
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">分辨率（标注/参考）</label>
              <input
                type="text"
                value={draftPreset.resolution}
                onChange={(e) => setDraftPreset({ ...draftPreset, resolution: e.target.value })}
                placeholder={nativeRes || '2560x1440'}
                className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-xs outline-none focus:border-amber-400"
              />
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">刷新率（Hz）</label>
              <Select
                fullWidth
                value={draftPreset.refreshRate}
                onChange={(v) => setDraftPreset({ ...draftPreset, refreshRate: v })}
                options={rateOptions}
              />
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">峰值亮度（nits）</label>
              <input
                type="number"
                value={draftPreset.peakNits}
                onChange={(e) => setDraftPreset({ ...draftPreset, peakNits: Number(e.target.value) })}
                className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-xs outline-none focus:border-amber-400"
              />
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">
                色调映射（HGIG 最准 / DTM 更艳丽）
              </label>
              <Select
                fullWidth
                value={draftPreset.toneMapping}
                onChange={(v) => setDraftPreset({ ...draftPreset, toneMapping: v })}
                options={[
                  { value: 'HGIG', label: 'HGIG' },
                  { value: 'DTM', label: 'DTM' },
                  { value: 'Standard', label: '标准' },
                ]}
              />
            </div>
          </div>

          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">电源计划</label>
            <Select
              fullWidth
              value={draftPreset.powerPlan}
              onChange={(v) => setDraftPreset({ ...draftPreset, powerPlan: v })}
              options={[
                { value: 'Balanced', label: '平衡' },
                { value: 'High Performance', label: '高性能' },
                { value: 'Ultimate Performance', label: '卓越性能' },
              ]}
            />
          </div>

          <div className="flex items-center justify-between rounded-xl bg-slate-50 px-3 py-2">
            <span className="text-xs font-medium text-slate-700">启用 HDR / Auto HDR</span>
            <Toggle
              size="sm"
              checked={draftPreset.hdrEnabled}
              onChange={(v) => setDraftPreset({ ...draftPreset, hdrEnabled: v, autoHdr: v })}
            />
          </div>

          <div className="flex items-center justify-between rounded-xl bg-slate-50 px-3 py-2">
            <span className="text-xs font-medium text-slate-700">设为默认预设</span>
            <Toggle
              size="sm"
              checked={draftPreset.isDefault}
              onChange={(v) => setDraftPreset({ ...draftPreset, isDefault: v })}
            />
          </div>

          <div className="flex justify-end gap-2 pt-2">
            <button
              type="button"
              onClick={() => setShowPresetModal(false)}
              className="cursor-pointer rounded-xl px-4 py-2 text-xs font-medium text-slate-600 hover:bg-slate-100"
            >
              取消
            </button>
            <button
              type="submit"
              className="cursor-pointer rounded-xl bg-amber-500 px-4 py-2 text-xs font-semibold text-white hover:bg-amber-400"
            >
              保存预设
            </button>
          </div>
        </form>
      </Modal>

      {/* Link Game Modal */}
      <Modal open={showLink} title="绑定游戏到预设" onClose={() => setShowLink(false)}>
        <form onSubmit={handleLinkSubmit} className="space-y-3">
          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">选择游戏</label>
            <Select
              fullWidth
              value={linkGameId}
              onChange={(v) => setLinkGameId(v)}
              placeholder="游戏库暂无游戏"
              options={games.map((g) => ({
                value: g.id,
                label: `${g.title} (${g.platform})`,
              }))}
            />
          </div>
          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">选择预设</label>
            <Select
              fullWidth
              value={linkPresetId}
              onChange={(v) => setLinkPresetId(v)}
              options={presets.map((p) => ({
                value: p.id,
                label: p.name,
              }))}
            />
          </div>
          <div className="flex justify-end gap-2 pt-2">
            <button
              type="button"
              onClick={() => setShowLink(false)}
              className="cursor-pointer rounded-xl px-4 py-2 text-xs font-medium text-slate-600 hover:bg-slate-100"
            >
              取消
            </button>
            <button
              type="submit"
              disabled={!linkGameId || !linkPresetId}
              className="cursor-pointer rounded-xl bg-amber-500 px-4 py-2 text-xs font-semibold text-white hover:bg-amber-400 disabled:opacity-50"
            >
              确定绑定
            </button>
          </div>
        </form>
      </Modal>

      <TuningPreviewModal
        open={showPreview}
        tuning={tuning}
        onChange={(next) => void onSaveTuning(next)}
        onClose={() => setShowPreview(false)}
      />
    </div>
  );
}
