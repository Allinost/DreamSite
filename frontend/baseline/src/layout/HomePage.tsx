import { useSite } from '../core/SiteProvider';
import { HeroSection } from '../layout/HeroSection';
import { Region } from '../layout/Region';
import { Badge } from '../ui/Badge';
import { SectionHeading } from '../ui/SectionHeading';

export function HomePage() {
  const { config, modules } = useSite();
  const mainModules = modules.filter((module) => module.slot === 'main');
  const asideModules = modules.filter((module) => module.slot === 'aside');

  return (
    <>
      <HeroSection />

      <section id="dashboard" className="px-4 pb-10 pt-4 sm:px-6 lg:px-8">
        <div className="mx-auto max-w-7xl">
          <SectionHeading
            eyebrow="TODAY WITH YOU"
            title="今天，也在这里。"
            description="对话、动态、纪念日和小游戏，都在同一张只属于你们的页面上。下面展示的是可交互的演示数据。"
            action={
              <div className="flex items-center gap-2">
                {config.features.demo ? <Badge variant="brand">LIVE DEMO</Badge> : null}
                <Badge variant="outline">{modules.length} 个模块已启用</Badge>
              </div>
            }
          />

          <div className="mt-8 grid items-start gap-5 lg:grid-cols-[minmax(0,1.55fr)_minmax(320px,0.85fr)]">
            <Region
              slot="main"
              empty={
                <div className="ds-surface rounded-[var(--ds-radius-lg)] p-10 text-center text-sm text-[var(--ds-color-text-muted)]">
                  还没有启用主区域模块。
                </div>
              }
            />
            <div className="flex flex-col gap-5">
              <Region
                slot="aside"
                empty={
                  <div className="ds-surface rounded-[var(--ds-radius-lg)] p-8 text-center text-xs text-[var(--ds-color-text-muted)]">
                    侧栏模块会出现在这里。
                  </div>
                }
              />
              <div className="ds-surface rounded-[var(--ds-radius-lg)] border border-dashed border-[var(--ds-color-border)] p-5 text-center">
                <p className="text-[10px] uppercase tracking-[0.24em] text-[var(--ds-color-text-muted)]">
                  PRIVATE BY DESIGN
                </p>
                <p className="mt-2 text-xs leading-6 text-[var(--ds-color-text-muted)]">
                  站点的主题、素材、模块和对话记忆，都只属于这一个订单。
                </p>
              </div>
            </div>
          </div>

          {mainModules.length === 0 && asideModules.length === 0 ? (
            <p className="mt-8 text-center text-xs text-[var(--ds-color-text-muted)]">
              在 site.config 中启用模块后，它们会自动出现在这里。
            </p>
          ) : null}
        </div>
      </section>
    </>
  );
}
