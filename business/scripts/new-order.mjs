import {
  cpSync,
  existsSync,
  mkdirSync,
  readdirSync,
  readFileSync,
  statSync,
  unlinkSync,
  writeFileSync,
} from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const businessDir = fileURLToPath(new URL('..', import.meta.url));
const ordersDir = join(businessDir, 'orders');
const templateDir = join(businessDir, 'templates', 'order');

function parseArgs(argv) {
  const args = {};

  for (let index = 0; index < argv.length; index += 1) {
    const arg = argv[index];

    if (!arg.startsWith('--')) {
      continue;
    }

    const [key, inlineValue] = arg.slice(2).split('=');

    if (inlineValue !== undefined) {
      args[key] = inlineValue;
      continue;
    }

    const next = argv[index + 1];

    if (next && !next.startsWith('--')) {
      args[key] = next;
      index += 1;
    } else {
      args[key] = true;
    }
  }

  return args;
}

function todayParts() {
  const now = new Date();
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, '0');
  const day = String(now.getDate()).padStart(2, '0');

  return {
    compact: `${year}${month}${day}`,
    iso: `${year}-${month}-${day}`,
  };
}

function listOrderIds() {
  if (!existsSync(ordersDir)) {
    return [];
  }

  return readdirSync(ordersDir).filter((name) => name.startsWith('DS-'));
}

function moduleEntries(modules) {
  const slots = {
    chat: 'main',
    'social-feed': 'aside',
    games: 'main',
    diary: 'main',
    anniversary: 'aside',
    gallery: 'aside',
  };
  const sizes = {
    chat: 'lg',
    'social-feed': 'md',
    games: 'md',
  };

  return modules
    .map((id, index) => {
      const slot = slots[id] ?? 'main';
      const size = sizes[id] ?? 'md';

      return `    { id: '${id}', enabled: true, slot: '${slot}', order: ${(index + 1) * 10}, size: '${size}', config: {} },`;
    })
    .join('\n');
}

function replacePlaceholders(text, values) {
  let result = text;

  for (const [key, value] of Object.entries(values)) {
    result = result.split(`{{${key}}}`).join(String(value));
  }

  return result;
}

function processTree(directory, values) {
  for (const name of readdirSync(directory)) {
    const path = join(directory, name);
    const stats = statSync(path);

    if (stats.isDirectory()) {
      processTree(path, values);
      continue;
    }

    const outputPath = path.endsWith('.tpl') ? path.slice(0, -4) : path;
    const content = replacePlaceholders(readFileSync(path, 'utf8'), values);
    writeFileSync(outputPath, content, 'utf8');

    if (outputPath !== path) {
      unlinkSync(path);
    }
  }
}

const args = parseArgs(process.argv.slice(2));
const { compact, iso } = todayParts();
const prefix = `DS-${compact}`;
const existing = listOrderIds().filter((name) => name.startsWith(prefix)).length;
const orderNo = String(args.id ?? `${prefix}-${String(existing + 1).padStart(4, '0')}`);
const siteSlug = String(args.slug ?? `order-${orderNo.slice(-4)}`);
const siteName = String(args.name ?? '未命名站点');
const themePreset = String(args.preset ?? 'sakura-night');
const characterName = String(args.character ?? '梦角');
const characterInitial = String(args.initial ?? characterName.slice(0, 1) ?? '梦');
const characterTagline = String(args.tagline ?? '');
const userDisplay = String(args.user ?? '站主');
const userName = String(args['user-name'] ?? 'owner');
const userInitial = String(args['user-initial'] ?? userDisplay.slice(0, 1) ?? '你');
const userNote = String(args['user-note'] ?? '');
const welcome = String(args.welcome ?? `${userDisplay}，你来了。`);
const modules = String(args.modules ?? 'chat,social-feed,games')
  .split(',')
  .map((item) => item.trim())
  .filter(Boolean);

if (!/^DS-\d{8}-\d{4}$/.test(orderNo)) {
  console.error(`Invalid order id: ${orderNo}. Expected DS-YYYYMMDD-NNNN.`);
  process.exit(1);
}

if (modules.length === 0) {
  console.error('At least one module is required.');
  process.exit(1);
}

for (const moduleId of modules) {
  if (!/^[a-z0-9-]+$/.test(moduleId)) {
    console.error(`Invalid module id: ${moduleId}`);
    process.exit(1);
  }
}

mkdirSync(ordersDir, { recursive: true });
const targetDir = join(ordersDir, orderNo);

if (existsSync(targetDir)) {
  console.error(`Order already exists: ${targetDir}`);
  process.exit(1);
}

mkdirSync(targetDir, { recursive: false });
cpSync(templateDir, targetDir, { recursive: true });

processTree(targetDir, {
  ORDER_NO: orderNo,
  SITE_SLUG: siteSlug,
  SITE_NAME: siteName,
  THEME_PRESET: themePreset,
  CHARACTER_NAME: characterName,
  CHARACTER_INITIAL: characterInitial,
  CHARACTER_TAGLINE: characterTagline,
  USER_NAME: userName,
  USER_DISPLAY: userDisplay,
  USER_INITIAL: userInitial,
  USER_NOTE: userNote,
  WELCOME: welcome,
  DATE: iso,
  MODULES_JSON: JSON.stringify(modules, null, 2).replace(/\n/g, '\n  '),
  MODULE_ENTRIES: moduleEntries(modules),
});

mkdirSync(join(targetDir, 'modules'), { recursive: true });

console.log(`Created order ${orderNo}`);
console.log(`  path: ${targetDir}`);
console.log(`  site: ${siteName} (${siteSlug})`);
console.log(`  theme: ${themePreset}`);
console.log(`  user: ${userDisplay}${userNote ? ` (${userNote})` : ''}`);
console.log(`  character: ${characterName}`);
console.log(`  modules: ${modules.join(', ')}`);
console.log('');
console.log('Next:');
console.log(`  npm run order:validate -- ${orderNo}`);
console.log(
  '  fill content/identity.json, content/character.json, assets/manifest.json and docs/brief.md',
);
