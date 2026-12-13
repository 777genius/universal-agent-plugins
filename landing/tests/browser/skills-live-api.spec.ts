import assert from 'node:assert/strict';
import { expect, test } from '@playwright/test';
import type { SkillsCatalogPage } from '../../types/skillsCatalog.ts';
import { sortSkillsForCatalog } from '../../data/catalogCuration.ts';
import { skillInstallCommand, skillRepositoryUrl } from '../../utils/skillsCatalog.ts';

// Opt-in integration: staging Pages + actual public API bytes. Staging uses a
// narrow CORS bridge because the public API permits the production origin, not
// localhost. We do not synthesize/modify any API JSON or convert failures to 200.
test('staged Skills interface renders every live catalog install command truthfully', async ({ page }) => {
  test.skip(process.env.UAP_E2E_LIVE_SKILLS !== '1', 'Opt-in real public API E2E');
  let livePage: SkillsCatalogPage | undefined;
  const sourceResponses = new Map<string, { http: number; status?: string; source?: string }>();
  await page.route('https://api.universal-agent-plugins.com/v1/skills**', async (route) => {
    const url = new URL(route.request().url());
    // The staged localhost page is not an allowed production CORS origin.
    // Ask the real API as the production origin, then expose the unchanged
    // status/body to localhost. The separate API acceptance checks true CORS.
    const response = await route.fetch({
      timeout: 20000,
      maxRetries: 1,
      headers: {
        ...route.request().headers(),
        origin: 'https://universal-agent-plugins.com',
      },
    });
    if (
      url.pathname === '/v1/skills' &&
      url.searchParams.get('view') === 'popular' &&
      url.searchParams.get('page') === '0' &&
      response.ok()
    ) {
      livePage = (await response.json()) as SkillsCatalogPage;
    }
    if (url.pathname.endsWith('/document')) {
      const body = await response.json().catch(() => ({}));
      sourceResponses.set(url.searchParams.get('id')!, {
        http: response.status(), status: body.status, source: body.source,
      });
    }
    await route.fulfill({
      response,
      headers: { ...response.headers(), 'access-control-allow-origin': '*' },
    });
  });

  await page.goto('plugins/?tab=skills&skillScan=all');
  const cards = page.locator('.skills-catalog .skill-card');
  await expect(cards.first()).toBeVisible({ timeout: 30000 });
  assert.ok(livePage && livePage.items.length > 0, 'The live Skills API returned no items');
  // All valid API Skills remain visible. An unverified name is not an exact install selector.
  const sample = livePage.items;
  const eligible = sample.filter(item => Boolean(skillInstallCommand(item)));
  assert.ok(eligible.length > 0, 'No command-eligible Skills in live catalog');
  const initial = Math.min(sample.length, 48);
  await expect(cards).toHaveCount(initial);

  // This browser test verifies real API data and UI filtering; the separate
  // native and published npm jobs prove actual installation on real sources.
  for (let count = initial; count < sample.length; count = Math.min(count + 48, sample.length)) {
    await page.getByRole('button', { name: /Show more Skills/ }).last().click();
    await expect(cards).toHaveCount(Math.min(count + 48, sample.length));
  }

  const renderedIds = await cards.evaluateAll(nodes =>
    nodes.map(node => node.getAttribute('data-skill-id')));
  const displayed = sortSkillsForCatalog(sample);
  expect(renderedIds).toEqual(displayed.map(item => item.id));
  const unavailable = displayed.filter(item => !skillInstallCommand(item));
  let legacyRecovered = 0;
  for (const [index, item] of displayed.entries()) {
    const command = skillInstallCommand(item);
    const button = cards.nth(index).locator('.plugin-card__install-toggle');
    if (!command) {
      await expect(button, `No unsafe Install for ${item.id}`).toHaveCount(0);
      await expect(cards.nth(index).locator('.plugin-card__unavailable')).toBeVisible();
    } else {
      if (item.availability === 'unsupported-source') legacyRecovered++;
      await expect(button).toHaveCount(1);
      await expect(button).toHaveAccessibleName(
        (skillRepositoryUrl(item) ? 'Choose Skill in CLI: ' : 'Installation: ') + item.title);

    }
  }
  expect(sourceResponses.size, 'Catalog rendering must not resolve every Git repository').toBe(0);
  const firstInstall = displayed.findIndex(item => Boolean(skillInstallCommand(item) && skillRepositoryUrl(item)));
  assert.ok(firstInstall >= 0, 'No Git source with a real CLI picker');
  const selected = displayed[firstInstall]!;
  const repository = skillRepositoryUrl(selected)!;
  const sourceReply = page.waitForResponse(response =>
    response.url().includes('/v1/skills/document?') &&
    new URL(response.url()).searchParams.get('id') === selected.id,
  { timeout: 16000 }).catch(() => undefined);
  await cards.nth(firstInstall).locator('.plugin-card__install-toggle').click();
  await sourceReply;
  const outcome = sourceResponses.get(selected.id);
  const dialog = page.getByRole('dialog');
  if (outcome?.http === 200 && outcome.source === selected.source.repository && outcome.status === 'resolved') {
    await expect(dialog.locator('.command-snippet code')).toHaveText(skillInstallCommand(selected)!);
  } else if (outcome?.http === 200 && outcome.source === selected.source.repository && outcome.status === 'not_found') {
    await expect(dialog.locator('.command-snippet')).toHaveCount(0);
    await expect(dialog).toContainText('No installable Skill was found in this source');
  } else {
    await expect(dialog.locator('.command-snippet code')).toHaveText(
      'npx -y universal-agent-plugins@latest skills add ' + repository);
    await expect(dialog).toContainText('Choosing another Skill does not install this one');
  }
  console.log(JSON.stringify({
    live: true, checked: sample.length, commandEligible: eligible.length,
    legacyRecovered, visibleWithoutInstall: unavailable.length, sourceResponses: [...sourceResponses],
    physicalInstallationProvenHere: false,
  }));
});
