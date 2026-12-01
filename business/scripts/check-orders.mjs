import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { listOrders } from './validate-order.mjs';

const businessDir = fileURLToPath(new URL('..', import.meta.url));
const orders = listOrders();

if (orders.length === 0) {
  console.log('No orders found.');
  process.exit(0);
}

for (const orderNo of orders) {
  const path = join(businessDir, 'orders', orderNo, 'order.json');
  let order = null;

  try {
    order = JSON.parse(readFileSync(path, 'utf8'));
  } catch {
    console.log(`[BROKEN] ${orderNo} · order.json unreadable`);
    continue;
  }

  const flags = [];

  if (!existsSync(join(businessDir, 'orders', orderNo, 'assets', 'manifest.json'))) {
    flags.push('no assets manifest');
  }

  if (order.ip?.licenseConfirmed !== true) {
    flags.push('license pending');
  }

  if (order.contentRating === '18+') {
    flags.push('18+ review required');
  }

  console.log(
    `[${order.status ?? 'unknown'}] ${orderNo} · ${order.site?.name ?? 'unnamed'} · ${
      order.modules?.length ?? 0
    } modules${flags.length ? ` · ${flags.join(', ')}` : ''}`,
  );
}
