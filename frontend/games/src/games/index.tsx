import { Badge, Button, defineModule, type TypedModuleProps } from '@dreamsite/baseline';
import { Heart, Lock, RefreshCw, Sparkles, Swords } from 'lucide-react';
import { useState } from 'react';
import { z } from 'zod';

const GamesConfigSchema = z.object({
  games: z.array(z.enum(['rps', 'memory'])).default(['rps', 'memory']),
  dailyLimit: z.number().int().min(1).max(99).default(3),
  title: z.string().default('和澪玩一局'),
});

type GamesConfig = z.output<typeof GamesConfigSchema>;
const defaultConfig = GamesConfigSchema.parse({});

type Choice = 'rock' | 'paper' | 'scissors';
type Outcome = 'win' | 'lose' | 'draw';

const choices: Array<{ id: Choice; label: string; emoji: string }> = [
  { id: 'rock', label: '石头', emoji: '✊' },
  { id: 'paper', label: '布', emoji: '✋' },
  { id: 'scissors', label: '剪刀', emoji: '✌️' },
];

const choiceEmoji: Record<Choice, string> = {
  rock: '✊',
  paper: '✋',
  scissors: '✌️',
};

const outcomeLabels: Record<Outcome, string> = {
  win: '你赢了',
  lose: '澪赢了',
  draw: '平局',
};

function judge(player: Choice, opponent: Choice): Outcome {
  if (player === opponent) {
    return 'draw';
  }

  const wins =
    (player === 'rock' && opponent === 'scissors') ||
    (player === 'paper' && opponent === 'rock') ||
    (player === 'scissors' && opponent === 'paper');

  return wins ? 'win' : 'lose';
}

function GamesSurface({ config }: { config: GamesConfig }) {
  const [player, setPlayer] = useState<Choice | null>(null);
  const [opponent, setOpponent] = useState<Choice | null>(null);
  const [outcome, setOutcome] = useState<Outcome | null>(null);
  const [score, setScore] = useState({ win: 0, lose: 0, draw: 0 });
  const [round, setRound] = useState(0);

  function play(choice: Choice) {
    const opponentChoice = choices[Math.floor(Math.random() * choices.length)]?.id ?? 'rock';
    const result = judge(choice, opponentChoice);

    setPlayer(choice);
    setOpponent(opponentChoice);
    setOutcome(result);
    setRound((current) => current + 1);
    setScore((current) => ({ ...current, [result]: current[result] + 1 }));
  }

  function reset() {
    setPlayer(null);
    setOpponent(null);
    setOutcome(null);
    setRound(0);
    setScore({ win: 0, lose: 0, draw: 0 });
  }

  return (
    <div className="ds-surface overflow-hidden rounded-[var(--ds-radius-lg)] shadow-[var(--ds-shadow-card)]">
      <div className="flex items-start justify-between gap-3 border-b border-[var(--ds-color-border)] p-5">
        <div>
          <p className="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-[0.24em] text-[var(--ds-color-text-muted)]">
            <Swords className="size-3 text-[var(--ds-color-brand)]" />
            PLAY TOGETHER
          </p>
          <h3 className="ds-display mt-2 text-lg font-semibold text-[var(--ds-color-text)]">
            {config.title}
          </h3>
          <p className="mt-1 text-[11px] text-[var(--ds-color-text-muted)]">
            石头剪刀布 · 第 {round} 局
          </p>
        </div>
        <Badge variant="outline">每日 {config.dailyLimit} 次</Badge>
      </div>

      <div className="p-5">
        <div className="flex items-center justify-center gap-6 py-4 sm:gap-10">
          <div className="text-center">
            <div className="flex size-16 items-center justify-center rounded-full border border-[var(--ds-color-border)] bg-[var(--ds-color-bg)] text-3xl">
              {player ? choiceEmoji[player] : '·'}
            </div>
            <p className="mt-2 text-[10px] text-[var(--ds-color-text-muted)]">你</p>
          </div>
          <div className="text-center">
            <p className="ds-hand text-xl text-[var(--ds-color-brand)]">VS</p>
            <p className="mt-1 text-[10px] text-[var(--ds-color-text-muted)]">
              {outcome ? outcomeLabels[outcome] : '选一个'}
            </p>
          </div>
          <div className="text-center">
            <div className="flex size-16 items-center justify-center rounded-full border border-[var(--ds-color-border)] bg-[var(--ds-color-bg)] text-3xl">
              {opponent ? choiceEmoji[opponent] : '·'}
            </div>
            <p className="mt-2 text-[10px] text-[var(--ds-color-text-muted)]">澪</p>
          </div>
        </div>

        <div className="grid grid-cols-3 gap-2">
          {choices.map((choice) => (
            <button
              key={choice.id}
              type="button"
              onClick={() => play(choice.id)}
              className="group rounded-[var(--ds-radius-md)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg)]/40 px-2 py-3 text-center transition hover:-translate-y-0.5 hover:border-[var(--ds-color-brand)] hover:bg-[var(--ds-color-bg-elevated)]"
            >
              <span className="block text-2xl transition group-hover:scale-110">
                {choice.emoji}
              </span>
              <span className="mt-1 block text-[10px] text-[var(--ds-color-text-muted)]">
                {choice.label}
              </span>
            </button>
          ))}
        </div>

        <div className="mt-4 flex items-center justify-between rounded-[var(--ds-radius-md)] bg-[var(--ds-color-bg)]/40 px-3 py-2">
          <div className="flex items-center gap-3 text-[10px] text-[var(--ds-color-text-muted)]">
            <span className="text-[var(--ds-color-success)]">胜 {score.win}</span>
            <span>平 {score.draw}</span>
            <span className="text-[var(--ds-color-danger)]">负 {score.lose}</span>
          </div>
          <button
            type="button"
            onClick={reset}
            className="inline-flex items-center gap-1 text-[10px] text-[var(--ds-color-text-muted)] transition hover:text-[var(--ds-color-brand)]"
          >
            <RefreshCw className="size-3" />
            重置
          </button>
        </div>

        <p className="mt-3 inline-flex items-center gap-1 text-[10px] text-[var(--ds-color-text-muted)]">
          <Heart className="size-3 text-[var(--ds-color-brand)]" />
          赢了会加一点好感度，输了的话……他大概会笑你。
        </p>
      </div>

      {config.games.includes('memory') ? (
        <div className="border-t border-[var(--ds-color-border)] p-4">
          <div className="flex items-center justify-between gap-3 rounded-[var(--ds-radius-md)] border border-dashed border-[var(--ds-color-border)] px-3 py-2.5">
            <div className="flex items-center gap-2">
              <Lock className="size-3.5 text-[var(--ds-color-text-muted)]" />
              <div>
                <p className="text-[11px] font-medium text-[var(--ds-color-text)]">翻牌记忆</p>
                <p className="text-[10px] text-[var(--ds-color-text-muted)]">
                  下一批开放 · 记住他说过的话
                </p>
              </div>
            </div>
            <Badge variant="muted">筹备中</Badge>
          </div>
        </div>
      ) : null}

      <div className="border-t border-[var(--ds-color-border)] px-4 py-2 text-center text-[10px] text-[var(--ds-color-text-muted)]">
        <Sparkles className="mr-1 inline size-3 text-[var(--ds-color-brand)]" />
        演示玩法，正式版会与好感度和剧情解锁联动。
      </div>
    </div>
  );
}

function GamesModule({ config }: TypedModuleProps<GamesConfig>) {
  return <GamesSurface config={config} />;
}

function GamesPage({ config }: TypedModuleProps<GamesConfig>) {
  return (
    <div className="mx-auto max-w-3xl">
      <GamesSurface config={config} />
      <div className="mt-5 grid gap-4 sm:grid-cols-2">
        {[
          ['默契问答', '关于澪的小问题，答对会解锁一句专属台词。'],
          ['每日抽签', '今天适合表白吗？让他替你抽一张。'],
        ].map(([title, text]) => (
          <div
            key={title}
            className="ds-surface rounded-[var(--ds-radius-lg)] border border-dashed border-[var(--ds-color-border)] p-5"
          >
            <p className="text-xs font-medium text-[var(--ds-color-text)]">{title}</p>
            <p className="mt-1.5 text-[10px] leading-5 text-[var(--ds-color-text-muted)]">{text}</p>
            <Button variant="ghost" size="sm" className="mt-3 px-0" disabled>
              即将开放
            </Button>
          </div>
        ))}
      </div>
    </div>
  );
}

export const gamesModule = defineModule<GamesConfig>({
  manifest: {
    id: 'games',
    name: '互动小游戏',
    version: '0.1.0',
    apiVersion: 1,
    minBaseline: '>=0.1.0',
    category: 'play',
    description: '猜拳、翻牌记忆等轻量互动，结果可与好感度、剧情解锁联动。',
    icon: 'gamepad-2',
    slots: ['main', 'aside'],
    sizes: ['md', 'lg'],
    routes: [{ path: '/games', label: '游戏' }],
    nav: { label: '游戏', order: 30, icon: 'gamepad-2' },
    capabilities: ['storage:site', 'ai:chat'],
    permissions: ['data:game'],
    configSchema: GamesConfigSchema,
    defaultConfig,
    data: {
      collections: ['sessions', 'scores'],
      exportable: true,
      deleteOnUninstall: false,
    },
    aiTools: [
      {
        name: 'game.start',
        description: '邀请站主开始一局小游戏。',
        sideEffect: true,
        requiresConfirmation: true,
      },
    ],
  },
  Component: GamesModule,
  Page: GamesPage,
});

export type { GamesConfig };
export { GamesConfigSchema };
