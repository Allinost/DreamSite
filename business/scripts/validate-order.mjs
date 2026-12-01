import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const businessDir = fileURLToPath(new URL('..', import.meta.url));
const ordersDir = join(businessDir, 'orders');
const requiredFiles = [
  'order.json',
  'site.config.ts',
  'theme/tokens.json',
  'content/identity.json',
  'content/character.json',
  'assets/manifest.json',
  'docs/brief.md',
  'README.md',
];
const secretPatterns = [
  /sk-[A-Za-z0-9_-]{20,}/,
  /AIza[0-9A-Za-z_-]{20,}/,
  /-----BEGIN (RSA |EC |OPENSSH )?PRIVATE KEY-----/,
];

export function listOrders() {
  if (!existsSync(ordersDir)) {
    return [];
  }

  return readdirSync(ordersDir)
    .filter((name) => /^DS-\d{8}-\d{4}$/.test(name))
    .sort();
}

function readText(path) {
  return readFileSync(path, 'utf8');
}

export function validateOrder(orderNo) {
  const errors = [];
  const warnings = [];
  const orderDir = join(ordersDir, orderNo);

  if (!existsSync(orderDir)) {
    return { orderNo, errors: [`order directory not found: ${orderDir}`], warnings };
  }

  for (const file of requiredFiles) {
    if (!existsSync(join(orderDir, file))) {
      errors.push(`missing required file: ${file}`);
    }
  }

  let order = null;

  try {
    order = JSON.parse(readText(join(orderDir, 'order.json')));
  } catch (error) {
    errors.push(`order.json is not valid JSON: ${error.message}`);
  }

  if (order) {
    if (order.orderNo !== orderNo) {
      errors.push(`order.json orderNo "${order.orderNo}" does not match directory "${orderNo}"`);
    }

    if (!order.site?.slug) {
      errors.push('order.json site.slug is required');
    }

    if (!Array.isArray(order.modules) || order.modules.length === 0) {
      errors.push('order.json modules must be a non-empty array');
    }

    if (!['all-ages', '16+', '18+'].includes(order.contentRating)) {
      errors.push(`invalid contentRating: ${order.contentRating}`);
    }

    if (order.ip?.licenseConfirmed !== true) {
      warnings.push('ip.licenseConfirmed is not true (must be confirmed before delivery)');
    }

    if (order.delivery?.region !== 'us') {
      warnings.push(
        `delivery.region is "${order.delivery?.region}", expected "us" for this business line`,
      );
    }
  }

  const configPath = join(orderDir, 'site.config.ts');

  if (existsSync(configPath)) {
    const config = readText(configPath);

    for (const moduleId of order?.modules ?? []) {
      if (!config.includes(`id: '${moduleId}'`) && !config.includes(`id: "${moduleId}"`)) {
        errors.push(`module "${moduleId}" is listed in order.json but missing from site.config.ts`);
      }
    }

    if (!config.includes('defineSite(')) {
      errors.push('site.config.ts must use defineSite()');
    }
  }

  const manifestPath = join(orderDir, 'assets/manifest.json');

  if (existsSync(manifestPath)) {
    try {
      const manifest = JSON.parse(readText(manifestPath));

      if (manifest.license?.confirmed !== true) {
        warnings.push('assets/manifest.json license.confirmed is not true');
      }

      if (!manifest.slots || Object.keys(manifest.slots).length === 0) {
        warnings.push('assets/manifest.json has no slots yet');
      }
    } catch (error) {
      errors.push(`assets/manifest.json is not valid JSON: ${error.message}`);
    }
  }

  const identityPath = join(orderDir, 'content/identity.json');

  if (existsSync(identityPath)) {
    try {
      const identity = JSON.parse(readText(identityPath));

      if (!identity.user?.displayName) {
        errors.push('content/identity.json user.displayName is required');
      }

      if (!identity.character?.name) {
        errors.push('content/identity.json character.name is required');
      }

      if (!identity.welcome?.greeting) {
        warnings.push('content/identity.json welcome.greeting is empty');
      }
    } catch (error) {
      errors.push(`content/identity.json is not valid JSON: ${error.message}`);
    }
  }

  const characterPath = join(orderDir, 'content/character.json');

  if (existsSync(characterPath)) {
    try {
      const character = JSON.parse(readText(characterPath));

      if (!character.name) {
        errors.push('content/character.json name is required');
      }

      if (!character.referenceDialogues?.length) {
        warnings.push('content/character.json has no reference dialogues');
      }
    } catch (error) {
      errors.push(`content/character.json is not valid JSON: ${error.message}`);
    }
  }

  for (const file of ['site.config.ts', 'order.json']) {
    const path = join(orderDir, file);

    if (!existsSync(path)) {
      continue;
    }

    const content = readText(path);

    for (const pattern of secretPatterns) {
      if (pattern.test(content)) {
        errors.push(`possible secret found in ${file}`);
      }
    }
  }

  return { orderNo, errors, warnings };
}

function printResult(result) {
  const { orderNo, errors, warnings } = result;
  const status = errors.length > 0 ? 'ERROR' : warnings.length > 0 ? 'WARN' : 'OK';
  console.log(`[${status}] ${orderNo}`);

  for (const warning of warnings) {
    console.log(`  warn: ${warning}`);
  }

  for (const error of errors) {
    console.log(`  error: ${error}`);
  }
}

const isMain = process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1];

if (isMain) {
  const target = process.argv[2];
  const targets = target ? [target] : listOrders();

  if (targets.length === 0) {
    console.log('No orders found. Create one with: npm run order:new -- --id DS-YYYYMMDD-0001');
    process.exit(0);
  }

  let failure = false;

  for (const orderNo of targets) {
    const result = validateOrder(orderNo);
    printResult(result);

    if (result.errors.length > 0) {
      failure = true;
    }
  }

  process.exit(failure ? 1 : 0);
}
