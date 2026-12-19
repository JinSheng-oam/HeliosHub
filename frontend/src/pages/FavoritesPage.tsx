import { useMemo, useState } from 'react';
import {
  Clock,
  Download,
  Heart,
  LayoutGrid,
  List,
  Monitor,
  Play,
  Plus,
  Star,
} from 'lucide-react';
import type { Game } from '../types';
import { formatRelativeTime } from '../api';
import { CoverArt, Modal, Select } from '../components/ui';

type FavFilter = 'all' | 'hdr' | 'recent';
type SortKey = 'lastPlayed' | 'title' | 'playtime';

interface Props {
  games: Game[];
  search: string;
  onLaunch: (gameId: string) => void;
  onToggleFavorite: (gameId: string, next: boolean) => Promise<void>;
}

export function FavoritesPage({ games, search, onLaunch, onToggleFavorite }: Props) {
  const [filter, setFilter] = useState<FavFilter>('all');
  const [sortBy, setSortBy] = useState<SortKey>('lastPlayed');
  const [view, setView] = useState<'grid' | 'list'>('grid');
  const [showPicker, setShowPicker] = useState(false);

  const favorites = useMemo(() => {
    const q = search.trim().toLowerCase();
    const list = games.filter((g) => {
      if (!g.isFavorite) return false;
      if (q && !g.title.toLowerCase().includes(q)) return false;
      if (filter === 'hdr') return g.hdrSupport !== 'SDR';
      if (filter === 'recent') return Boolean(g.lastPlayedAt);
      return true;
    });
    return list.sort((a, b) => {
      if (sortBy === 'title') return a.title.localeCompare(b.title);
      if (sortBy === 'playtime') return b.playtimeHours - a.playtimeHours;
      return (b.lastPlayedAt ?? '').localeCompare(a.lastPlayedAt ?? '');
    });
  }, [games, search, filter, sortBy]);

  const nonFavorites = useMemo(() => games.filter((g) => !g.isFavorite), [games]);

  return (
    <div className="flex flex-col gap-5 pb-4">
      {/* Header */}
      <div className="flex items-baseline gap-2.5">
        <h1 className="text-2xl font-bold text-slate-900">收藏</h1>
        <span className="text-sm font-medium text-slate-500">{favorites.length} 款游戏</span>
      </div>

      {/* Toolbar */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center rounded-xl border border-slate-200/80 bg-white/70 p-1">
          {([
            ['all', '全部收藏'],
            ['hdr', 'HDR 优化'],
            ['recent', '最近游玩'],
          ] as const).map(([key, label]) => (
            <button
              key={key}
              type="button"
              onClick={() => setFilter(key)}
              className={`cursor-pointer rounded-lg px-3.5 py-1.5 text-xs font-medium transition ${
                filter === key
                  ? 'bg-white text-slate-900 shadow-sm'
                  : 'text-slate-500 hover:text-slate-800'
              }`}
            >
              {label}
            </button>
          ))}
        </div>

        <div className="flex items-center gap-2.5">
          <Select
            value={sortBy}
            onChange={(v) => setSortBy(v as SortKey)}
            align="right"
            className="min-w-[144px]"
            options={[
              { value: 'lastPlayed', label: '排序：最近游玩' },
              { value: 'playtime', label: '排序：游玩时长' },
              { value: 'title', label: '排序：名称' },
            ]}
          />

          <div className="flex items-center rounded-xl border border-slate-200/80 bg-white/70 p-1">
            <button
              type="button"
              onClick={() => setView('grid')}
              className={`cursor-pointer rounded-lg p-1.5 ${view === 'grid' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-400 hover:text-slate-700'}`}
              title="网格视图"
            >
              <LayoutGrid className="h-3.5 w-3.5" />
            </button>
            <button
              type="button"
              onClick={() => setView('list')}
              className={`cursor-pointer rounded-lg p-1.5 ${view === 'list' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-400 hover:text-slate-700'}`}
              title="列表视图"
            >
              <List className="h-3.5 w-3.5" />
            </button>
          </div>
        </div>
      </div>

      {/* Grid View */}
      {view === 'grid' ? (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
          {favorites.map((game) => (
            <div
              key={game.id}
              className="glass-card group overflow-hidden rounded-2xl transition hover:-translate-y-0.5 hover:border-amber-300/70 hover:shadow-lg"
            >
              <div className="relative aspect-video w-full overflow-hidden">
                <CoverArt title={game.title} src={game.heroUrl || game.coverUrl} className="h-full w-full" showTitleOverlay={false} />
                <button
                  type="button"
                  onClick={() => onToggleFavorite(game.id, false)}
                  className="absolute top-2.5 right-2.5 cursor-pointer rounded-xl bg-white/95 p-1.5 text-amber-500 shadow-sm transition hover:scale-105"
                  title="取消收藏"
                >
                  <Heart className="h-4 w-4 fill-amber-500" />
                </button>
                <button
                  type="button"
                  onClick={() => onLaunch(game.id)}
                  className="absolute right-2.5 bottom-2.5 cursor-pointer rounded-xl bg-amber-500 p-2 text-white opacity-0 shadow-lg transition group-hover:opacity-100 hover:bg-amber-400"
                  title={`启动 ${game.title}`}
                >
                  <Play className="h-4 w-4 fill-current" />
                </button>
              </div>
              <div className="p-3.5">
                <div className="flex items-center justify-between gap-2">
                  <div className="truncate text-sm font-bold text-slate-900">{game.title}</div>
                  <Star className="h-3.5 w-3.5 shrink-0 fill-amber-400 text-amber-400" />
                </div>
                <div className="mt-1 text-xs text-slate-500">
                  上次游玩：{formatRelativeTime(game.lastPlayedAt)}
                </div>
                <div className="mt-2.5 flex items-center gap-3 text-[11px] font-medium text-slate-600">
                  <span className="inline-flex items-center gap-1">
                    <Clock className="h-3.5 w-3.5 text-slate-400" />
                    {game.playtimeHours.toFixed(1)} 小时
                  </span>
                  {game.hdrSupport !== 'SDR' && (
                    <span className="inline-flex items-center gap-1 text-amber-600">
                      <Monitor className="h-3.5 w-3.5" />
                      {game.hdrSupport}
                    </span>
                  )}
                  {game.isInstalled && (
                    <span className="inline-flex items-center gap-1 text-emerald-600">
                      <Download className="h-3 w-3" />
                      已安装
                    </span>
                  )}
                </div>
              </div>
            </div>
          ))}

          {/* Dashed Add to Favorites card */}
          <button
            type="button"
            onClick={() => setShowPicker(true)}
            className="flex min-h-[210px] cursor-pointer flex-col items-center justify-center gap-2 rounded-2xl border-2 border-dashed border-slate-300/80 bg-white/40 text-slate-500 transition hover:border-amber-400 hover:bg-amber-50/40 hover:text-amber-600"
          >
            <Plus className="h-6 w-6" />
            <span className="text-xs font-semibold">添加到收藏</span>
          </button>
        </div>
      ) : (
        <div className="glass-card divide-y divide-slate-200/70 rounded-2xl">
          {favorites.length === 0 ? (
            <div className="p-8 text-center text-xs text-slate-500">暂无收藏游戏。</div>
          ) : (
            favorites.map((game) => (
              <div key={game.id} className="flex items-center justify-between gap-4 px-4 py-3">
                <div className="flex min-w-0 items-center gap-3">
                  <CoverArt title={game.title} src={game.coverUrl} showTitleOverlay={false} className="h-12 w-20 shrink-0 rounded-lg" />
                  <div className="min-w-0">
                    <div className="truncate text-sm font-semibold text-slate-900">{game.title}</div>
                    <div className="text-xs text-slate-500">
                      {formatRelativeTime(game.lastPlayedAt)} • {game.playtimeHours.toFixed(1)} 小时 • {game.platform}
                    </div>
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  {game.hdrSupport !== 'SDR' && (
                    <span className="rounded-lg bg-amber-100 px-2 py-0.5 text-[11px] font-semibold text-amber-700">
                      {game.hdrSupport}
                    </span>
                  )}
                  <button
                    type="button"
                    onClick={() => onLaunch(game.id)}
                    className="inline-flex cursor-pointer items-center gap-1 rounded-xl bg-amber-500 px-3 py-1.5 text-xs font-semibold text-white hover:bg-amber-400"
                  >
                    <Play className="h-3.5 w-3.5 fill-current" />
                    启动
                  </button>
                  <button
                    type="button"
                    onClick={() => onToggleFavorite(game.id, false)}
                    className="cursor-pointer rounded-xl border border-slate-200 p-1.5 text-amber-500 hover:bg-amber-50"
                  >
                    <Heart className="h-4 w-4 fill-amber-500" />
                  </button>
                </div>
              </div>
            ))
          )}
        </div>
      )}

      {/* Add to Favorites Picker Modal */}
      <Modal open={showPicker} title="添加游戏到收藏" onClose={() => setShowPicker(false)}>
        {nonFavorites.length === 0 ? (
          <p className="py-6 text-center text-xs text-slate-500">
            游戏库中的所有游戏均已收藏，或当前游戏库为空。
          </p>
        ) : (
          <div className="max-h-72 space-y-2 overflow-y-auto pr-1">
            {nonFavorites.map((g) => (
              <div
                key={g.id}
                className="flex items-center justify-between rounded-xl border border-slate-200/80 bg-slate-50/70 px-3 py-2"
              >
                <div className="min-w-0">
                  <div className="truncate text-xs font-semibold text-slate-900">{g.title}</div>
                  <div className="text-[11px] text-slate-500">{g.platform} • {g.hdrSupport}</div>
                </div>
                <button
                  type="button"
                  onClick={() => onToggleFavorite(g.id, true)}
                  className="inline-flex cursor-pointer items-center gap-1 rounded-lg bg-amber-500 px-2.5 py-1 text-[11px] font-semibold text-white hover:bg-amber-400"
                >
                  <Heart className="h-3 w-3" />
                  收藏
                </button>
              </div>
            ))}
          </div>
        )}
      </Modal>
    </div>
  );
}
