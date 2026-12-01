import { Badge, Button, PageFrame, useTheme } from '@dreamsite/baseline';
import {
  ArrowRight,
  Check,
  ClipboardList,
  Image as ImageIcon,
  Layers,
  Rocket,
  ShieldCheck,
  Sparkles,
} from 'lucide-react';
import { type FormEvent, useState } from 'react';

const moduleOptions = ['AI 对话', '社媒动态', '互动游戏', '双人日记', '纪念日', '角色语音'];

const steps = [
  {
    icon: ClipboardList,
    title: '需求与角色',
    text: '确认梦角、关系、称呼、禁忌、参考对话与内容分级。',
  },
  {
    icon: ImageIcon,
    title: '素材与主题',
    text: '收集背景、Logo、图标、立绘与字体授权，选择主题预设或全定制。',
  },
  {
    icon: Layers,
    title: '组装与预览',
    text: '按订单组合模块、配置动态源、调试角色语气，生成预览链接。',
  },
  {
    icon: Rocket,
    title: '上线与交付',
    text: '绑定域名、配置备份与监控，交付后台、使用说明与数据导出。',
  },
];

const fieldClass =
  'mt-1.5 w-full rounded-[var(--ds-radius-md)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg)] px-3 py-2.5 text-sm text-[var(--ds-color-text)] outline-none transition placeholder:text-[var(--ds-color-text-muted)] focus:border-[var(--ds-color-brand)]';

export function StartPage() {
  const { presets } = useTheme();
  const [selectedModules, setSelectedModules] = useState<Set<string>>(
    () => new Set(['AI 对话', '社媒动态', '互动游戏']),
  );
  const [submitted, setSubmitted] = useState(false);

  function toggleModule(name: string) {
    setSelectedModules((current) => {
      const next = new Set(current);

      if (next.has(name)) {
        next.delete(name);
      } else {
        next.add(name);
      }

      return next;
    });
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSubmitted(true);
  }

  return (
    <PageFrame
      eyebrow="CUSTOM ORDER"
      title="把你们的房间，交给一次认真的定制。"
      description="这是一个演示下单页。真实流程会从角色资料、素材清单与模块选择开始，再进入报价、制作与预览。"
    >
      <div className="grid gap-6 lg:grid-cols-[minmax(0,1.15fr)_minmax(300px,0.85fr)]">
        <div className="ds-surface rounded-[var(--ds-radius-lg)] p-5 sm:p-7">
          {submitted ? (
            <div className="flex min-h-[420px] flex-col items-center justify-center text-center">
              <span className="flex size-16 items-center justify-center rounded-full bg-[var(--ds-color-brand)] text-[var(--ds-color-text-inverse)] shadow-[var(--ds-shadow-glow)]">
                <Check className="size-7" />
              </span>
              <h2 className="ds-display mt-5 text-2xl font-semibold text-[var(--ds-color-text)]">
                需求已记录（演示）
              </h2>
              <p className="mt-2 max-w-sm text-xs leading-6 text-[var(--ds-color-text-muted)]">
                这是前端演示表单，没有把数据发送到服务器。正式版会生成订单号、进入素材收集， 并在
                1–3 个工作日内给出预览。
              </p>
              <Button variant="outline" className="mt-6" onClick={() => setSubmitted(false)}>
                再填一次
              </Button>
            </div>
          ) : (
            <form onSubmit={handleSubmit} className="space-y-5">
              <div className="flex items-center justify-between gap-3">
                <h2 className="ds-display text-lg font-semibold text-[var(--ds-color-text)]">
                  先告诉我们一点基本信息
                </h2>
                <Badge variant="outline">演示表单</Badge>
              </div>

              <div className="grid gap-4 sm:grid-cols-2">
                <label className="block text-xs text-[var(--ds-color-text-muted)]">
                  怎么称呼你
                  <input className={fieldClass} name="name" placeholder="例如：光" required />
                </label>
                <label className="block text-xs text-[var(--ds-color-text-muted)]">
                  梦角 / 作品
                  <input
                    className={fieldClass}
                    name="character"
                    placeholder="例如：月见 澪（原创）"
                    required
                  />
                </label>
              </div>

              <label className="block text-xs text-[var(--ds-color-text-muted)]">
                联系方式
                <input
                  className={fieldClass}
                  name="contact"
                  type="email"
                  placeholder="邮箱 / 微信 / QQ"
                  required
                />
              </label>

              <label className="block text-xs text-[var(--ds-color-text-muted)]">
                想要的主题气质
                <select className={fieldClass} name="theme" defaultValue="sakura-night">
                  {presets.map((preset) => (
                    <option key={preset.id} value={preset.id}>
                      {preset.name} · {preset.description}
                    </option>
                  ))}
                </select>
              </label>

              <fieldset>
                <legend className="text-xs text-[var(--ds-color-text-muted)]">想要的模块</legend>
                <div className="mt-2 flex flex-wrap gap-2">
                  {moduleOptions.map((name) => {
                    const active = selectedModules.has(name);

                    return (
                      <button
                        key={name}
                        type="button"
                        onClick={() => toggleModule(name)}
                        className={
                          active
                            ? 'rounded-[var(--ds-radius-pill)] bg-[var(--ds-color-brand)] px-3 py-1.5 text-[11px] text-[var(--ds-color-text-inverse)]'
                            : 'rounded-[var(--ds-radius-pill)] border border-[var(--ds-color-border)] px-3 py-1.5 text-[11px] text-[var(--ds-color-text-muted)] transition hover:border-[var(--ds-color-brand)]'
                        }
                      >
                        {name}
                      </button>
                    );
                  })}
                </div>
              </fieldset>

              <label className="block text-xs text-[var(--ds-color-text-muted)]">
                还有什么想让我们知道
                <textarea
                  className={`${fieldClass} min-h-28 resize-y`}
                  name="notes"
                  placeholder="例如：他说话很短、不喜欢被叫全名；想要一个雨天的开场；有自己画的立绘…"
                />
              </label>

              <div className="flex flex-col gap-3 border-t border-[var(--ds-color-border)] pt-5 sm:flex-row sm:items-center sm:justify-between">
                <p className="inline-flex items-start gap-1.5 text-[10px] leading-5 text-[var(--ds-color-text-muted)]">
                  <ShieldCheck className="mt-0.5 size-3.5 shrink-0 text-[var(--ds-color-success)]" />
                  素材需确认授权；对话与日记默认不用于训练，可随时导出或删除。
                </p>
                <Button type="submit" size="lg">
                  提交定制意向
                  <ArrowRight className="size-4" />
                </Button>
              </div>
            </form>
          )}
        </div>

        <div className="space-y-4">
          <div className="ds-surface rounded-[var(--ds-radius-lg)] p-5">
            <p className="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-[0.24em] text-[var(--ds-color-text-muted)]">
              <Sparkles className="size-3 text-[var(--ds-color-brand)]" />
              PROCESS
            </p>
            <div className="mt-4 space-y-4">
              {steps.map((step, index) => (
                <div key={step.title} className="flex gap-3">
                  <div className="flex flex-col items-center">
                    <span className="flex size-8 shrink-0 items-center justify-center rounded-full border border-[var(--ds-color-border)] bg-[var(--ds-color-bg)] text-[var(--ds-color-brand)]">
                      <step.icon className="size-3.5" />
                    </span>
                    {index < steps.length - 1 ? (
                      <span className="mt-1 h-full w-px bg-[var(--ds-color-border)]" />
                    ) : null}
                  </div>
                  <div className="pb-1">
                    <p className="text-xs font-medium text-[var(--ds-color-text)]">
                      {index + 1}. {step.title}
                    </p>
                    <p className="mt-1 text-[10px] leading-5 text-[var(--ds-color-text-muted)]">
                      {step.text}
                    </p>
                  </div>
                </div>
              ))}
            </div>
          </div>

          <div className="ds-surface rounded-[var(--ds-radius-lg)] border border-dashed border-[var(--ds-color-border)] p-5">
            <p className="text-xs font-medium text-[var(--ds-color-text)]">适合谁？</p>
            <p className="mt-2 text-[11px] leading-6 text-[var(--ds-color-text-muted)]">
              想要一个长期使用的私人空间、愿意提供角色资料与素材、希望视觉和功能都能按自己喜好调整的梦女
              / 梦男 / OC 用户。
            </p>
            <div className="mt-4 flex flex-wrap gap-1.5">
              <Badge variant="outline">私人站点</Badge>
              <Badge variant="outline">长期记忆</Badge>
              <Badge variant="outline">可插拔模块</Badge>
              <Badge variant="outline">移动端优先</Badge>
            </div>
          </div>
        </div>
      </div>
    </PageFrame>
  );
}
