import { mkdirSync } from 'node:fs';
import { join } from 'node:path';
import { chromium } from 'playwright-core';

const chromePath =
  process.env.CHROME_PATH ?? 'C:/Program Files/Google/Chrome/Application/chrome.exe';
const url = process.env.DREAMSITE_URL ?? 'http://localhost:5173/';
const outputDir = process.env.DREAMSITE_SHOTS ?? join(process.cwd(), '.visual');

const viewports = [
  { name: 'desktop', width: 1440, height: 1000 },
  { name: 'tablet', width: 768, height: 1024 },
  { name: 'mobile', width: 390, height: 844 },
];

mkdirSync(outputDir, { recursive: true });

const browser = await chromium.launch({ executablePath: chromePath, headless: true });

try {
  for (const viewport of viewports) {
    const page = await browser.newPage({
      viewport: { width: viewport.width, height: viewport.height },
      deviceScaleFactor: 1,
      reducedMotion: 'no-preference',
    });

    await page.goto(url, { waitUntil: 'networkidle' });
    await page.evaluate(() => document.fonts.ready);

    if (process.env.DREAMSITE_THEME) {
      await page.selectOption('#theme-preset', process.env.DREAMSITE_THEME);
    }

    await page.waitForTimeout(350);

    const report = await page.evaluate(() => {
      const doc = document.documentElement;
      const width = doc.clientWidth;
      const rect = (element) => {
        if (!element) return null;
        const box = element.getBoundingClientRect();
        return {
          x: Math.round(box.x),
          y: Math.round(box.y),
          w: Math.round(box.width),
          h: Math.round(box.height),
          right: Math.round(box.right),
        };
      };
      const overflow = [...document.querySelectorAll('body *')]
        .filter((element) => {
          const style = getComputedStyle(element);
          if (style.pointerEvents === 'none' || style.position === 'fixed') return false;
          const box = element.getBoundingClientRect();
          return box.width > 0 && (box.right > width + 1 || box.left < -1);
        })
        .slice(0, 20)
        .map((element) => ({
          tag: element.tagName,
          className: String(element.className).slice(0, 120),
          ...rect(element),
        }));

      return {
        viewport: { width, height: window.innerHeight },
        document: { scrollWidth: doc.scrollWidth, scrollHeight: doc.scrollHeight },
        body: { scrollWidth: document.body.scrollWidth },
        hero: rect(document.querySelector('section')),
        chat: rect(document.querySelector('[data-module-id="chat"]')),
        feed: rect(document.querySelector('[data-module-id="social-feed"]')),
        games: rect(document.querySelector('[data-module-id="games"]')),
        header: rect(document.querySelector('header')),
        overflow,
      };
    });

    const suffix = process.env.DREAMSITE_THEME ? `-${process.env.DREAMSITE_THEME}` : '';
    const screenshot = join(outputDir, `${viewport.name}${suffix}.png`);
    await page.screenshot({ path: screenshot, fullPage: true });
    console.log(`\n${viewport.name} (${viewport.width}x${viewport.height})`);
    console.log(JSON.stringify(report, null, 2));
    console.log(`screenshot: ${screenshot}`);
    await page.close();
  }
} finally {
  await browser.close();
}
