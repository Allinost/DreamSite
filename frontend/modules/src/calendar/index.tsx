import { Badge, Button, defineModule, type TypedModuleProps } from '@dreamsite/baseline';
import { CalendarDays, ChevronLeft, ChevronRight, Sparkles } from 'lucide-react';
import { useMemo, useState } from 'react';
import { z } from 'zod';
import './styles.css';

const CalendarConfigSchema = z.object({
  title: z.string().default('翻页日历'),
  eyebrow: z.string().default('JIOJIO CALENDAR'),
  weekStartsOn: z.enum(['monday', 'sunday']).default('monday'),
  footer: z.string().default('今天也要在软垫上好好休息。'),
  events: z
    .array(
      z.object({
        date: z.string().regex(/^\d{4}-\d{2}-\d{2}$/),
        label: z.string(),
        tone: z.enum(['brand', 'accent', 'muted']).default('brand'),
      }),
    )
    .default([]),
});

type CalendarConfig = z.output<typeof CalendarConfigSchema>;
const defaultConfig = CalendarConfigSchema.parse({});

const weekdaysMonday = ['一', '二', '三', '四', '五', '六', '日'];
const weekdaysSunday = ['日', '一', '二', '三', '四', '五', '六'];

function firstOfMonth(year: number, month: number): Date {
  return new Date(year, month, 1);
}

function pad(value: number): string {
  return String(value).padStart(2, '0');
}

function isoDate(year: number, month: number, day: number): string {
  return `${year}-${pad(month + 1)}-${pad(day)}`;
}

function todayISO(): string {
  const now = new Date();
  return isoDate(now.getFullYear(), now.getMonth(), now.getDate());
}

function CalendarSurface({ config }: { config: CalendarConfig }) {
  const today = todayISO();
  const [selected, setSelected] = useState(today);
  const [view, setView] = useState(() => {
    const date = new Date();
    return firstOfMonth(date.getFullYear(), date.getMonth());
  });
  const [direction, setDirection] = useState<'prev' | 'next'>('next');

  const year = view.getFullYear();
  const month = view.getMonth();
  const weekdays = config.weekStartsOn === 'monday' ? weekdaysMonday : weekdaysSunday;
  const eventsByDate = useMemo(() => {
    const map = new Map<string, CalendarConfig['events']>();

    for (const event of config.events) {
      const list = map.get(event.date) ?? [];
      list.push(event);
      map.set(event.date, list);
    }

    return map;
  }, [config.events]);

  const cells = useMemo(() => {
    const firstWeekday = firstOfMonth(year, month).getDay();
    const offset = config.weekStartsOn === 'monday' ? (firstWeekday + 6) % 7 : firstWeekday;
    const totalDays = new Date(year, month + 1, 0).getDate();
    const list: Array<{ date: string; day: number; current: boolean } | null> = [];

    for (let index = 0; index < offset; index += 1) {
      list.push(null);
    }

    for (let day = 1; day <= totalDays; day += 1) {
      list.push({ date: isoDate(year, month, day), day, current: true });
    }

    while (list.length % 7 !== 0 || list.length < 35) {
      list.push(null);
    }

    return list;
  }, [config.weekStartsOn, month, year]);

  const selectedEvents = eventsByDate.get(selected) ?? [];
  const monthLabel = new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: 'long',
  }).format(view);

  function changeMonth(delta: number) {
    setDirection(delta > 0 ? 'next' : 'prev');
    setView((current) => firstOfMonth(current.getFullYear(), current.getMonth() + delta));
  }

  function goToday() {
    const now = new Date();
    setDirection('next');
    setView(firstOfMonth(now.getFullYear(), now.getMonth()));
    setSelected(today);
  }

  return (
    <div className="flip-calendar ds-surface overflow-hidden rounded-[var(--ds-radius-lg)] shadow-[var(--ds-shadow-card)]">
      <div className="flex items-start justify-between gap-3 border-b border-[var(--cal-line)] p-5">
        <div>
          <p className="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-[0.24em] text-[var(--cal-muted)]">
            <CalendarDays className="size-3 text-[var(--cal-accent)]" />
            {config.eyebrow}
          </p>
          <h3 className="ds-display mt-2 text-xl font-semibold text-[var(--cal-ink)]">
            {config.title}
          </h3>
        </div>
        <Badge variant="outline" className="shrink-0">
          {config.events.length} 个日子
        </Badge>
      </div>

      <div className="p-4 sm:p-5">
        <div className="flex items-center justify-between gap-2">
          <button
            type="button"
            onClick={() => changeMonth(-1)}
            className="flex size-8 items-center justify-center rounded-full border border-[var(--cal-line)] text-[var(--cal-muted)] transition hover:border-[var(--cal-accent)] hover:text-[var(--cal-accent)]"
            aria-label="上个月"
          >
            <ChevronLeft className="size-4" />
          </button>
          <div className="text-center">
            <p className="ds-display text-lg font-semibold text-[var(--cal-ink)]">{monthLabel}</p>
            <p className="mt-0.5 text-[10px] tracking-[0.16em] text-[var(--cal-muted)]">
              {direction === 'next' ? 'FLIP FORWARD' : 'FLIP BACK'}
            </p>
          </div>
          <button
            type="button"
            onClick={() => changeMonth(1)}
            className="flex size-8 items-center justify-center rounded-full border border-[var(--cal-line)] text-[var(--cal-muted)] transition hover:border-[var(--cal-accent)] hover:text-[var(--cal-accent)]"
            aria-label="下个月"
          >
            <ChevronRight className="size-4" />
          </button>
        </div>

        <div key={`${year}-${month}-${direction}`} className="calendar-page mt-5">
          <div className="grid grid-cols-7 gap-1 text-center">
            {weekdays.map((day) => (
              <span key={day} className="py-1 text-[10px] text-[var(--cal-muted)]">
                {day}
              </span>
            ))}

            {cells.map((cell, index) =>
              cell ? (
                <button
                  key={cell.date}
                  type="button"
                  onClick={() => setSelected(cell.date)}
                  className={[
                    'relative flex aspect-square flex-col items-center justify-center rounded-[var(--cal-radius)] text-xs transition',
                    cell.date === selected
                      ? 'bg-[var(--cal-accent)] text-[var(--cal-ink-inverse)] shadow-[var(--cal-shadow)]'
                      : 'text-[var(--cal-ink)] hover:bg-[var(--cal-soft)]',
                    cell.date === today && cell.date !== selected
                      ? 'ring-1 ring-[var(--cal-pink)]'
                      : '',
                  ].join(' ')}
                >
                  <span className="ds-hand text-sm">{cell.day}</span>
                  {eventsByDate.has(cell.date) ? (
                    <span
                      className={[
                        'absolute bottom-1 size-1.5 rounded-full',
                        cell.date === selected
                          ? 'bg-[var(--cal-ink-inverse)]'
                          : 'bg-[var(--cal-pink)]',
                      ].join(' ')}
                    />
                  ) : null}
                </button>
              ) : (
                // biome-ignore lint/suspicious/noArrayIndexKey: calendar padding cells have no stable id
                <span key={`empty-${index}`} />
              ),
            )}
          </div>
        </div>

        <div className="mt-5 rounded-[var(--cal-radius)] bg-[var(--cal-soft)] p-3">
          <div className="flex items-center justify-between gap-2">
            <p className="text-[10px] uppercase tracking-[0.2em] text-[var(--cal-muted)]">
              {selected}
            </p>
            <Button variant="ghost" size="sm" className="h-7 px-2 text-[10px]" onClick={goToday}>
              回到今天
            </Button>
          </div>

          {selectedEvents.length > 0 ? (
            <ul className="mt-2 space-y-1.5">
              {selectedEvents.map((event) => (
                <li
                  key={`${event.date}:${event.label}`}
                  className="flex items-center gap-2 text-[11px]"
                >
                  <Sparkles
                    className={
                      event.tone === 'accent'
                        ? 'size-3 shrink-0 text-[var(--cal-pink)]'
                        : 'size-3 shrink-0 text-[var(--cal-accent)]'
                    }
                  />
                  <span className="text-[var(--cal-ink)]">{event.label}</span>
                </li>
              ))}
            </ul>
          ) : (
            <p className="mt-2 text-[11px] leading-5 text-[var(--cal-muted)]">
              今天没有安排，适合在软垫上发呆。
            </p>
          )}
        </div>
      </div>

      <div className="border-t border-[var(--cal-line)] px-4 py-2.5 text-center text-[10px] text-[var(--cal-muted)]">
        {config.footer}
      </div>
    </div>
  );
}

function CalendarModule({ config }: TypedModuleProps<CalendarConfig>) {
  return <CalendarSurface config={config} />;
}

function CalendarPage({ config }: TypedModuleProps<CalendarConfig>) {
  return (
    <div className="mx-auto max-w-3xl">
      <CalendarSurface config={config} />
    </div>
  );
}

export const calendarModule = defineModule<CalendarConfig>({
  manifest: {
    id: 'flip-calendar',
    name: '翻页日历',
    version: '1.0.0',
    apiVersion: 1,
    minBaseline: '>=0.1.0',
    category: 'record',
    description: '翻页式月历、纪念日与软垫日程。通用组件，配色由主题 CSS 变量控制。',
    icon: 'calendar-days',
    slots: ['grid', 'main', 'aside'],
    sizes: ['sm', 'md', 'lg'],
    routes: [{ path: '/calendar', label: '日历' }],
    nav: { label: '日历', order: 40, icon: 'calendar-days' },
    capabilities: ['storage:site'],
    permissions: ['data:calendar'],
    configSchema: CalendarConfigSchema,
    defaultConfig,
    data: {
      collections: ['events', 'notes'],
      exportable: true,
      deleteOnUninstall: false,
    },
    aiTools: [
      {
        name: 'calendar.upcoming',
        description: '读取近期纪念日与日程，在对话中自然提及。',
        sideEffect: false,
      },
    ],
  },
  Component: CalendarModule,
  Page: CalendarPage,
});

export type { CalendarConfig };
export { CalendarConfigSchema };
