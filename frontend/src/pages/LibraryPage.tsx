import React, { useMemo, useState } from 'react';
import { ArrowUpRight, FolderOpen, Pencil, Play, Plus, Sparkles, Star, Trash2 } from 'lucide-react';
import type { AddGameRequest, DisplayInfo, Game, Preset, UpdateGameRequest } from '../types';
import { formatPowerPlan, formatRelativeTime } from '../api';
import { CoverArt, Modal, Select, Toggle } from '../components/ui';

type FilterTab = 'all' | 'recent' | 'installed' | 'favorites';

interface Props {
  games: Game[];
  presets: Preset[];
  search: string;
  primaryDisplay?: DisplayInfo;
  onLaunch: (gameId: string) => void;
  onAddGame: (req: AddGameRequest) => Promise<void>;
  onBrowseExe: () => Promise<string>;
  onBrowseImage: () => Promise<string>;
  onUpdateGame: (patch: UpdateGameRequest) => Promise<void>;
  onDeleteGame: (id: string) => Promise<void>;
  onCreateShortcut: (id: string) => Promise<void>;
}

export function LibraryPage({
  games,
  presets,
  search,
  primaryDisplay,
  onLaunch,
  onAddGame,
  onBrowseExe,
  onBrowseImage,
  onUpdateGame,
  onDeleteGame,
  onCreateShortcut,
}: Props) {
  const [filter, setFilter] = useState<FilterTab>('all');
  const [selectedId, setSelectedId] = useState<string>('');
  const [showAdd, setShowAdd] = useState(false);
  const [editing, setEditing] = useState<Game | null>(null);
  const [editTitle, setEditTitle] = useState('');
  const [editArgs, setEditArgs] = useState('');
  const [editHDR, setEditHDR] = useState('Auto HDR');
  const [editCover, setEditCover] = useState('');
  const [editProcess, setEditProcess] = useState('');
  const [editPreset, setEditPreset] = useState('');
  const [editAutoHDR, setEditAutoHDR] = useState<'default' | 'on' | 'off'>('default');
  const [form, setForm] = useState<AddGameRequest>({
    title: '',
    executable: '',
    launchArgs: '',
    platform: 'Custom',
    hdrSupport: 'Auto HDR',
    coverUrl: '',
    presetId: presets[0]?.id ?? '',
  });
  const [formError, setFormError] = useState('');

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase();
    return games.filter((g) => {
      if (q && !g.title.toLowerCase().includes(q) && !g.platform.toLowerCase().includes(q)) {
        return false;
      }
      if (filter === 'recent') return Boolean(g.lastPlayedAt);
      if (filter === 'installed') return g.isInstalled;
      if (filter === 'favorites') return g.isFavorite;
      return true;
    });
  }, [games, search, filter]);

  const featured = useMemo(() => {
    if (selectedId) {
      const hit = games.find((g) => g.id === selectedId);
      if (hit) return hit;
    }
    return filtered[0] ?? games[0];
  }, [games, filtered, selectedId]);

  const featuredPreset = useMemo(
    () => presets.find((p) => p.id === featured?.presetId),
    [presets, featured],
  );

  const effectiveAutoHDR =
    featured?.autoHdrEnabled !== undefined && featured?.autoHdrEnabled !== null
      ? featured.autoHdrEnabled
      : Boolean(featuredPreset?.autoHdr || featuredPreset?.hdrEnabled || featured?.hdrSupport === 'HDR');
  const effectiveRefresh =
    featured?.targetRefresh && featured.targetRefresh > 0
      ? featured.targetRefresh
      : featuredPreset?.refreshRate || primaryDisplay?.refreshRate || 144;
  const refreshActive = Boolean(
    (featured?.targetRefresh && featured.targetRefresh > 0) || (featuredPreset && featuredPreset.refreshRate > 0),
  );
  const effectivePower =
    featured?.targetPower || featuredPreset?.powerPlan || 'High Performance';
  const powerActive = Boolean(featured?.targetPower || featuredPreset?.powerPlan);

  async function handleBrowse() {
    const path = await onBrowseExe();
    if (!path) return;
    const base = path.split(/[\\/]/).pop() ?? '';
    const lower = path.toLowerCase();
    let title = base.replace(/\.exe$/i, '');
    let launchArgs = '';
    if (lower.includes('wuthering') || lower.includes('client-win64-shipping.exe')) {
      title = '鸣潮';
      launchArgs = '-krqlv=hd';
    } else if (lower.endsWith('\\yuanshen.exe') || lower.endsWith('\\genshinimpact.exe')) {
      title = '原神';
    } else if (lower.endsWith('\\starrail.exe')) {
      title = '崩坏：星穹铁道';
    } else if (lower.endsWith('\\zenlesszonezero.exe')) {
      title = '绝区零';
    }
    setForm((prev) => ({
      ...prev,
      executable: path,
      title: prev.title || title,
      launchArgs: prev.launchArgs || launchArgs,
    }));
  }

  function openEdit(game: Game) {
    setEditing(game);
    setEditTitle(game.title);
    setEditArgs(game.launchArgs || '');
    setEditHDR(game.hdrSupport || 'Auto HDR');
    setEditCover(game.coverUrl || '');
    setEditProcess(game.processName || '');
    setEditPreset(game.presetId || '');
    if (game.autoHdrEnabled === true) {
      setEditAutoHDR('on');
    } else if (game.autoHdrEnabled === false) {
      setEditAutoHDR('off');
    } else {
      setEditAutoHDR('default');
    }
  }

  async function handleSaveEdit(e: React.FormEvent) {
    e.preventDefault();
    if (!editing) return;
    await onUpdateGame({
      id: editing.id,
      title: editTitle,
      launchArgs: editArgs,
      hdrSupport: editHDR,
      coverUrl: editCover,
      processName: editProcess,
      presetId: editPreset,
      ...(editAutoHDR === 'default'
        ? { clearAutoHdr: true }
        : { autoHdrEnabled: editAutoHDR === 'on' }),
    });
    setEditing(null);
  }

  async function handleSubmitAdd(e: React.FormEvent) {
    e.preventDefault();
    if (!form.executable.trim()) {
      setFormError('请选择游戏可执行文件（.exe）。');
      return;
    }
    setFormError('');
    await onAddGame(form);
    setShowAdd(false);
    setForm({
      title: '',
      executable: '',
      launchArgs: '',
      platform: 'Custom',
      hdrSupport: 'Auto HDR',
      coverUrl: '',
      presetId: presets[0]?.id ?? '',
    });
  }

  return (
    <div className="flex flex-col gap-5 pb-4">
      {/* Hero Banner */}
      <div className="relative h-[248px] shrink-0 overflow-hidden rounded-2xl border border-slate-200/70 bg-slate-900 shadow-lg">
        {featured ? (
          <div className="absolute inset-0">
            <CoverArt
              title={featured.title}
              src={featured.heroUrl || featured.coverUrl}
              showTitleOverlay={false}
              className="h-full w-full"
            />
          </div>
        ) : (
          <div className="absolute inset-0 bg-gradient-to-br from-slate-900 via-slate-800 to-amber-950" />
        )}
        <div className="absolute inset-0 bg-gradient-to-r from-slate-950/90 via-slate-950/55 to-slate-950/20" />

        <div className="relative z-10 flex h-full items-end justify-between gap-5 p-6">
          <div className="max-w-xl">
            <h1 className="text-3xl font-extrabold tracking-wide text-white uppercase drop-shadow-sm">
              {featured ? featured.title : '欢迎使用 HeliosHub'}
            </h1>
            <p className="mt-1.5 text-sm text-slate-200/90">
              {featured
                ? `${formatRelativeTime(featured.lastPlayedAt)} • ${effectiveAutoHDR ? 'HDR 增强' : 'SDR 模式'}`
                : '点击左侧「扫描游戏库」或手动添加可执行文件，自动管理 HDR、刷新率与电源计划。'}
            </p>
            <div className="mt-5 flex flex-wrap items-center gap-3">
              <button
                type="button"
                disabled={!featured}
                onClick={() => featured && onLaunch(featured.id)}
                className="inline-flex cursor-pointer items-center gap-2 rounded-xl bg-amber-500 px-5 py-2.5 text-sm font-semibold text-white shadow-[0_6px_20px_rgba(245,158,11,0.35)] transition hover:bg-amber-400 disabled:cursor-not-allowed disabled:opacity-50"
              >
                <Play className="h-4 w-4 fill-current" />
                {featured?.isRunning ? '运行中...' : '启动游戏'}
              </button>
              {featured && (
                <span className="inline-flex items-center gap-1.5 rounded-xl border border-white/20 bg-white/12 px-3.5 py-2 text-xs font-medium text-white backdrop-blur-md">
                  <Sparkles className="h-3.5 w-3.5 text-amber-300" />
                  {effectiveAutoHDR ? 'Auto HDR 已启用' : 'SDR 模式'}
                </span>
              )}
              {!featured && (
                <button
                  type="button"
                  onClick={() => setShowAdd(true)}
                  className="inline-flex cursor-pointer items-center gap-2 rounded-xl border border-white/25 bg-white/12 px-4 py-2.5 text-sm font-medium text-white backdrop-blur-md transition hover:bg-white/20"
                >
                  <Plus className="h-4 w-4" />
                  添加首款游戏
                </button>
              )}
            </div>
          </div>

          {/* Quick Automation Panel */}
          {featured && (
            <div className="w-[248px] shrink-0 rounded-2xl border border-white/15 bg-slate-900/55 p-3.5 text-white shadow-xl backdrop-blur-md">
              <div className="space-y-3">
                <div className="flex items-center justify-between gap-2">
                  <div>
                    <div className="text-xs font-semibold text-white">启动时开启 HDR</div>
                    <div className="text-[11px] text-slate-300">
                      {featured.autoHdrEnabled === false
                        ? '启动自动关，退出恢复'
                        : effectiveAutoHDR
                          ? '启动自动开，退出恢复'
                          : '跟随默认设置'}
                    </div>
                  </div>
                  <Toggle
                    size="sm"
                    checked={effectiveAutoHDR}
                    onChange={(v) => onUpdateGame({ id: featured.id, autoHdrEnabled: v })}
                    label="切换此游戏启动时 HDR"
                  />
                </div>
                <div className="flex items-center justify-between gap-2">
                  <div>
                    <div className="text-xs font-semibold text-white">刷新率</div>
                    <div className="text-[11px] text-slate-300">{effectiveRefresh}Hz</div>
                  </div>
                  <Toggle
                    size="sm"
                    checked={refreshActive}
                    onChange={(v) =>
                      onUpdateGame({
                        id: featured.id,
                        targetRefresh: v ? effectiveRefresh : 0,
                      })
                    }
                    label="切换刷新率"
                  />
                </div>
                <div className="flex items-center justify-between gap-2">
                  <div>
                    <div className="text-xs font-semibold text-white">电源计划</div>
                    <div className="text-[11px] text-slate-300">{formatPowerPlan(effectivePower)}</div>
                  </div>
                  <Toggle
                    size="sm"
                    checked={powerActive}
                    onChange={(v) =>
                      onUpdateGame({
                        id: featured.id,
                        targetPower: v ? effectivePower : '',
                      })
                    }
                    label="切换电源计划"
                  />
                </div>
              </div>
            </div>
          )}
        </div>
      </div>

      {/* My Games Header & Toolbar */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-baseline gap-2.5">
          <h2 className="text-[18px] font-bold text-slate-900">我的游戏</h2>
          <span className="text-xs font-medium text-slate-500">{filtered.length} 款</span>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <div className="flex items-center rounded-xl border border-slate-200/80 bg-white/70 p-1">
            {([
              ['all', '全部'],
              ['recent', '最近游玩'],
              ['installed', '已安装'],
              ['favorites', '收藏'],
            ] as const).map(([key, label]) => (
              <button
                key={key}
                type="button"
                onClick={() => setFilter(key)}
                className={`cursor-pointer rounded-lg px-3 py-1.5 text-xs font-medium transition ${
                  filter === key
                    ? 'bg-white text-slate-900 shadow-sm'
                    : 'text-slate-500 hover:text-slate-800'
                }`}
              >
                {label}
              </button>
            ))}
          </div>

          <button
            type="button"
            onClick={() => setShowAdd(true)}
            className="inline-flex cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200/90 bg-white px-3.5 py-2 text-xs font-semibold text-slate-800 shadow-sm transition hover:border-amber-300 hover:bg-amber-50/40"
          >
            <Plus className="h-3.5 w-3.5" />
            添加游戏
          </button>
        </div>
      </div>

      {/* Poster Grid */}
      {filtered.length === 0 ? (
        <div className="glass-card flex flex-col items-center justify-center rounded-2xl px-6 py-16 text-center">
          <p className="text-sm font-medium text-slate-700">当前筛选条件下没有游戏。</p>
          <p className="mt-1 text-xs text-slate-500">
            可点击左侧「扫描游戏库」自动导入，或手动添加游戏可执行文件。
          </p>
        </div>
      ) : (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
          {filtered.map((game) => {
            const selected = featured?.id === game.id;
            return (
              <div
                key={game.id}
                onClick={() => setSelectedId(game.id)}
                className={`group relative cursor-pointer overflow-hidden rounded-2xl border p-1.5 transition duration-200 ${
                  selected
                    ? 'border-amber-400/80 bg-amber-50/80 shadow-[0_6px_22px_rgba(245,158,11,0.16)]'
                    : 'border-slate-200/70 bg-white/80 hover:border-amber-300/70 hover:shadow-md'
                }`}
              >
                <div className="relative aspect-[3/4] w-full overflow-hidden rounded-xl">
                  <CoverArt title={game.title} src={game.coverUrl} className="h-full w-full" />

                  {/* Per-game HDR override badge */}
                  {game.autoHdrEnabled === true && (
                    <span className="pointer-events-none absolute top-2 left-2 z-20 rounded-md bg-amber-500/90 px-1.5 py-0.5 text-[10px] font-semibold text-white shadow-sm backdrop-blur-sm">
                      强开 HDR
                    </span>
                  )}
                  {game.autoHdrEnabled === false && (
                    <span className="pointer-events-none absolute top-2 left-2 z-20 rounded-md bg-sky-600/90 px-1.5 py-0.5 text-[10px] font-semibold text-white shadow-sm backdrop-blur-sm">
                      强关 HDR
                    </span>
                  )}

                  {/* Badges */}
                  <div className="pointer-events-none absolute top-2 right-2 z-20 flex flex-col items-end gap-1">
                    {game.hdrSupport !== 'SDR' && (
                      <span className="rounded-md bg-slate-900/70 px-1.5 py-0.5 text-[10px] font-semibold text-amber-300 backdrop-blur-sm">
                        {game.hdrSupport}
                      </span>
                    )}
                    <span className="rounded-md bg-white/85 px-1.5 py-0.5 text-[10px] font-semibold text-slate-700 backdrop-blur-sm">
                      {game.platform}
                    </span>
                  </div>

                  {/* Hover scrim & actions */}
                  <div className="pointer-events-none absolute inset-x-0 bottom-0 z-10 h-28 bg-gradient-to-t from-slate-950/80 via-slate-950/35 to-transparent opacity-0 transition-opacity duration-200 group-hover:opacity-100 group-focus-within:opacity-100" />
                  <div className="pointer-events-none absolute inset-x-2 bottom-2 z-20 flex flex-col gap-1.5 opacity-0 transition duration-200 group-hover:pointer-events-auto group-hover:opacity-100 group-focus-within:pointer-events-auto group-focus-within:opacity-100">
                    <div className="grid grid-cols-4 gap-1">
                      <button
                        type="button"
                        onClick={(e) => {
                          e.stopPropagation();
                          openEdit(game);
                        }}
                        className="flex h-7 cursor-pointer items-center justify-center rounded-lg bg-slate-900/75 text-white/90 backdrop-blur-md transition hover:bg-amber-500 hover:text-white"
                        title="编辑启动参数与信息"
                        aria-label="编辑启动参数与信息"
                      >
                        <Pencil className="h-3.5 w-3.5" />
                      </button>
                      <button
                        type="button"
                        onClick={(e) => {
                          e.stopPropagation();
                          void onCreateShortcut(game.id);
                        }}
                        className="flex h-7 cursor-pointer items-center justify-center rounded-lg bg-slate-900/75 text-white/90 backdrop-blur-md transition hover:bg-amber-500 hover:text-white"
                        title="创建桌面快捷方式（通过 HeliosHub 启动）"
                        aria-label="创建桌面快捷方式"
                      >
                        <ArrowUpRight className="h-3.5 w-3.5" />
                      </button>
                      <button
                        type="button"
                        onClick={(e) => {
                          e.stopPropagation();
                          onUpdateGame({ id: game.id, isFavorite: !game.isFavorite });
                        }}
                        className="flex h-7 cursor-pointer items-center justify-center rounded-lg bg-slate-900/75 text-white/90 backdrop-blur-md transition hover:bg-slate-900 hover:text-white"
                        title="切换收藏"
                        aria-label="切换收藏"
                      >
                        <Star className={`h-3.5 w-3.5 ${game.isFavorite ? 'fill-amber-400 text-amber-400' : ''}`} />
                      </button>
                      <button
                        type="button"
                        onClick={(e) => {
                          e.stopPropagation();
                          void onDeleteGame(game.id);
                        }}
                        className="flex h-7 cursor-pointer items-center justify-center rounded-lg bg-slate-900/75 text-white/90 backdrop-blur-md transition hover:bg-rose-600 hover:text-white"
                        title="从游戏库移除"
                        aria-label="从游戏库移除"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    </div>
                    <button
                      type="button"
                      onClick={(e) => {
                        e.stopPropagation();
                        onLaunch(game.id);
                      }}
                      className="inline-flex h-8 w-full cursor-pointer items-center justify-center gap-1.5 whitespace-nowrap rounded-lg bg-amber-500 px-3 text-xs font-semibold text-white shadow-md transition hover:bg-amber-400"
                    >
                      <Play className="h-3 w-3 shrink-0 fill-current" />
                      启动
                    </button>
                  </div>
                </div>
                <div className="px-1.5 pt-2 pb-1">
                  <div className="truncate text-xs font-semibold text-slate-900">{game.title}</div>
                  <div className="mt-0.5 flex items-center justify-between text-[11px] text-slate-500">
                    <span>{game.playtimeHours > 0 ? `${game.playtimeHours.toFixed(1)} 小时` : '就绪'}</span>
                    {game.isRunning && <span className="font-semibold text-amber-600">运行中</span>}
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      )}

      {/* Add Game Modal */}
      <Modal open={showAdd} title="添加游戏可执行文件" onClose={() => setShowAdd(false)}>
        <form onSubmit={handleSubmitAdd} className="space-y-3.5">
          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">可执行文件路径（.exe）</label>
            <div className="flex gap-2">
              <input
                type="text"
                value={form.executable}
                onChange={(e) => setForm({ ...form, executable: e.target.value })}
                placeholder="C:\Games\MyGame\game.exe"
                className="flex-1 rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-xs text-slate-900 outline-none focus:border-amber-400"
              />
              <button
                type="button"
                onClick={handleBrowse}
                className="inline-flex cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
              >
                <FolderOpen className="h-3.5 w-3.5" />
                浏览
              </button>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">游戏名称</label>
              <input
                type="text"
                value={form.title}
                onChange={(e) => setForm({ ...form, title: e.target.value })}
                placeholder="输入游戏标题"
                className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-xs text-slate-900 outline-none focus:border-amber-400"
              />
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">HDR 模式</label>
              <Select
                fullWidth
                value={form.hdrSupport}
                onChange={(v) => setForm({ ...form, hdrSupport: v })}
                options={[
                  { value: 'HDR', label: 'HDR', description: '仅开启系统 HDR，适合原生 HDR 游戏' },
                  { value: 'Auto HDR', label: 'Auto HDR', description: '同步开启 Windows 自动 HDR，适合 SDR 游戏' },
                  { value: 'SDR', label: 'SDR', description: '关闭该游戏的 Auto HDR' },
                ]}
              />
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">启动参数</label>
              <input
                type="text"
                value={form.launchArgs}
                onChange={(e) => setForm({ ...form, launchArgs: e.target.value })}
                placeholder="-dx12 -fullscreen"
                className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-xs text-slate-900 outline-none focus:border-amber-400"
              />
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">自动化预设</label>
              <Select
                fullWidth
                value={form.presetId}
                onChange={(v) => setForm({ ...form, presetId: v })}
                options={[
                  { value: '', label: '无（使用全局规则）' },
                  ...presets.map((p) => ({ value: p.id, label: p.name })),
                ]}
              />
            </div>
          </div>

          {formError && <p className="text-xs text-rose-600">{formError}</p>}

          <div className="flex justify-end gap-2 pt-2">
            <button
              type="button"
              onClick={() => setShowAdd(false)}
              className="cursor-pointer rounded-xl px-4 py-2 text-xs font-medium text-slate-600 hover:bg-slate-100"
            >
              取消
            </button>
            <button
              type="submit"
              className="cursor-pointer rounded-xl bg-amber-500 px-4 py-2 text-xs font-semibold text-white shadow-sm hover:bg-amber-400"
            >
              添加到游戏库
            </button>
          </div>
        </form>
      </Modal>

      {/* Edit Game Modal */}
      <Modal open={Boolean(editing)} title="编辑游戏与启动参数" onClose={() => setEditing(null)}>
        <form onSubmit={handleSaveEdit} className="space-y-3.5">
          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">游戏名称</label>
            <input
              type="text"
              value={editTitle}
              onChange={(e) => setEditTitle(e.target.value)}
              className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-xs text-slate-900 outline-none focus:border-amber-400"
            />
          </div>

          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">启动参数</label>
            <input
              type="text"
              value={editArgs}
              onChange={(e) => setEditArgs(e.target.value)}
              placeholder="例如：-krqlv=hd -SkipSplash"
              className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-xs text-slate-900 outline-none focus:border-amber-400"
            />
            <div className="mt-2 flex flex-wrap gap-1.5">
              {(() => {
                const isWuWa = Boolean(
                  editing &&
                    (editing.title.includes('鸣潮') ||
                      editing.title.toLowerCase().includes('wuthering') ||
                      editing.platform.toLowerCase() === 'kuro' ||
                      editing.executable.toLowerCase().includes('client-win64-shipping')),
                );
                const chips = isWuWa
                  ? [
                      { label: '鸣潮·流畅', arg: '-krqlv=sd' },
                      { label: '鸣潮·高清', arg: '-krqlv=hd' },
                      { label: '鸣潮·极致', arg: '-krqlv=uhd' },
                      { label: '跳过片头', arg: '-SkipSplash' },
                    ]
                  : [{ label: '跳过片头', arg: '-SkipSplash' }];
                return chips.map((item) => (
                  <button
                    key={item.arg}
                    type="button"
                    onClick={() => {
                      if (editArgs.includes(item.arg)) return;
                      setEditArgs((prev) => (prev.trim() ? `${prev.trim()} ${item.arg}` : item.arg));
                    }}
                    className="cursor-pointer rounded-lg border border-slate-200 bg-white px-2 py-1 text-[11px] font-medium text-slate-600 hover:border-amber-300 hover:text-amber-700"
                  >
                    + {item.label} ({item.arg})
                  </button>
                ));
              })()}
            </div>
          </div>

          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">封面 / 背景图片（可选）</label>
            <div className="flex gap-2">
              <input
                type="text"
                value={editCover}
                onChange={(e) => setEditCover(e.target.value)}
                placeholder="https://... 或点击右侧选择本地图片"
                className="flex-1 rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-xs text-slate-900 outline-none focus:border-amber-400"
              />
              <button
                type="button"
                onClick={async () => {
                  const picked = await onBrowseImage();
                  if (picked) setEditCover(picked);
                }}
                className="inline-flex cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
              >
                <FolderOpen className="h-3.5 w-3.5" />
                选图
              </button>
            </div>
          </div>

          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">监控进程名（可选，留空自动识别）</label>
            <input
              type="text"
              value={editProcess}
              onChange={(e) => setEditProcess(e.target.value)}
              placeholder="例如：Client-Win64-Shipping.exe"
              className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-xs text-slate-900 outline-none focus:border-amber-400"
            />
          </div>

          <div className="rounded-xl border border-slate-200/80 bg-slate-50/80 px-3.5 py-2.5">
            <div className="text-xs font-semibold text-slate-800">启动此游戏时的系统 HDR 行为</div>
            <div className="mt-0.5 text-[11px] text-slate-500">
              独立于全局开关；游戏退出后会自动恢复启动前的 HDR 状态。
            </div>
            <div className="mt-2 grid grid-cols-3 gap-1.5">
              {([
                { id: 'default', label: '跟随默认' },
                { id: 'on', label: '启动时开启' },
                { id: 'off', label: '启动时关闭' },
              ] as const).map((opt) => {
                const active = editAutoHDR === opt.id;
                return (
                  <button
                    key={opt.id}
                    type="button"
                    onClick={() => setEditAutoHDR(opt.id)}
                    className={`cursor-pointer rounded-lg border px-2 py-1.5 text-[11px] font-medium transition ${
                      active
                        ? opt.id === 'off'
                          ? 'border-sky-400 bg-sky-50 font-semibold text-sky-800'
                          : 'border-amber-400 bg-amber-50 font-semibold text-amber-800'
                        : 'border-slate-200/90 bg-white text-slate-600 hover:border-amber-300/70'
                    }`}
                  >
                    {opt.label}
                  </button>
                );
              })}
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">HDR 模式</label>
              <Select
                fullWidth
                value={editHDR}
                onChange={(v) => setEditHDR(v)}
                options={[
                  { value: 'HDR', label: 'HDR', description: '仅开启系统 HDR，适合原生 HDR 游戏' },
                  { value: 'Auto HDR', label: 'Auto HDR', description: '同步开启 Windows 自动 HDR，适合 SDR 游戏' },
                  { value: 'SDR', label: 'SDR', description: '关闭该游戏的 Auto HDR' },
                ]}
              />
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">自动化预设</label>
              <Select
                fullWidth
                value={editPreset}
                onChange={(v) => setEditPreset(v)}
                options={[
                  { value: '', label: '无（使用全局规则）' },
                  ...presets.map((p) => ({ value: p.id, label: p.name })),
                ]}
              />
            </div>
          </div>

          <div className="flex flex-wrap items-center justify-between gap-2 pt-2">
            <div className="flex items-center gap-1">
              <button
                type="button"
                onClick={async () => {
                  if (!editing) return;
                  await onDeleteGame(editing.id);
                  setEditing(null);
                }}
                className="inline-flex cursor-pointer items-center gap-1 rounded-xl px-2.5 py-2 text-xs font-medium text-rose-600 hover:bg-rose-50"
              >
                <Trash2 className="h-3.5 w-3.5" />
                移除
              </button>
              <button
                type="button"
                onClick={() => {
                  if (!editing) return;
                  void onCreateShortcut(editing.id);
                }}
                className="inline-flex cursor-pointer items-center gap-1 rounded-xl border border-slate-200 bg-white px-2.5 py-2 text-xs font-medium text-slate-700 hover:border-amber-300 hover:text-amber-700"
              >
                <ArrowUpRight className="h-3.5 w-3.5" />
                创建桌面快捷方式
              </button>
            </div>
            <div className="flex gap-2">
              <button
                type="button"
                onClick={() => setEditing(null)}
                className="cursor-pointer rounded-xl px-4 py-2 text-xs font-medium text-slate-600 hover:bg-slate-100"
              >
                取消
              </button>
              <button
                type="submit"
                className="cursor-pointer rounded-xl bg-amber-500 px-4 py-2 text-xs font-semibold text-white shadow-sm hover:bg-amber-400"
              >
                保存
              </button>
            </div>
          </div>
        </form>
      </Modal>
    </div>
  );
}
