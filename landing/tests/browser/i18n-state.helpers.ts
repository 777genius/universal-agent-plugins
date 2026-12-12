import { readFileSync } from 'node:fs';
import { loadI18nMessages } from '../../scripts/load-i18n-messages.ts';
import { expect, type Page, type Locator } from '@playwright/test';
import { createI18n, type LocaleMessageDictionary, type VueMessageType } from 'vue-i18n';
import { publishedLocales, type PublishedLocale } from '../../data/i18n';
import { localizedPath } from '../../utils/localizedRoutes';
import type { DownloadOverlay } from '../../types/download';
import { slavicPluralRule } from '../../utils/slavicPluralRule';
import type { ClientID, RegistryIndex } from '../../types/registry';
import type { SkillSpectorManifest } from '../../types/skillSpector';
import { skillSpectorV2ProfileDigest } from '../../utils/skillSpectorCatalog';

export const locales: readonly PublishedLocale[] = publishedLocales;
export function wording(locale: PublishedLocale) {
  const messages = loadI18nMessages(locale);
  const i18n = createI18n<[LocaleMessageDictionary<VueMessageType>], PublishedLocale, false>({ legacy: false, locale, fallbackLocale: false, pluralRules: { ru: slavicPluralRule, uk: slavicPluralRule }, messages: Object.fromEntries(publishedLocales.map(code => [code, code === locale ? messages : {}])) as Record<PublishedLocale, LocaleMessageDictionary<VueMessageType>> });
  return (key: string, params: Record<string, string | number> = {}) => {
    expect(i18n.global.te(key), `${locale}: missing ${key}`).toBe(true);
    return i18n.global.t(key, params);
  };
}

export function downloadHeading(locale: PublishedLocale) {
  const overlay: DownloadOverlay = JSON.parse(readFileSync(new URL(`../../content/download/${locale}.json`, import.meta.url), 'utf8'));
  return overlay.shell.download.heading.title;
}

export function downloadChannelTitle(locale: PublishedLocale, channel: string) {
  const overlay: DownloadOverlay = JSON.parse(readFileSync(new URL(`../../content/download/${locale}.json`, import.meta.url), 'utf8'));
  return overlay.shell.download.channels[channel]!.title;
}

export async function hydrated(page: Page) {
  // Theme/locale initialization runs on app:suspense:resolve, alongside Nuxt's
  // hydration completion. A later browser idle turn is not an app lifecycle gate.
  await page.waitForFunction(() => {
    const root = document.querySelector('#__nuxt') as HTMLElement & {
      __vue_app__?: { config: { globalProperties: { $nuxt?: { isHydrating: boolean } } } };
    };
    return root?.__vue_app__?.config.globalProperties.$nuxt?.isHydrating === false;
  });
}

export async function navigate(page: Page, family: string, locale: PublishedLocale = 'en', suffix = '') {
  await hydrated(page);
  await page.waitForFunction(() => Boolean((document.querySelector('#__nuxt') as HTMLElement & {
    __vue_app__?: { config: { globalProperties: { $router?: unknown } } };
  })?.__vue_app__?.config.globalProperties.$router));
  // Router completion precedes Nuxt's async page setup and Suspense replacement.
  // Wait for the public page lifecycle so assertions cannot hit the outgoing page.
  await page.evaluate(async (path) => {
    const root = document.querySelector('#__nuxt') as HTMLElement & {
      __vue_app__: { config: { globalProperties: {
        $router: {
          currentRoute: { value: { fullPath: string } };
          resolve: (path: string) => { fullPath: string };
          push: (path: string) => Promise<unknown>;
        };
        $nuxt: { hook: (name: 'page:loading:end', callback: () => void) => () => void };
      } } };
    };
    const { $router, $nuxt } = root.__vue_app__.config.globalProperties;
    // A duplicate navigation has no new page lifecycle to complete.
    if ($router.resolve(path).fullPath === $router.currentRoute.value.fullPath) {
      await $router.push(path);
      return;
    }
    let unhook!: () => void;
    const ready = new Promise<void>((resolve) => {
      unhook = $nuxt.hook('page:loading:end', resolve);
    });
    try {
      await $router.push(path);
      await ready;
    } finally {
      unhook();
    }
  }, localizedPath(family, locale) + suffix);
}

export function deferred() {
  let release!: () => void;
  const promise = new Promise<void>((resolve) => { release = resolve; });
  return { promise, release };
}

/** Unrelated UI tests have a deterministic optional-report boundary. */
export function emptySkillSpectorManifest(): SkillSpectorManifest {
  return {
    schema_version: 2,
    generated_at: '2026-01-01T00:00:00Z',
    source_commit: 'a'.repeat(40),
    scanner: { id: 'skillspector', version: '2.13.1', revision: 'f3b25697d76256998ca9d42c198d256258d4c035' },
    profile: { id: 'static-only-v2', digest: skillSpectorV2ProfileDigest },
    scope: 'selected_sources',
    selection_digest: `sha256:${'1'.repeat(64)}`,
    coverage: { selected: 0, reported: 0, pending: 0 },
    shards: [],
    plugin_coverage: [],
  };
}

export async function offline(page: Page) {
  const errors: string[] = [];
  page.on('pageerror', (error) => errors.push(error.message));
  page.on('console', (message) => {
    if (/hydration.*(mismatch|failed)/i.test(message.text())) errors.push(message.text());
  });
  await page.addInitScript(() => {
    let copied = '';
    Object.defineProperty(navigator, 'clipboard', { configurable: true, value: {
      writeText: async (text: string) => { copied = text; }, readText: async () => copied,
    } });
  });
  // Same release schema as migration-copy; every other non-local request is blocked.
  await page.route('**/*', (route) => {
    const url = new URL(route.request().url());
    if (url.pathname.endsWith('/reports/skillspector/v3/index.json')) return route.fulfill({ status: 404 });
    if (url.pathname.endsWith('/reports/skillspector/v2/index.json')) return route.fulfill({ json: emptySkillSpectorManifest() });
    // A no-network fixture cannot rely on the optional signed cohort endpoint.
    if (url.pathname.endsWith('/reports/skillspector/cohort/v1/latest.json')) return route.fulfill({ status: 404 });
    if (url.hostname === '127.0.0.1' || url.hostname === 'localhost') return route.fallback();
    if (url.hostname === 'api.github.com' && url.pathname.endsWith('/releases/latest'))
      return route.fulfill({ json: { tag_name: 'agentplugins-v1.2.3', published_at: '2026-09-01T00:00:00Z', assets: [] } });
    return route.abort();
  });
  return errors;
}

export function registryFixture(): RegistryIndex {
  const index: RegistryIndex = JSON.parse(readFileSync(new URL('../fixtures/registry-responses/gitlab.json', import.meta.url), 'utf8'));
  // Synthetic *projection* fixtures, not signed Directory/security evidence.
  // Derive full nested distributions/releases from the existing schema-correct fixture.
  index.expires_at = '2099-10-06T04:35:40Z';
  const seed = index.plugins[0]!;
  index.plugins = Array.from({ length: 60 }, (_, i) => {
    const plugin = structuredClone(seed);
    plugin.name = `i18n-state-${String(i).padStart(2, '0')}`;
    plugin.display_name = `I18n State ${String(i).padStart(2, '0')}`;
    plugin.install_source = plugin.name;
    plugin.description = 'Deterministic state regression package';
    plugin.source.path = `plugins/${plugin.name}`;
    plugin.categories = [i < 54 ? 'state-large' : 'state-small'];
    plugin.default_distribution = `777genius/${plugin.name}`;
    plugin.declared_default_distribution = plugin.default_distribution;
    for (const distribution of plugin.distributions) {
      distribution.id = plugin.default_distribution;
      distribution.source.path = plugin.source.path;
      for (const release of distribution.releases) release.source.path = plugin.source.path;
      for (const target of [...distribution.targets, ...distribution.releases.flatMap((release) => release.targets)])
        target.authentication = target.client === 'codex' ? 'not_required' : 'required';
    }
    return plugin;
  });
  return index;
}

export async function projections(page: Page, index: RegistryIndex) {
  // Enter through a hydrated non-registry page. Decline extracted payloads so real
  // Nuxt useAsyncData fetches the intercepted, locale-neutral projection endpoints.
  await page.route('**/api/registry/**', (route) => {
    const endpoint = new URL(route.request().url()).pathname;
    const slug = endpoint.split('/plugin/')[1];
    return route.fulfill({ json: { ...index, plugins: endpoint.endsWith('/empty') ? [] : slug ? index.plugins.filter((p) => p.name === slug) : index.plugins } });
  });
  await page.route('**/discovery/**', (route) => route.abort());
  await page.route('**/security/**', (route) => route.abort());
  await page.goto('./download/');
  await expect(page.getByRole('heading', { name: downloadHeading('en'), exact: true })).toBeVisible();
  await hydrated(page);
  await page.route('**/_payload.json*', (route) => route.fulfill({ status: 404, body: '' }));
}

// Read signed grants and immutable source bytes independently of the production resolver/formatter.
export async function context7InstallExample(page: Page, client: ClientID) {
  const response = await page.request.get(`./api/registry/client/${client}`);
  expect(response.status()).toBe(200);
  const index = await response.json() as RegistryIndex;
  const plugin = index.plugins.find((item) => item.name === 'context7');
  expect(plugin?.trust_state).toBe('reviewed');
  const distribution = plugin?.distributions.find((item) => item.id === plugin.default_distribution);
  expect(distribution?.status).toBe('active');
  const release = distribution?.releases.find((item) => item.release_sequence === distribution.release_sequence);
  expect(release?.selectable).toBe(true);
  expect(release?.release_status).toBe('active');
  expect(release?.manifest_name).toBe('context7');
  let source = release!.source;
  expect(source.repository).toBe('upstash/context7');
  expect(source.revision).toMatch(/^[0-9a-f]{40}$/);
  expect(source.path).toBe('plugins/agent-plugins/context7');
  expect(source.tree_sha256).toMatch(/^sha256:[a-f0-9]{64}$/);
  expect(source.manifest_sha256).toMatch(/^sha256:[a-f0-9]{64}$/);
  // A signed alternative can support this client even when the declared
  // upstream default cannot. In that case the CLI selects the signed release;
  // the exact Git route is only the existing fallback when no grant exists.
  const signed = plugin!.distributions.some((candidate) => candidate.status === 'active' &&
    candidate.releases.some((item) => item.release_status === 'active' && item.selectable &&
      item.meets_minimum_capabilities && !item.blocking_clients.includes(client) &&
      (candidate.kind !== 'upstream' || item.materialized_clients.includes(client)) &&
      item.targets.some((target) => target.client === client && target.scopes.includes('user') &&
        target.canonical_closure?.eligible !== false && !target.app_binding)));
  if (!signed) {
    expect(plugin!.distributions.some((candidate) => candidate.releases.some((item) =>
      item.blocking_clients.includes(client) || item.targets.some((target) =>
        target.client === client || target.canonical_closure !== undefined)))).toBe(false);
    expect(release!.components.every((component) => ['mcp', 'skills'].includes(component))).toBe(true);
    // Zed cannot install the upstream Skills component. Its explicit fallback
    // must be the reviewed MCP-only community package, not a new target grant.
    if (client === 'zed' && release!.components.includes('skills')) {
      const community = plugin!.distributions.find((item) => item.id === '777genius/context7');
      expect(community?.kind).toBe('community');
      expect(community?.status).toBe('active');
      const fallback = community?.releases.find((item) => item.release_sequence === community.release_sequence);
      expect(fallback?.release_status).toBe('active');
      expect(fallback?.selectable).toBe(true);
      expect(fallback?.meets_minimum_capabilities).toBe(true);
      expect(fallback?.manifest_name).toBe('context7');
      expect(fallback?.components.length).toBe(1);
      expect(fallback?.components[0]).toBe('mcp');
      expect(fallback?.targets.some((target) => target.scopes.includes('user') &&
        !target.app_binding && !fallback!.blocking_clients.includes(target.client))).toBe(true);
      source = fallback!.source;
      expect(source.repository).toBe('777genius/universal-agent-plugins-registry');
      expect(source.path).toBe('plugins/context7');
      expect(source.revision).toMatch(/^[0-9a-f]{40}$/);
      expect(source.tree_sha256).toMatch(/^sha256:[a-f0-9]{64}$/);
      expect(source.manifest_sha256).toMatch(/^sha256:[a-f0-9]{64}$/);
    }
  }
  const selector = signed ? 'context7' : `github:${source.repository}@${source.revision}//${source.path}`;
  return {
    selector,
    pinned: !signed,
    command: `npx -y universal-agent-plugins@latest add ${selector} --target ${client}`,
  };
}

export async function openCardInstall(page: Page, card: Locator) {
  const trigger = card.locator('.plugin-card__install-toggle');
  // Position the control without inheriting the page's smooth route scroll.
  // This is preparatory scrolling, not a test of scrolling or reduced motion.
  await trigger.evaluate(element => element.scrollIntoView({ behavior: 'instant', block: 'center' }));
  const reveal = card.locator('xpath=ancestor::*[@data-scroll-reveal][1]');
  if (await reveal.count()) {
    await expect(reveal).toHaveClass(/scroll-reveal--visible/);
    await expect(reveal).toHaveCSS('opacity', '1');
    await expect.poll(() => reveal.evaluate(element =>
      new DOMMatrixReadOnly(getComputedStyle(element).transform).isIdentity,
    )).toBe(true);
  }
  await trigger.click({ trial: true });
  await trigger.click();
  await expect(trigger).toHaveAttribute('aria-expanded', 'true');
  await expect(page.getByRole('dialog')).toBeVisible();
}

export async function targets(page: Page, scope: Locator, names: string[]) {
  const isCard = await scope.evaluate(element => element.classList.contains('plugin-card'));
  if (isCard && !await page.getByRole('dialog').isVisible())
    await openCardInstall(page, scope);
  if (!isCard && await page.locator('.install-dialog').isVisible())
    await page.keyboard.press('Escape');
  const trigger = (isCard ? page.getByRole('dialog') : scope).locator('.app-multiselect__trigger');
  const compact = await trigger.count() > 0;
  if (compact) {
    await expect(trigger).toHaveAttribute('data-hydrated', 'true');
    await trigger.click();
    await expect(trigger).toHaveAttribute('aria-expanded', 'true');
  } else {
    await expect((isCard ? page.getByRole('dialog') : scope).locator('.app-multiselect__content--inline')).toBeVisible();
  }
  for (const name of names) {
    const checkbox = page.getByRole('checkbox', { name: new RegExp(`^${name}(?:\\s|$)`) });
    const checked = await checkbox.isChecked();
    // The tall popover may flip above/below the trigger while Playwright
    // scrolls a checkbox into view. Settle that positioning without input first.
    await checkbox.click({ trial: true });
    await checkbox.click();
    await expect(checkbox).toBeChecked({ checked: !checked });
  }
  if (compact) {
    await page.keyboard.press('Escape');
    await expect(trigger).toHaveAttribute('aria-expanded', 'false');
  }
}

export async function automatic(page: Page, scope: Locator, locale: PublishedLocale) {
  const trigger = scope.locator('.app-multiselect__trigger');
  const compact = await trigger.count() > 0;
  if (compact) await trigger.click();
  const auto = page.locator('.app-multiselect__auto');
  await expect(auto).toContainText(wording(locale)('registryUi.install.allInstalledAgentsRecommended'));
  await auto.click();
  await expect(auto).toHaveAttribute('aria-pressed', 'true');
  if (compact) await page.keyboard.press('Escape');
}

export async function exactCommands(page: Page, scope: Locator, name: string, target = '') {
  for (const verb of ['add', 'update', 'repair', 'remove']) {
    const snippet = scope.locator(
      verb === 'add'
        ? '.install-command-row .command-snippet--add'
        : `.command-stack > .command-snippet--${verb}`,
    );
    const targetFlag = target && (verb === 'add' || verb === 'repair') ? ` --target ${target.includes(',') ? `"${target}"` : target}` : '';
    const expected = `npx -y universal-agent-plugins@latest ${verb} ${name}${targetFlag}`;
    await expect(snippet.locator('code')).toHaveText(expected);
    await snippet.getByRole('button').click();
    await expect.poll(() => page.evaluate(() => navigator.clipboard.readText())).toBe(expected);
  }
}

// Preserve real signed mirror bytes and production trust verification. No fabricated signatures.
export async function delayedMirror(page: Page, kind: 'discovery' | 'security', fail = false) {
  const gate = deferred();
  const seen = deferred();
  const delivered = deferred();
  await page.route(`**/${kind}/latest.json`, async (route) => {
    seen.release();
    await gate.promise;
    if (fail) await route.fulfill({ status: 503, body: 'i18n-state delayed failure' });
    else {
      // This delayed full-body fixture intentionally delivers 200 on every
      // remount, even when the production cache sends conditional headers.
      const headers = route.request().headers();
      delete headers['if-none-match'];
      delete headers['if-modified-since'];
      // The Pages fixture server can reset a connection under concurrent E2E load.
      // Retry only network resets, never a bad status or signature.
      const response = await route.fetch({ headers, maxRetries: 2 }); // local static artifact only
      expect(response.status(), `${kind} mirror must exist in final artifact`).toBe(200);
      await route.fulfill({ response });
    }
    delivered.release();
  });
  return { ...gate, seen: seen.promise, delivered: delivered.promise };
}

// UI behavior tests use the exact signed mirror staged into the local Pages
// artifact, but must not age out when that mirror's public TTL has elapsed.
// The production verifier still checks its signatures and validity window.
let signedMirrorTestTime: Promise<Date> | undefined;
export async function setSignedMirrorTestTime(page: Page) {
  signedMirrorTestTime ??= (async () => {
    const windows = await Promise.all(['discovery', 'security'].map(async (kind) => {
      const latest = await page.request.get(`./${kind}/latest.json`);
      expect(latest.ok(), `${kind} pointer must exist in the assembled artifact`).toBe(true);
      const pointer = await latest.json() as { snapshot_path?: string };
      expect(pointer.snapshot_path).toMatch(/^snapshots\/\d{20}\.json$/);
      const response = await page.request.get(`./${kind}/${pointer.snapshot_path}`);
      expect(response.ok(), `${kind} signed snapshot must exist in the assembled artifact`).toBe(true);
      const snapshot = await response.json() as { generated_at?: string; expires_at?: string };
      const start = Date.parse(snapshot.generated_at ?? '');
      const end = Date.parse(snapshot.expires_at ?? '');
      expect(Number.isFinite(start) && Number.isFinite(end) && start < end, `${kind} validity window`).toBe(true);
      return { start, end };
    }));
    const start = Math.max(...windows.map((window) => window.start));
    const end = Math.min(...windows.map((window) => window.end));
    expect(start, 'signed mirror validity windows must overlap').toBeLessThan(end);
    return new Date(start + Math.floor((end - start) / 2));
  })();
  await page.clock.setFixedTime(await signedMirrorTestTime);
}
