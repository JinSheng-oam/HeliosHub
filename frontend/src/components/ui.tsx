import React, { useEffect, useRef, useState } from 'react';
import { Check, ChevronDown, X } from 'lucide-react';

export function BrandLogo() {
  return (
    <div className="flex items-center gap-2.5">
      <img
        src="/icon.png"
        alt="HeliosHub"
        className="h-8 w-8 shrink-0 rounded-lg shadow-sm"
      />
      <span className="text-[19px] font-bold tracking-tight text-slate-900">HeliosHub</span>
    </div>
  );
}

interface ToggleProps {
  checked: boolean;
  onChange: (next: boolean) => void;
  disabled?: boolean;
  size?: 'sm' | 'md';
  label?: string;
}

export function Toggle({ checked, onChange, disabled, size = 'md', label }: ToggleProps) {
  const trackCls = size === 'sm' ? 'h-5 w-9' : 'h-[22px] w-10';
  const knobCls = size === 'sm' ? 'h-3.5 w-3.5' : 'h-4 w-4';
  const translateCls = size === 'sm' ? (checked ? 'translate-x-[18px]' : 'translate-x-[3px]') : checked ? 'translate-x-[20px]' : 'translate-x-[3px]';

  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={label}
      disabled={disabled}
      onClick={() => onChange(!checked)}
      className={`relative inline-flex shrink-0 cursor-pointer items-center rounded-full transition-colors duration-200 focus:outline-none focus:ring-2 focus:ring-amber-400/50 disabled:cursor-not-allowed disabled:opacity-50 ${trackCls} ${
        checked ? 'bg-amber-500 shadow-[0_0_8px_rgba(245,158,11,0.35)]' : 'bg-slate-200'
      }`}
    >
      <span
        className={`inline-block rounded-full bg-white shadow-sm transition-transform duration-200 ${knobCls} ${translateCls}`}
      />
    </button>
  );
}

export function Modal({
  open,
  title,
  onClose,
  children,
  maxWidth = 'max-w-lg',
}: {
  open: boolean;
  title: string;
  onClose: () => void;
  children: React.ReactNode;
  maxWidth?: string;
}) {
  if (!open) return null;
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/30 p-4 backdrop-blur-[2px]">
      <div className={`w-full ${maxWidth} rounded-2xl border border-slate-200/80 bg-white/95 p-5 shadow-2xl`}>
        <div className="mb-4 flex items-center justify-between">
          <h3 className="text-[16px] font-semibold text-slate-900">{title}</h3>
          <button
            type="button"
            onClick={onClose}
            className="rounded-lg p-1 text-slate-400 transition hover:bg-slate-100 hover:text-slate-700"
          >
            <X className="h-4 w-4" />
          </button>
        </div>
        {children}
      </div>
    </div>
  );
}

export interface SelectOption<T extends string | number = string> {
  value: T;
  label: string;
  description?: string;
}

interface SelectProps<T extends string | number = string> {
  value: T;
  options: Array<SelectOption<T>>;
  onChange: (value: T) => void;
  placeholder?: string;
  className?: string;
  fullWidth?: boolean;
  align?: 'left' | 'right';
}

export function Select<T extends string | number = string>({
  value,
  options,
  onChange,
  placeholder = '请选择',
  className = '',
  fullWidth = false,
  align = 'left',
}: SelectProps<T>) {
  const [open, setOpen] = useState(false);
  const [openUp, setOpenUp] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);

  const selected = options.find((opt) => opt.value === value);

  useEffect(() => {
    if (!open) return;
    function handleOutside(e: MouseEvent) {
      if (rootRef.current && !rootRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    }
    function handleKey(e: KeyboardEvent) {
      if (e.key === 'Escape') setOpen(false);
    }
    document.addEventListener('mousedown', handleOutside);
    document.addEventListener('keydown', handleKey);
    return () => {
      document.removeEventListener('mousedown', handleOutside);
      document.removeEventListener('keydown', handleKey);
    };
  }, [open]);

  return (
    <div
      ref={rootRef}
      className={`relative ${fullWidth ? 'w-full' : 'inline-block min-w-[148px]'} ${className}`}
    >
      <button
        type="button"
        aria-haspopup="listbox"
        aria-expanded={open}
        onClick={() => {
          if (!open && rootRef.current) {
            const rect = rootRef.current.getBoundingClientRect();
            const estimatedHeight = Math.min(240, options.length * 52 + 16);
            setOpenUp(rect.bottom + estimatedHeight > window.innerHeight - 16 && rect.top > estimatedHeight);
          }
          setOpen((v) => !v);
        }}
        className={`flex w-full cursor-pointer items-center justify-between gap-2.5 rounded-xl border bg-white/90 px-3 py-2 text-left text-xs font-medium text-slate-800 shadow-[0_1px_2px_rgba(15,23,42,0.04)] backdrop-blur-md transition focus:outline-none ${
          open
            ? 'border-amber-400 bg-white ring-2 ring-amber-400/20'
            : 'border-slate-200/85 hover:border-amber-300/80 hover:bg-white'
        }`}
      >
        <span className={`truncate ${selected ? 'text-slate-800' : 'text-slate-400'}`}>
          {selected ? selected.label : placeholder}
        </span>
        <ChevronDown
          className={`h-3.5 w-3.5 shrink-0 text-slate-400 transition-transform duration-150 ${
            open ? 'rotate-180 text-amber-500' : ''
          }`}
        />
      </button>

      {open && (
        <div
          role="listbox"
          className={`absolute z-50 max-h-60 min-w-full w-max max-w-[270px] overflow-y-auto rounded-xl border border-slate-200/80 bg-white/95 p-1 shadow-[0_12px_32px_rgba(15,23,42,0.14)] backdrop-blur-xl ${
            openUp ? 'bottom-full mb-1.5' : 'mt-1.5'
          } ${align === 'right' ? 'right-0' : 'left-0'}`}
        >
          {options.length === 0 ? (
            <div className="px-3 py-2 text-xs text-slate-400">{placeholder}</div>
          ) : (
            options.map((opt) => {
              const active = opt.value === value;
              return (
                <button
                  key={String(opt.value)}
                  type="button"
                  role="option"
                  aria-selected={active}
                  onClick={() => {
                    onChange(opt.value);
                    setOpen(false);
                  }}
                  className={`flex w-full cursor-pointer items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-left text-xs transition ${
                    active
                      ? 'bg-amber-50 font-semibold text-amber-800'
                      : 'font-medium text-slate-700 hover:bg-slate-100/90 hover:text-slate-900'
                  }`}
                >
                  <div className="min-w-0 flex-1">
                    <div className="truncate">{opt.label}</div>
                    {opt.description && (
                      <div
                        className={`mt-0.5 text-[10px] leading-snug font-normal ${
                          active ? 'text-amber-700/80' : 'text-slate-400'
                        }`}
                      >
                        {opt.description}
                      </div>
                    )}
                  </div>
                  {active && <Check className="h-3.5 w-3.5 shrink-0 text-amber-500" />}
                </button>
              );
            })
          )}
        </div>
      )}
    </div>
  );
}

const posterGradients = [
  'from-slate-800 via-indigo-950 to-amber-900/90',
  'from-zinc-900 via-slate-800 to-cyan-900/90',
  'from-stone-900 via-amber-950 to-orange-800/80',
  'from-slate-900 via-purple-950 to-fuchsia-900/80',
  'from-emerald-950 via-teal-900 to-slate-900',
  'from-sky-950 via-blue-900 to-indigo-950',
];

function hashIndex(s: string): number {
  let h = 0;
  for (let i = 0; i < s.length; i++) {
    h = (h * 31 + s.charCodeAt(i)) >>> 0;
  }
  return h % posterGradients.length;
}

export function CoverArt({
  title,
  src,
  className = '',
  showTitleOverlay = true,
}: {
  title: string;
  src?: string;
  className?: string;
  showTitleOverlay?: boolean;
}) {
  const [failedSrc, setFailedSrc] = useState<string>('');
  if (src && src !== failedSrc) {
    return (
      <div className={`relative overflow-hidden bg-slate-900 ${className}`}>
        <img
          src={src}
          alt={title}
          loading="lazy"
          onError={() => setFailedSrc(src)}
          className="h-full w-full object-cover"
        />
      </div>
    );
  }
  const grad = posterGradients[hashIndex(title)];
  return (
    <div className={`relative flex items-end overflow-hidden bg-gradient-to-br ${grad} ${className}`}>
      <div className="pointer-events-none absolute inset-0 bg-[radial-gradient(circle_at_70%_25%,rgba(245,158,11,0.28),transparent_55%)]" />
      {showTitleOverlay && (
        <div className="relative z-10 w-full bg-gradient-to-t from-black/75 via-black/30 to-transparent p-3">
          <div className="line-clamp-2 text-sm font-bold tracking-wide text-white/95 uppercase drop-shadow">
            {title}
          </div>
        </div>
      )}
    </div>
  );
}
