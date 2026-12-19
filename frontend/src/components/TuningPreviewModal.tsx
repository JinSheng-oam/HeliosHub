import { useRef, useState } from 'react';
import { Info, MoveHorizontal, RotateCcw } from 'lucide-react';
import type { DisplayTuning } from '../types';
import { Modal } from './ui';

interface Props {
  open: boolean;
  tuning: DisplayTuning;
  onChange: (next: DisplayTuning) => void;
  onClose: () => void;
}

const DEFAULT_TUNING: Pick<
  DisplayTuning,
  'peakBrightnessNits' | 'colorSaturation' | 'blackLevelLift' | 'toneCurveSharpness'
> = {
  peakBrightnessNits: 1000,
  colorSaturation: 50,
  blackLevelLift: 0,
  toneCurveSharpness: 50,
};

const PARAM_DOCS = [
  {
    key: 'peakBrightnessNits' as const,
    name: 'HDR 峰值亮度（Nits）',
    effect: '决定太阳、爆炸、霓虹灯等高光能有多亮。',
    tip: '设得高于显示器真实峰值容易高光泛白；已完成系统 HDR 校准时无需反复调整。',
  },
  {
    key: 'colorSaturation' as const,
    name: '色彩饱和度',
    effect: '控制画面颜色的鲜艳与浓淡程度。',
    tip: '50% 接近原色；适度提高更有动漫/电影感，过高会导致肤色发红或溢色。',
  },
  {
    key: 'blackLevelLift' as const,
    name: '黑位抬升',
    effect: '提亮夜景、洞穴等最暗区域。',
    tip: '提高后暗处敌人/细节更清晰，但纯黑会发灰、画面通透感下降。',
  },
  {
    key: 'toneCurveSharpness' as const,
    name: 'HDR 色调曲线锐度',
    effect: '调节明暗过渡的陡峭程度（类似反差/立体感）。',
    tip: '越高画面越锐利通透，过高会让暗部死黑、亮部细节变硬。',
  },
];

/** Pure SVG/CSS stylized game-like sunset + silhouette scene for offline live comparison. */
function DemoScene({ style }: { style?: React.CSSProperties }) {
  return (
    <div className="relative h-full w-full overflow-hidden bg-slate-950" style={style}>
      {/* Sky gradient */}
      <div
        className="absolute inset-0"
        style={{
          background:
            'linear-gradient(180deg, #0b1026 0%, #1d2b53 28%, #6d3b6f 54%, #e06d53 76%, #ffd166 90%, #1a1025 100%)',
        }}
      />
      {/* Bright HDR sun disc */}
      <div
        className="absolute top-[22%] left-[56%] h-24 w-24 -translate-x-1/2 rounded-full"
        style={{
          background:
            'radial-gradient(circle, #ffffff 0%, #fff7cc 28%, rgba(255,196,61,0.75) 55%, rgba(255,120,40,0) 76%)',
          boxShadow: '0 0 60px 18px rgba(255, 200, 90, 0.55)',
        }}
      />
      {/* Distant mountains */}
      <svg viewBox="0 0 800 320" preserveAspectRatio="none" className="absolute inset-0 h-full w-full">
        <path
          d="M0,220 L110,150 L220,205 L350,120 L490,195 L610,138 L730,190 L800,155 L800,320 L0,320 Z"
          fill="#262040"
          opacity="0.88"
        />
        <path
          d="M0,248 L150,195 L290,238 L440,178 L580,228 L710,185 L800,218 L800,320 L0,320 Z"
          fill="#11101d"
        />
        {/* Water reflection strip */}
        <rect x="0" y="252" width="800" height="68" fill="#090a14" />
        <ellipse cx="448" cy="272" rx="110" ry="12" fill="#ffd166" opacity="0.45" />
        <ellipse cx="448" cy="288" rx="70" ry="7" fill="#ff9f43" opacity="0.35" />
        {/* Deep shadow crate/pillar on left to inspect black level */}
        <rect x="28" y="160" width="76" height="160" fill="#05060b" />
        <rect x="38" y="176" width="22" height="28" fill="#131624" />
        <rect x="68" y="176" width="22" height="28" fill="#1c2033" />
        <rect x="38" y="218" width="52" height="12" fill="#181b2b" />
        {/* Neon accent bars on right */}
        <rect x="676" y="206" width="6" height="58" rx="3" fill="#22d3ee" />
        <rect x="692" y="190" width="6" height="74" rx="3" fill="#f43f5e" />
        <rect x="708" y="218" width="6" height="46" rx="3" fill="#f59e0b" />
      </svg>
      {/* Subtle grayscale & highlight reference chips */}
      <div className="absolute bottom-3 left-3 flex items-center gap-1 rounded-md bg-black/50 p-1 backdrop-blur-sm">
        {['#030305', '#141418', '#333640', '#707582', '#d4d8e0', '#ffffff'].map((hex) => (
          <span key={hex} className="h-3 w-4 rounded-[2px]" style={{ backgroundColor: hex }} />
        ))}
      </div>
    </div>
  );
}

function buildSimulatedFilter(t: DisplayTuning): React.CSSProperties {
  // Map tuning parameters into intuitive live visual simulation:
  // Peak brightness: 400..2000 (1000 baseline -> 1.0)
  const brightness = 0.8 + ((t.peakBrightnessNits - 400) / 1600) * 0.45 + (t.blackLevelLift / 100) * 0.14;
  // Color saturation: 0..100 (50 baseline -> 1.0)
  const saturate = 0.35 + (t.colorSaturation / 100) * 1.3;
  // Tone curve sharpness + black level lift opposing contrast
  const contrast = 0.78 + (t.toneCurveSharpness / 100) * 0.55 - (t.blackLevelLift / 100) * 0.28;
  return {
    filter: `brightness(${brightness.toFixed(2)}) saturate(${saturate.toFixed(2)}) contrast(${Math.max(0.55, contrast).toFixed(2)})`,
  };
}

export function TuningPreviewModal({ open, tuning, onChange, onClose }: Props) {
  const [split, setSplit] = useState(50);
  const draggingRef = useRef(false);
  const stageRef = useRef<HTMLDivElement>(null);

  function updateSplitFromClientX(clientX: number) {
    const el = stageRef.current;
    if (!el) return;
    const rect = el.getBoundingClientRect();
    const pct = ((clientX - rect.left) / rect.width) * 100;
    setSplit(Math.max(5, Math.min(95, pct)));
  }

  return (
    <Modal open={open} title="画质参数实时对比预览" onClose={onClose} maxWidth="max-w-3xl">
      <div className="space-y-4">
        {/* Honest capability banner */}
        <div className="flex items-start gap-2 rounded-xl border border-amber-200/80 bg-amber-50/75 px-3 py-2 text-[11px] leading-relaxed text-amber-900">
          <Info className="mt-0.5 h-3.5 w-3.5 shrink-0 text-amber-500" />
          <span>
            以下画面为<strong>参数原理实时模拟</strong>（左：原始基准，右：调整后效果），帮助你直观理解各参数对高光、暗部与色彩的影响。启动游戏时实际下发到 Windows 的是 <strong>HDR 开关、刷新率与电源计划</strong>，不会覆盖你在 Windows HDR 校准中的 ICC 配置文件。
          </span>
        </div>

        {/* Interactive split comparison stage */}
        <div
          ref={stageRef}
          className="relative h-56 w-full cursor-ew-resize overflow-hidden rounded-2xl border border-slate-200 shadow-inner select-none"
          onPointerDown={(e) => {
            draggingRef.current = true;
            e.currentTarget.setPointerCapture(e.pointerId);
            updateSplitFromClientX(e.clientX);
          }}
          onPointerMove={(e) => {
            if (!draggingRef.current) return;
            updateSplitFromClientX(e.clientX);
          }}
          onPointerUp={() => {
            draggingRef.current = false;
          }}
        >
          {/* Base: Before (left) */}
          <DemoScene />
          {/* Overlay: After (right), clipped from left edge */}
          <div
            className="absolute inset-0"
            style={{ clipPath: `inset(0 0 0 ${split}%)` }}
          >
            <DemoScene style={buildSimulatedFilter(tuning)} />
          </div>

          {/* Corner labels */}
          <span className="pointer-events-none absolute top-2.5 left-2.5 rounded-full bg-black/60 px-2.5 py-0.5 text-[11px] font-medium text-white backdrop-blur-sm">
            原始基准
          </span>
          <span className="pointer-events-none absolute top-2.5 right-2.5 rounded-full bg-amber-500/90 px-2.5 py-0.5 text-[11px] font-semibold text-white shadow">
            调整后效果
          </span>

          {/* Split handle */}
          <div
            className="pointer-events-none absolute top-0 bottom-0 w-0.5 bg-white shadow-[0_0_8px_rgba(0,0,0,0.65)]"
            style={{ left: `${split}%` }}
          >
            <div className="absolute top-1/2 left-1/2 flex h-8 w-8 -translate-x-1/2 -translate-y-1/2 items-center justify-center rounded-full border border-white/80 bg-slate-900/75 text-white shadow-lg backdrop-blur-sm">
              <MoveHorizontal className="h-4 w-4" />
            </div>
          </div>
        </div>

        {/* Live sliders with plain-Chinese explanations */}
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
          {PARAM_DOCS.map((doc) => {
            const isNits = doc.key === 'peakBrightnessNits';
            const val = tuning[doc.key];
            return (
              <div key={doc.key} className="rounded-xl border border-slate-200/80 bg-slate-50/75 p-3">
                <div className="mb-1 flex items-center justify-between text-xs">
                  <span className="font-semibold text-slate-900">{doc.name}</span>
                  <span className="font-bold text-amber-600">{isNits ? `${val}` : `${val}%`}</span>
                </div>
                <input
                  type="range"
                  min={isNits ? 400 : 0}
                  max={isNits ? 2000 : 100}
                  step={isNits ? 50 : 1}
                  value={val}
                  onChange={(e) => onChange({ ...tuning, [doc.key]: Number(e.target.value) })}
                  className="helios-slider"
                />
                <div className="mt-1.5 text-[11px] leading-snug text-slate-600">
                  <div>{doc.effect}</div>
                  <div className="mt-0.5 text-slate-400">{doc.tip}</div>
                </div>
              </div>
            );
          })}
        </div>

        {/* Tone mapping quick glossary + reset */}
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl bg-slate-100/80 px-3 py-2 text-[11px] text-slate-600">
          <div>
            <strong>色调映射参考：</strong>
            <span className="ml-1">HGIG = 按系统校准精确裁剪（推荐） • DTM = 动态提亮更艳丽 • 标准 = 默认曲线</span>
          </div>
          <button
            type="button"
            onClick={() => onChange({ ...tuning, ...DEFAULT_TUNING })}
            className="inline-flex cursor-pointer items-center gap-1 rounded-lg border border-slate-200 bg-white px-2.5 py-1 font-medium text-slate-700 hover:border-amber-300 hover:text-amber-700"
          >
            <RotateCcw className="h-3 w-3" />
            恢复默认
          </button>
        </div>
      </div>
    </Modal>
  );
}
