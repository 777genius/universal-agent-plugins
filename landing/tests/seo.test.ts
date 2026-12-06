import { productRoutes } from '../data/routes.ts';
import { candidateLocales } from '../data/i18n.ts';
import { expandLocalizedRoutes, isIndexablePath } from '../utils/localizedRoutes.ts';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { describe, it } from 'node:test';
import { labelLines, socialGrid, socialImageSvg } from '../build/social-image.ts';
import { clients } from '../data/clients.ts';
import { CLI_INVOCATION } from '../utils/commands.ts';
import {
  canonicalPath,
  pageRouteSeo,
  noindexStaticFallback,
  productSoftwareSchema,
  seoDescription,
  spdxLicenseUrl,
} from '../utils/seo.ts';

describe('SEO foundations', () => {
  it('normalizes every indexable page to its GitHub Pages directory URL', () => {
    assert.equal(canonicalPath('/'), '/');
    assert.equal(canonicalPath('/plugins'), '/plugins/');
    assert.equal(canonicalPath('plugins/gitlab/'), '/plugins/gitlab/');
    assert.equal(canonicalPath('//plugins//gitlab//'), '/plugins/gitlab/');
  });

  it('keeps generated plugin descriptions complete and within snippet guidance', () => {
    const description = seoDescription([
      'Install the Example Agent Plugin for Codex, Claude Code, and Cursor.',
      'A deliberately long explanation '.repeat(8),
    ]);
    assert.ok(description.length <= 160);
    assert.ok(description.endsWith('…'));
    assert.equal(description.includes('  '), false);
  });

  it('publishes complete free software application data', () => {
    const schema = productSoftwareSchema({
      siteUrl: 'https://example.com/product/',
      githubUrl: 'https://github.com/example/product',
      releasesUrl: 'https://github.com/example/product/releases',
      docsUrl: 'https://example.com/product/docs/',
      description: 'One CLI for Agent Plugins 1.0.',
    });
    assert.equal(schema.url, 'https://example.com/product/');
    assert.deepEqual(schema.offers, {
      '@type': 'Offer',
      price: '0',
      priceCurrency: 'USD',
    });
    assert.equal(schema.isAccessibleForFree, true);
    assert.equal(schema.installUrl, 'https://www.npmjs.com/package/universal-agent-plugins');
    assert.equal(schema.screenshot, 'https://example.com/product/og-image.png?v=20261121');
    assert.deepEqual(schema.publisher, { '@id': 'https://example.com/product/#organization' });
    assert.equal(spdxLicenseUrl('Apache-2.0'), 'https://spdx.org/licenses/Apache-2.0.html');
    assert.equal(spdxLicenseUrl('invalid license'), undefined);
  });
});

describe('manifest-driven localized SEO', () => {
  const routes = productRoutes(['context7'], ['github-copilot-cli']);
  for (const base of ['/', '/universal-agent-plugins/']) {
    it(`keeps reciprocal locale identity and applies base once at ${base}`, () => {
      const site = `https://example.test${base}`;
      for (const locale of candidateLocales) {
        const relative = `${locale === 'en' ? '' : `/${locale}`}/plugins/context7/`;
        for (const input of [relative, `${base}${relative.slice(1)}`]) {
          const seo = pageRouteSeo(
            `${input}?q=hello#security`,
            routes,
            site,
            base,
            candidateLocales,
          );
          assert.equal(seo.canonical, `${site}${relative.slice(1)}`);
          assert.deepEqual(
            seo.alternates.map((link) => link.hreflang),
            [...candidateLocales, 'x-default'],
          );
          assert.equal(
            seo.alternates.find((link) => link.hreflang === locale)?.href,
            seo.canonical,
          );
          assert.equal(seo.ogLocale, {
            en: 'en_US', ru: 'ru_RU', uk: 'uk_UA', zh: 'zh_CN', es: 'es_ES',
            hi: 'hi_IN', ar: 'ar', pt: 'pt_BR', fr: 'fr_FR',
          }[locale]);
          assert.equal(seo.ogAlternates.length, candidateLocales.length - 1);
        }
      }
    });
  }
  it('indexes a stable standalone Skills overview, never dynamic third-party Skill details', () => {
    for (const base of ['/', '/universal-agent-plugins/']) {
      const routes = productRoutes(['context7'], ['codex']);
      const root = `https://example.test${base}`;
      const overview = pageRouteSeo('/agent-skills/', routes, root, base);
      const russian = pageRouteSeo('/ru/agent-skills/', routes, root, base);
      assert.equal(overview.canonical, root + 'agent-skills/');
      assert.equal(russian.canonical, root + 'ru/agent-skills/');
      assert.equal(overview.current?.indexable, true);
      assert.deepEqual(
        overview.alternates.map(({ hreflang }) => hreflang),
        [...candidateLocales, 'x-default'],
      );
      assert.equal(isIndexablePath('/ru/agent-skills/', routes), true);
      assert.equal(isIndexablePath('/agent-skills/', routes), true);
      // The existing query-driven third-party SKILL.md viewer remains noindex,
      // even if callers supply a specific external source or name.
      const details = pageRouteSeo('/skills/?id=skills-sh:someone/repo:skill', routes, root, base);
      assert.equal(details.current?.indexable, false);
      assert.deepEqual(details.alternates, []);
      assert.equal(isIndexablePath('/skills/', routes), false);
    }
  });

  it('preserves canonical distinctions without inventing routes or publishing drafts', () => {
    const get = (path: string) => pageRouteSeo(path, routes, 'https://example.test', '/');
    assert.equal(get('/create-plugin/').canonical, 'https://example.test/create-plugin/');
    assert.deepEqual(get('/create-plugin/').alternates, []);
    for (const path of [
      '/plugins/community/?source=test',
      '/plugins/missing/',
      '/agents/',
      '/agents/copilot/',
      '/de/',
      '/api/registry/catalog',
    ]) {
      assert.equal(get(path).canonical, undefined, path);
      assert.deepEqual(get(path).alternates, [], path);
    }
    assert.equal(
      get('/agents/github-copilot-cli/').canonical,
      'https://example.test/agents/github-copilot-cli/',
    );
    assert.throws(() => productRoutes(['community'], []), /Reserved/);
    assert.throws(() => productRoutes(['same', 'same'], []), /duplicate/);
  });
  it('keeps temporarily unlisted products out of every indexable manifest', () => {
    const held = productRoutes(['context7', 'agent-notifications'], ['codex']);
    const hidden = held.find((route) => route.path === '/plugins/agent-notifications/');
    assert.ok(hidden, 'the held-back product keeps its direct URL');
    assert.equal(hidden.indexable, false);
    assert.equal(held.find((route) => route.path === '/plugins/context7/')!.indexable, true);
    assert.equal(
      expandLocalizedRoutes(held).some(
        (route) => route.indexable && route.path.includes('agent-notifications'),
      ),
      false,
    );
    assert.equal(isIndexablePath('/plugins/agent-notifications/', held), false);
    assert.equal(isIndexablePath('/uk/plugins/agent-notifications/', held), false);
    assert.equal(isIndexablePath('/plugins/context7/', held), true);
  });
});

it('marks shared static fallbacks noindex without rewriting script or asset bytes', () => {
  const html =
    '<!doctype html><html><head><link rel="stylesheet" href="/_nuxt/style.css"><script>window.fixture="<meta>";</script></head><body><script src="/_nuxt/app.js"></script></body></html>';
  const result = noindexStaticFallback(html);
  assert.equal(result.replace('<meta name="robots" content="noindex, follow">', ''), html);
  assert.equal(noindexStaticFallback(result), result);
  assert(
    !noindexStaticFallback(
      html.replace('<head>', '<head><meta name="robots" content="index">'),
    ).includes('content="index"'),
  );
  assert.throws(() => noindexStaticFallback('not html'), /no HTML head/);
});

it('accepts localized software captions without changing machine identity', () => {
  const schema = productSoftwareSchema({
    siteUrl: 'https://example.test/',
    githubUrl: 'https://github.com/example/product',
    releasesUrl: 'https://example.test/releases',
    docsUrl: 'https://example.test/docs/en/',
    description: 'fixture-description',
    applicationSubCategory: 'fixture-category',
    softwareRequirements: 'fixture-requirements',
    featureList: 'fixture-features',
  });
  assert.equal(schema.applicationSubCategory, 'fixture-category');
  assert.equal(schema.softwareRequirements, 'fixture-requirements');
  assert.equal(schema.featureList, 'fixture-features');
  assert.equal(schema['@id'], 'https://example.test/#software');
  assert.equal(schema.installUrl, 'https://www.npmjs.com/package/universal-agent-plugins');
});

describe('social preview', () => {
  it('is generated from the public client list and shows every agent', () => {
    // Regenerate with: node --experimental-strip-types scripts/render-social-image.mjs
    const committed = readFileSync(new URL('../public/og-image.svg', import.meta.url), 'utf8');
    assert.equal(committed, socialImageSvg({ clients, command: CLI_INVOCATION }));
    for (const client of clients) {
      assert.ok(committed.includes(`href="client-icons/${client.icon}"`), client.id);
    }
    assert.equal(committed.match(/class="agent"/g)?.length, clients.length);
    assert.ok(committed.includes('href="icon.svg"'), 'uses the site logo');
    assert.doesNotMatch(committed, /&amp; more|SELECTED CLIENTS|ONE CLI\.|One plugin\.|agents\.</);
  });

  it('fits the agent grid to the number of clients', () => {
    assert.deepEqual([socialGrid(16).columns, socialGrid(16).rows], [4, 4]);
    assert.deepEqual([socialGrid(17).columns, socialGrid(17).rows], [4, 5]);
    assert.deepEqual([socialGrid(22).columns, socialGrid(22).rows], [5, 5]);
    assert.throws(() => socialGrid(60), /cannot fit 60 agents/);
    assert.deepEqual(labelLines('GitHub Copilot CLI', 13), ['GitHub', 'Copilot CLI']);
    assert.deepEqual(labelLines('Claude Code', 13), ['Claude Code']);
  });
});
