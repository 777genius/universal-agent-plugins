import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { existsSync, readFileSync } from 'node:fs';
import { test } from 'node:test';
import { clientSupportRows, clientSupportCapabilityKeys } from '../data/clientSupport.ts';
import { clientLandingById, hiddenPublicClientIds } from '../data/clients.ts';
import { clientIds } from '../data/clientIds.generated.ts';

// SYNC: README.md "Supported clients" and landing/data/clientSupport.ts.
// Component: landing/components/registry/RegistryClientSupport.vue (before FAQ).
const readme = readFileSync(new URL('../../README.md', import.meta.url), 'utf8');
const first = '<!-- AGENT_SUPPORT_MATRIX_START -->';
const last = '<!-- AGENT_SUPPORT_MATRIX_END -->';
const table = readme.split(first)[1]?.split(last)[0] ?? '';
const dark = new Set(['opencode', 'cline', 'windsurf', 'grok', 'kimi', 'goose', 'continue', 'zed']);
function image(id: string, icon: string) {
  const img = `<img src="landing/public/client-icons/${icon}" width="24" height="24" alt="" align="middle">`;
  return dark.has(id)
    ? `<picture><source media="(prefers-color-scheme: dark)" srcset="assets/client-icons/${id}-dark.svg">${img}</picture>`
    : img;
}
test('README and landing support rows, setup actions and logos are in sync', () => {
  assert.equal(readme.split(first).length, 2);
  assert.equal(readme.split(last).length, 2);
  const publicIds = clientIds.filter((id) => !hiddenPublicClientIds.has(id));
  assert.equal(clientSupportRows.length, publicIds.length);
  assert.deepEqual(new Set(clientSupportRows.map((r) => r.id)), new Set(publicIds));
  assert.ok(!clientSupportRows.some((r) => r.id === 'vscode'));
  assert.ok(!clientLandingById.has('vscode'));

  const expected = clientSupportRows.map((r) => {
    for (const capability of [r.user, r.project])
      assert.ok(capability in clientSupportCapabilityKeys, `Missing translation mapping: ${capability}`);
    const client = clientLandingById.get(r.id);
    assert.ok(client, `Unknown client ${r.id}`);
    assert.ok(existsSync(new URL(`../public/client-icons/${client.icon}`, import.meta.url)));
    if (dark.has(r.id))
      assert.ok(existsSync(new URL(`../../assets/client-icons/${r.id}-dark.svg`, import.meta.url)));
    return `| ${image(r.id, client.icon)} **${r.name}** | ${r.user} | ${r.project} | ${r.setup} | ${r.nextStep} |`;
  });
  const actual = table.split('\n').filter((row) => row.startsWith('| <img') || row.startsWith('| <picture'));
  assert.deepEqual(actual, expected);
  assert.match(readme, /landing\/data\/clientSupport\.ts/);
});

test('English support translations preserve source-matrix capabilities and next steps', () => {
  const messages = JSON.parse(
    readFileSync(new URL('../i18n/locales/en.json', import.meta.url), 'utf8'),
  ).shell.clientSupport;
  assert.deepEqual(Object.keys(messages.nextSteps).filter((id) => new Set<string>(clientLandingById.keys()).has(id)).sort(), clientSupportRows.map((row) => row.id).sort());
  for (const row of clientSupportRows) {
    assert.equal(messages.nextSteps[row.id], row.nextStep, row.id);
    for (const original of [row.user, row.project]) {
      const key = clientSupportCapabilityKeys[original as keyof typeof clientSupportCapabilityKeys];
      assert.equal(messages.capabilities[key], original, original);
    }
    assert.equal(messages.setup[row.setup.toLowerCase()], row.setup, row.setup);
  }
});

// Delivery and activation are separate; preserve scope refusals in public copy.
test('new client rows retain trust and prepared activation boundaries', () => {
  const hermes = clientSupportRows.find((row) => row.id === 'hermes')!;
  assert.equal(hermes.user, 'Skills, MCP');
  assert.equal(hermes.project, 'Skills, MCP (prepared)');
  assert.equal(hermes.setup, 'Automatic');
  assert.match(hermes.nextStep, /trust.*verified standalone Hermes bundle.*explicitly confirmed UAP project session/);
  const antigravity = clientSupportRows.find((row) => row.id === 'antigravity')!;
  assert.equal(antigravity.user, 'Plugins, Skills, MCP');
  assert.equal(antigravity.project, 'Plugins, Skills, MCP');
  assert.equal(antigravity.setup, 'Prepared');
  assert.equal(clientLandingById.get('antigravity')!.status, 'Prepared by CLI');
  assert.match(antigravity.nextStep, /verify.*discovered and enabled/);
});

// Guard the single landing/README icon mapping against accidental SVG regressions.
test('Hermes logo is a valid WebP and README uses it consistently', () => {
  const icon = clientLandingById.get('hermes')!.icon;
  assert.equal(icon, 'hermes.webp');
  const bytes = readFileSync(new URL(`../public/client-icons/${icon}`, import.meta.url));
  assert.equal(bytes.toString('ascii', 0, 4), 'RIFF');
  assert.equal(bytes.toString('ascii', 8, 12), 'WEBP');
  assert.equal(table.split('landing/public/client-icons/hermes.webp').length - 1, 1);
  // The separate logo strip moved into the unified banner; keep both uses checked.
  assert.match(readme, /<img\b[^>]*src="assets\/readme-banner\.svg"[^>]*>/);
  const banner = readFileSync(new URL('../../assets/readme-banner.svg', import.meta.url), 'utf8');
  const bannerImages = banner.match(/<image\b[^>]*>/g) ?? [];
  const embeddedHermes = `href="data:image/webp;base64,${bytes.toString('base64')}"`;
  assert.ok(
    bannerImages.some((tag) => tag.includes(embeddedHermes)),
    'The README banner must embed the canonical Hermes WebP',
  );
  assert.ok(!readme.includes('hermes.svg'));
  assert.ok(!readme.includes('The static website initially shows'));
});

test('README banner visibly represents every public client with canonical new-client icons', () => {
  const banner = readFileSync(new URL('../../assets/readme-banner.svg', import.meta.url), 'utf8');
  const identities = [...banner.matchAll(/<g\b[^>]*data-client-ids="([^"]+)"[^>]*>/g)]
    .flatMap(match => match[1]!.split(' '));
  const expected = [...clientLandingById.keys()];
  assert.deepEqual(identities.toSorted(), expected.toSorted());
  assert.equal(new Set(identities).size, identities.length);
  const alt = readme.match(/^<img\b[^>]*alt="([^"]+)"/)![1]!;
  for (const id of expected) assert.ok(alt.includes(clientLandingById.get(id)!.name), id);
  const vendorHashes: Record<string, string> = {
    'openclaw': '87d87ee7bb4e6fb868bf5ac1a873fb3669dc5c14cdf71ec8ded97f1869a12ce3',
    'zed': 'c6f6b6b78dbab2d730cb56df7949a9720aa5b80bc2c01cfacdd3674f7f0c4a00',
    'qwen': '24156c849c9124505e13b38c6583a9d5d85a1f57d996c324d967f480a4d88696',
    'goose': '58f752f29f0675ef37d9c1e89478ec7bd198894a1e25eca78d5be54043a9b6d5',
    'continue': '1bc34eaf4ebc596014c69f43ad40b2514cce84afa09dfadeae7d692702c34f83',
    'amp': '40c79d8c7baa04c2fee214cc1c66a9797eb6aa96bec6c5b20c7d12cd66490696',
  };
  for (const id of ['qwen', 'goose', 'continue', 'amp', 'openclaw', 'zed'] as const) {
    const client = clientLandingById.get(id)!;
    assert.equal(client.icon, id + '.svg');
    const bytes = readFileSync(new URL('../public/client-icons/' + client.icon, import.meta.url));
    assert.equal(createHash('sha256').update(bytes).digest('hex'), vendorHashes[id], id + ' vendor artwork digest');
    assert.doesNotMatch(bytes.toString('utf8'), /<script|<foreignObject|onload=|href="https?:/i);
    const group = banner.match(new RegExp('<g\\b[^>]*data-client-ids="' + id + '"[^>]*>([\\s\\S]*?)</g>'))?.[1];
    assert.ok(group, id + ' needs a rendered footer group');
    assert.ok(group.includes('href="data:image/svg+xml;base64,' + bytes.toString('base64') + '"'), id + ' must embed its canonical icon bytes');
    assert.match(group, new RegExp('<text\\b[^>]*>' + client.name + '</text>'));
  }
});

test('Zed dark artwork changes only the official monochrome fill', () => {
  const primary = readFileSync(new URL('../public/client-icons/zed.svg', import.meta.url), 'utf8');
  const dark = readFileSync(new URL('../../assets/client-icons/zed-dark.svg', import.meta.url), 'utf8');
  assert.equal(dark, primary.replace('fill="black"', 'fill="white"'));
});
