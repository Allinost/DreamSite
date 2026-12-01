import { Badge, Button, cn, PageFrame, tokensToCssVars, useTheme } from '@dreamsite/baseline';
import { Check, MoonStar, Sparkles, Sun } from 'lucide-react';
import type { CSSProperties } from 'react';

export function ThemesPage() {
  const { presets, presetId, setPreset } = useTheme();

  return (
    <PageFrame
      eyebrow="THEME GALLERY"
      title="十套主题，一种只属于你的气质。"
      description="包含新增的「奶油橙爪」与「云朵蓝爪」两组软垫配色。主题不是换一张壁纸，而是一整套设计令牌：颜色、字体、圆角、阴影、动效与组件皮肤。"
    >
      <div className="mb-6 flex flex-wrap items-center gap-2">
        <Badge variant="brand">
          <Sparkles className="size-3" />
          当前：{presets.find((preset) => preset.id === presetId)?.name}
        </Badge>
        <Badge variant="outline">点击任意主题即时预览</Badge>
        <Badge variant="outline">所有卡片使用各自的令牌渲染</Badge>
      </div>

      <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
        {presets.map((preset) => {
          const active = preset.id === presetId;
          const style = tokensToCssVars(preset.tokens) as CSSProperties;

          return (
            <button
              key={preset.id}
              type="button"
              onClick={() => setPreset(preset.id)}
              style={style}
              className={cn(
                'group relative overflow-hidden rounded-[var(--ds-radius-lg)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg)] p-0 text-left shadow-[var(--ds-shadow-card)] transition duration-300 hover:-translate-y-1 hover:border-[var(--ds-color-brand)]',
                active &&
                  'ring-2 ring-[var(--ds-color-brand)] ring-offset-2 ring-offset-[var(--ds-color-bg)]',
              )}
            >
              <div
                className="relative flex h-36 flex-col justify-between p-4"
                style={{ background: preset.tokens.background.gradient }}
              >
                <div className="flex items-center justify-between">
                  <span className="rounded-[var(--ds-radius-pill)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg)]/60 px-2 py-0.5 text-[9px] uppercase tracking-[0.18em] text-[var(--ds-color-text-muted)]">
                    {preset.mode === 'dark' ? 'DARK' : 'LIGHT'}
                  </span>
                  {active ? (
                    <span className="flex size-6 items-center justify-center rounded-full bg-[var(--ds-color-brand)] text-[var(--ds-color-text-inverse)]">
                      <Check className="size-3.5" />
                    </span>
                  ) : (
                    <span className="text-[var(--ds-color-text-muted)]">
                      {preset.mode === 'dark' ? (
                        <MoonStar className="size-4" />
                      ) : (
                        <Sun className="size-4" />
                      )}
                    </span>
                  )}
                </div>

                <div className="space-y-1.5">
                  <div className="w-fit rounded-[var(--ds-radius-md)] rounded-bl-sm border border-[var(--ds-color-border)] bg-[var(--ds-color-bg-elevated)] px-2.5 py-1.5 text-[9px] text-[var(--ds-color-text)]">
                    今晚也一起看星星吗？
                  </div>
                  <div className="ml-auto w-fit rounded-[var(--ds-radius-md)] rounded-br-sm bg-[var(--ds-color-brand)] px-2.5 py-1.5 text-[9px] text-[var(--ds-color-text-inverse)]">
                    好呀。
                  </div>
                </div>
              </div>

              <div className="p-4">
                <div className="flex items-center justify-between gap-2">
                  <h3 className="ds-display text-base font-semibold text-[var(--ds-color-text)]">
                    {preset.name}
                  </h3>
                  <span className="text-[9px] uppercase tracking-[0.16em] text-[var(--ds-color-text-muted)]">
                    {preset.id}
                  </span>
                </div>
                <p className="mt-1.5 min-h-10 text-[11px] leading-5 text-[var(--ds-color-text-muted)]">
                  {preset.description}
                </p>
                <div className="mt-3 flex items-center gap-1.5">
                  {[
                    preset.tokens.color.brand,
                    preset.tokens.color.accent,
                    preset.tokens.color.bg,
                    preset.tokens.color.text,
                  ].map((color) => (
                    <span
                      key={color}
                      className="size-3.5 rounded-full border border-[var(--ds-color-border)]"
                      style={{ backgroundColor: color }}
                    />
                  ))}
                  <span className="ml-auto text-[9px] text-[var(--ds-color-text-muted)]">
                    {active ? '使用中' : '点击应用'}
                  </span>
                </div>
              </div>
            </button>
          );
        })}
      </div>

      <div className="ds-surface mt-8 flex flex-col items-start justify-between gap-4 rounded-[var(--ds-radius-lg)] p-5 sm:flex-row sm:items-center">
        <div>
          <p className="text-xs font-medium text-[var(--ds-color-text)]">想要完全属于你的主题？</p>
          <p className="mt-1 text-[11px] leading-5 text-[var(--ds-color-text-muted)]">
            可以只做主题微调，也可以重绘 Logo、图标、气泡、卡片九宫格与开场动画。
          </p>
        </div>
        <Button onClick={() => setPreset('sakura-night')} variant="outline" size="sm">
          回到默认「樱夜」
        </Button>
      </div>
    </PageFrame>
  );
}
