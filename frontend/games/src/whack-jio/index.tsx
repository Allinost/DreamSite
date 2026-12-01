import {
  Badge,
  Button,
  defineModule,
  LinkButton,
  type TypedModuleProps,
} from '@dreamsite/baseline';
import {
  Maximize2,
  Minimize2,
  PawPrint,
  Play,
  RotateCcw,
  Sparkles,
  Timer,
  Trophy,
} from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { z } from 'zod';
import './styles.css';

const WhackJioConfigSchema = z.object({
  title: z.string().default('击 jio'),
  eyebrow: z.string().default('WHACK A JIO'),
  subtitle: z.string().default('九只小狗在软垫缝里钻来钻去，jiojio 会从不同位置伸出来。'),
  roundSeconds: z.number().int().min(10).max(120).default(30),
  activeEmoji: z.string().default('🐾'),
  bestKey: z.string().default('dreamsite.whack-jio.best'),
  footer: z.string().default('16 处 jio 洞，打中得分；打空会吓到旁边的小狗。'),
});

type WhackJioConfig = z.output<typeof WhackJioConfigSchema>;
const defaultConfig = WhackJioConfigSchema.parse({});

interface HolePosition {
  id: string;
  x: number;
  y: number;
}

// Deliberately irregular: 16 holes, offset rows. Not a 3x3 grid.
const HOLE_POSITIONS: HolePosition[] = [
  { id: 'jio-1', x: 6, y: 5 },
  { id: 'jio-2', x: 28, y: 5 },
  { id: 'jio-3', x: 50, y: 5 },
  { id: 'jio-4', x: 72, y: 5 },
  { id: 'jio-5', x: 16, y: 27 },
  { id: 'jio-6', x: 38, y: 27 },
  { id: 'jio-7', x: 60, y: 27 },
  { id: 'jio-8', x: 80, y: 27 },
  { id: 'jio-9', x: 4, y: 50 },
  { id: 'jio-10', x: 26, y: 50 },
  { id: 'jio-11', x: 48, y: 50 },
  { id: 'jio-12', x: 70, y: 50 },
  { id: 'jio-13', x: 20, y: 73 },
  { id: 'jio-14', x: 42, y: 73 },
  { id: 'jio-15', x: 64, y: 73 },
  { id: 'jio-16', x: 82, y: 73 },
];

type GameStatus = 'idle' | 'playing' | 'finished';

function readBest(key: string): number {
  if (typeof window === 'undefined') {
    return 0;
  }

  const value = Number.parseInt(localStorage.getItem(key) ?? '0', 10);
  return Number.isFinite(value) ? value : 0;
}

function WhackJioGame({
  config,
  fullPage = false,
}: {
  config: WhackJioConfig;
  fullPage?: boolean;
}) {
  const surfaceRef = useRef<HTMLDivElement>(null);
  const [status, setStatus] = useState<GameStatus>('idle');
  const [score, setScore] = useState(0);
  const [misses, setMisses] = useState(0);
  const [timeLeft, setTimeLeft] = useState(config.roundSeconds);
  const [activeHole, setActiveHole] = useState<number | null>(null);
  const [best, setBest] = useState(() => readBest(config.bestKey));
  const [isFullscreen, setIsFullscreen] = useState(false);
  const [lastHit, setLastHit] = useState<number | null>(null);

  useEffect(() => {
    const onChange = () => {
      setIsFullscreen(document.fullscreenElement === surfaceRef.current);
    };

    document.addEventListener('fullscreenchange', onChange);

    return () => document.removeEventListener('fullscreenchange', onChange);
  }, []);

  useEffect(() => {
    if (status !== 'playing') {
      setActiveHole(null);
      return;
    }

    const spawn = window.setInterval(() => {
      setActiveHole((current) => current ?? Math.floor(Math.random() * HOLE_POSITIONS.length));
    }, 620);
    const hide = window.setInterval(() => setActiveHole(null), 920);

    return () => {
      window.clearInterval(spawn);
      window.clearInterval(hide);
    };
  }, [status]);

  useEffect(() => {
    if (status !== 'playing') {
      return;
    }

    const timer = window.setInterval(() => {
      setTimeLeft((current) => Math.max(0, current - 1));
    }, 1000);

    return () => window.clearInterval(timer);
  }, [status]);

  useEffect(() => {
    if (status === 'playing' && timeLeft === 0) {
      setStatus('finished');
    }
  }, [status, timeLeft]);

  useEffect(() => {
    if (status !== 'finished') {
      return;
    }

    setActiveHole(null);
    setBest((current) => {
      const next = Math.max(current, score);

      if (typeof window !== 'undefined') {
        localStorage.setItem(config.bestKey, String(next));
      }

      return next;
    });
  }, [config.bestKey, score, status]);

  function start() {
    setScore(0);
    setMisses(0);
    setTimeLeft(config.roundSeconds);
    setLastHit(null);
    setStatus('playing');
  }

  function reset() {
    setStatus('idle');
    setScore(0);
    setMisses(0);
    setTimeLeft(config.roundSeconds);
    setActiveHole(null);
    setLastHit(null);
  }

  function hit(index: number) {
    if (status !== 'playing') {
      return;
    }

    if (index === activeHole) {
      setScore((current) => current + 1);
      setActiveHole(null);
      setLastHit(index);
      return;
    }

    setMisses((current) => current + 1);
  }

  async function toggleFullscreen() {
    try {
      if (document.fullscreenElement) {
        await document.exitFullscreen();
      } else {
        await surfaceRef.current?.requestFullscreen();
      }
    } catch {
      // Browser may reject fullscreen outside a user gesture; the button remains usable.
    }
  }

  const isPlaying = status === 'playing';

  return (
    <div
      ref={surfaceRef}
      className={[
        'whack-jio-surface ds-surface overflow-hidden rounded-[var(--ds-radius-lg)] shadow-[var(--ds-shadow-card)]',
        fullPage ? 'min-h-[calc(100vh-8rem)]' : '',
      ].join(' ')}
    >
      <div className="flex flex-wrap items-start justify-between gap-3 border-b border-[var(--jio-line)] p-5">
        <div>
          <p className="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-[0.24em] text-[var(--jio-muted)]">
            <PawPrint className="size-3 text-[var(--jio-accent)]" />
            {config.eyebrow}
          </p>
          <h3 className="ds-display mt-2 text-xl font-semibold text-[var(--jio-ink)]">
            {config.title}
          </h3>
          <p className="mt-1 text-[11px] leading-5 text-[var(--jio-muted)]">{config.subtitle}</p>
        </div>
        <div className="flex items-center gap-2">
          <Badge variant="outline" className="gap-1">
            <Trophy className="size-3" />
            最佳 {best}
          </Badge>
          <Button
            variant="ghost"
            size="icon"
            className="size-8"
            onClick={toggleFullscreen}
            aria-label="切换全屏"
          >
            {isFullscreen ? <Minimize2 className="size-4" /> : <Maximize2 className="size-4" />}
          </Button>
        </div>
      </div>

      <div className="p-4 sm:p-5">
        <div className="mb-4 grid grid-cols-3 gap-2 text-center">
          <div className="rounded-[var(--jio-radius)] bg-[var(--jio-soft)] px-2 py-2">
            <p className="text-[9px] uppercase tracking-[0.16em] text-[var(--jio-muted)]">命中</p>
            <p className="ds-display mt-0.5 text-lg font-semibold text-[var(--jio-accent)]">
              {score}
            </p>
          </div>
          <div className="rounded-[var(--jio-radius)] bg-[var(--jio-soft)] px-2 py-2">
            <p className="text-[9px] uppercase tracking-[0.16em] text-[var(--jio-muted)]">倒计时</p>
            <p className="ds-display mt-0.5 text-lg font-semibold text-[var(--jio-ink)]">
              {timeLeft}s
            </p>
          </div>
          <div className="rounded-[var(--jio-radius)] bg-[var(--jio-soft)] px-2 py-2">
            <p className="text-[9px] uppercase tracking-[0.16em] text-[var(--jio-muted)]">打空</p>
            <p className="ds-display mt-0.5 text-lg font-semibold text-[var(--jio-muted)]">
              {misses}
            </p>
          </div>
        </div>

        <div className="whack-jio-board relative mx-auto aspect-square w-full max-w-[36rem]">
          {HOLE_POSITIONS.map((hole, index) => {
            const active = activeHole === index;
            const justHit = lastHit === index;

            return (
              <button
                key={hole.id}
                type="button"
                onClick={() => hit(index)}
                aria-label={`第 ${index + 1} 个 jio`}
                style={{ left: `${hole.x}%`, top: `${hole.y}%` }}
                className={[
                  'whack-jio-hole group absolute flex aspect-square w-[17%] items-center justify-center rounded-[var(--jio-radius)] border border-[var(--jio-line)] bg-[var(--jio-hole)] transition duration-150',
                  active ? 'is-active' : '',
                  justHit ? 'is-hit' : '',
                ].join(' ')}
              >
                <span className="absolute left-1.5 top-1 text-[8px] text-[var(--jio-muted)] opacity-55 sm:left-2 sm:top-1.5 sm:text-[9px]">
                  jio {index + 1}
                </span>
                <span className="whack-jio-paw text-2xl transition-transform duration-150 sm:text-3xl">
                  {active ? config.activeEmoji : '·'}
                </span>
                <span className="whack-jio-shadow absolute bottom-1.5 h-1.5 w-6 rounded-full bg-[var(--jio-shadow)] opacity-60 blur-[1px] sm:bottom-2 sm:w-8" />
              </button>
            );
          })}
        </div>

        <div className="mt-4 flex flex-wrap items-center justify-between gap-2">
          <p className="inline-flex items-center gap-1 text-[10px] text-[var(--jio-muted)]">
            <Sparkles className="size-3 text-[var(--jio-pink)]" />
            {config.footer}
          </p>
          <div className="flex gap-2">
            {isPlaying ? (
              <Button variant="outline" size="sm" onClick={reset}>
                <RotateCcw className="size-3.5" />
                重开
              </Button>
            ) : (
              <Button size="sm" onClick={start}>
                <Play className="size-3.5" />
                {status === 'finished' ? '再玩一局' : '开始'}
              </Button>
            )}
          </div>
        </div>

        {status === 'finished' ? (
          <div className="mt-3 rounded-[var(--jio-radius)] border border-[var(--jio-accent)]/30 bg-[var(--jio-soft)] px-3 py-2 text-center text-[11px] text-[var(--jio-ink)]">
            时间到！你打中了 {score} 个 jio，打空 {misses} 次。
          </div>
        ) : null}
      </div>

      <div className="flex items-center justify-between gap-2 border-t border-[var(--jio-line)] px-4 py-2.5 text-[10px] text-[var(--jio-muted)]">
        <span className="inline-flex items-center gap-1">
          <Timer className="size-3" />
          {config.roundSeconds} 秒一局
        </span>
        <span>{isFullscreen ? '全屏模式 · Esc 退出' : '可全屏放大'}</span>
      </div>
    </div>
  );
}

function WhackJioPreview({ config }: { config: WhackJioConfig }) {
  return (
    <div className="whack-jio-surface ds-surface overflow-hidden rounded-[var(--ds-radius-lg)] shadow-[var(--ds-shadow-card)]">
      <div className="border-b border-[var(--jio-line)] p-5">
        <p className="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-[0.24em] text-[var(--jio-muted)]">
          <PawPrint className="size-3 text-[var(--jio-accent)]" />
          {config.eyebrow}
        </p>
        <h3 className="ds-display mt-2 text-xl font-semibold text-[var(--jio-ink)]">
          {config.title}
        </h3>
        <p className="mt-1 text-[11px] leading-5 text-[var(--jio-muted)]">{config.subtitle}</p>
      </div>

      <div className="p-4">
        <div className="whack-jio-board relative mx-auto aspect-square w-full max-w-[22rem]">
          {HOLE_POSITIONS.map((hole, index) => (
            <div
              key={hole.id}
              style={{ left: `${hole.x}%`, top: `${hole.y}%` }}
              className={[
                'absolute flex aspect-square w-[17%] items-center justify-center rounded-[var(--jio-radius)] border border-[var(--jio-line)] bg-[var(--jio-hole)]',
                index === 5 ? 'is-active' : '',
              ].join(' ')}
            >
              <span className="whack-jio-paw text-xl">
                {index === 5 ? config.activeEmoji : '·'}
              </span>
            </div>
          ))}
        </div>
        <div className="mt-4 flex items-center justify-between gap-2">
          <Badge variant="outline">16 处 jio 洞</Badge>
          <LinkButton href="/whack-jio" size="sm">
            <Play className="size-3.5" />
            进入游戏
          </LinkButton>
        </div>
      </div>
    </div>
  );
}

function WhackJioModule({ config }: TypedModuleProps<WhackJioConfig>) {
  return <WhackJioPreview config={config} />;
}

function WhackJioPage({ config }: TypedModuleProps<WhackJioConfig>) {
  return (
    <div className="mx-auto max-w-4xl">
      <WhackJioGame config={config} fullPage />
      <p className="mt-4 text-center text-[10px] leading-5 text-[var(--ds-color-text-muted)]">
        点「全屏」可以把软垫铺满整个屏幕。按 Esc 退出。
      </p>
    </div>
  );
}

export const whackJioModule = defineModule<WhackJioConfig>({
  manifest: {
    id: 'whack-jio',
    name: '击 jio',
    version: '1.0.0',
    apiVersion: 1,
    minBaseline: '>=0.1.0',
    category: 'play',
    description: '不规则击 jio 小游戏：16 处软垫洞随机伸出 jiojio，点中得分，可全屏游玩。',
    icon: 'paw-print',
    slots: ['grid', 'main'],
    sizes: ['md', 'lg'],
    routes: [{ path: '/whack-jio', label: '击 jio' }],
    nav: { label: '击 jio', order: 30, icon: 'paw-print' },
    capabilities: ['storage:site'],
    permissions: ['data:game'],
    configSchema: WhackJioConfigSchema,
    defaultConfig,
    data: {
      collections: ['scores'],
      exportable: true,
      deleteOnUninstall: false,
    },
    aiTools: [
      {
        name: 'game.start_whack_jio',
        description: '邀请站主玩一局击 jio。',
        sideEffect: true,
        requiresConfirmation: true,
      },
    ],
  },
  Component: WhackJioModule,
  Page: WhackJioPage,
});

export type { WhackJioConfig };
export { WhackJioConfigSchema };
