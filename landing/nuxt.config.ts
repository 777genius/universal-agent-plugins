import vuetify from 'vite-plugin-vuetify';
import { defineLink } from '@unhead/vue';
import { existsSync, readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { clientLandingPages } from './data/clients';
import { supportedLocales } from './data/i18n';
import { loadRegistryIndex } from './build/load-registry';
import { productRoutes } from './data/routes';
import { expandLocalizedRoutes } from './utils/localizedRoutes';
import { noindexStaticFallback } from './utils/seo';

// eslint-disable-next-line @typescript-eslint/no-explicit-any
declare const process: any;

const siteUrl =
  process.env.NUXT_PUBLIC_SITE_URL || 'https://777genius.github.io/universal-agent-plugins';
const githubRepo = process.env.NUXT_PUBLIC_GITHUB_REPO || '777genius/universal-agent-plugins';
const productName = process.env.NUXT_PUBLIC_PRODUCT_NAME || 'Universal Agent Plugins';
const githubReleasesUrl = `https://github.com/${githubRepo}/releases`;
const docsUrl =
  process.env.NUXT_PUBLIC_DOCS_URL ||
  'https://777genius.github.io/universal-agent-plugins/docs/en/';
const quickstartUrl =
  process.env.NUXT_PUBLIC_QUICKSTART_URL ||
  'https://777genius.github.io/universal-agent-plugins/docs/en/guide/quickstart.html';
const docsSitemapUrl =
  process.env.NUXT_PUBLIC_DOCS_SITEMAP_URL ||
  'https://777genius.github.io/universal-agent-plugins/docs/sitemap.xml';
const baseURL = process.env.NUXT_APP_BASE_URL || '/';
const registryRepositoryUrl =
  process.env.NUXT_PUBLIC_REGISTRY_REPOSITORY_URL ||
  'https://github.com/777genius/universal-agent-plugins-registry';
const registryPagesOrigin =
  process.env.NUXT_PUBLIC_REGISTRY_PAGES_ORIGIN ||
  'https://777genius.github.io/universal-agent-plugins-registry/';
const discoveryKeyID = process.env.NUXT_PUBLIC_DISCOVERY_KEY_ID || 'uap-discovery-2026-01';
const discoveryPublicKey =
  process.env.NUXT_PUBLIC_DISCOVERY_PUBLIC_KEY || 'IxWvGuscXR9crlCrGyBQZNqroYNVPbBA1B3pnjSffhc=';
// Public playback ID for the verified v35 product film; an empty override disables it.
const muxPlaybackId =
  process.env.NUXT_PUBLIC_MUX_PLAYBACK_ID ?? '00ye3602dO8m1g37czQBiYocS02JflZll002ZlyvX02YfaPg';

function resolveRegistrySnapshot(): string {
  const explicit = process.env.UAP_SIGNED_SNAPSHOT_PATH;
  if (explicit) return resolve(process.cwd(), explicit);

  const pointerPath = resolve(process.cwd(), 'public/registry/schemas/1/latest.json');
  if (!existsSync(pointerPath)) {
    throw new Error(
      'Signed registry mirror is missing. Run agentplugins-registry-mirror before preparing or building the landing site.',
    );
  }
  const pointer = JSON.parse(readFileSync(pointerPath, 'utf8')) as { snapshot_path?: unknown };
  if (typeof pointer.snapshot_path !== 'string' || !pointer.snapshot_path) {
    throw new Error(`Invalid signed registry pointer at ${pointerPath}`);
  }
  return resolve(dirname(pointerPath), pointer.snapshot_path);
}

const registryIndex = loadRegistryIndex(resolveRegistrySnapshot(), 'published_snapshot');
const htmlRoutes = productRoutes(
  registryIndex.plugins.map((plugin) => plugin.name),
  clientLandingPages.map((client) => client.slug),
);
const localizedRoutes = expandLocalizedRoutes(htmlRoutes);
const sitemapRoutes = localizedRoutes.filter((route) => route.indexable);

export default defineNuxtConfig({
  // DevTools deeply watches the large catalog payload on every UI state change.
  devtools: { enabled: false },
  // GHSA-mjrq-cffv-q4qc: keep the development workspace at this project root.
  workspaceDir: '.',
  compatibilityDate: '2026-01-19',
  ssr: true,
  features: {
    // These shared styles already have cacheable stylesheet links. Avoid
    // repeating the same CSS in every localized detail page's HTML payload.
    inlineStyles: (id) => {
      const moduleId = id?.replaceAll('\\', '/');
      return ![
        // Nuxt bundles the header and footer CSS under the layout module.
        '/layouts/default.vue',
        '/components/registry/DetailBreadcrumbs.vue',
        '/components/registry/SkillSpectorAssessment.vue',
        '/components/PageBackground.vue',
        '/components/registry/InstallPanel.vue',
        '/components/registry/AppMultiSelect.vue',
        '/components/registry/InstallScopeSelect.vue',
        '/components/registry/NativeCliCheckbox.vue',
        // Detail-page scoped CSS is also emitted as a cached page stylesheet.
        // Avoid repeating 400+ CSS source lines in every localized plugin HTML.
        '/pages/plugins/[slug].vue',
      ].some((component) => moduleId?.includes(component));
    },
  },
  experimental: {
    // Work around the current Nuxt dev-time #app-manifest regression.
    appManifest: false,
  },
  app: {
    baseURL,
    head: {
      link: [
        { rel: 'icon', type: 'image/svg+xml', href: `${baseURL}icon.svg` },
        { rel: 'icon', type: 'image/png', sizes: '32x32', href: `${baseURL}favicon-32.png` },
        { rel: 'shortcut icon', href: `${baseURL}favicon.ico` },
        { rel: 'apple-touch-icon', sizes: '180x180', href: `${baseURL}apple-touch-icon.png` },
        defineLink({
          rel: 'ai-catalog',
          type: 'application/ai-catalog+json',
          href: `${baseURL}.well-known/ai-catalog.json`,
        }),
        defineLink({ rel: 'ard', type: 'application/json', href: `${baseURL}.well-known/ard.json` }),
        defineLink({ rel: 'describedby', type: 'text/plain', href: `${baseURL}llms.txt` }),
        { rel: 'dns-prefetch', href: 'https://api.github.com' },
        { rel: 'stylesheet', href: `${baseURL}fonts/fonts.css` },
      ],
    },
  },
  modules: ['@pinia/nuxt', '@nuxtjs/i18n', '@vueuse/nuxt', '@nuxt/icon', '@nuxt/eslint'],
  icon: {
    // The static site has no icon API. Bundle the language switcher's dynamic names.
    mode: 'svg',
    provider: 'none',
    serverBundle: false,
    clientBundle: {
      scan: false,
      icons: ['gb', 'ru', 'ua', 'es', 'fr', 'cn', 'in', 'sa', 'br', 'xx']
        .map((country) => `circle-flags:${country}`),
    },
  },
  typescript: {
    // Preserve the Nuxt 3 compiler contract during this framework upgrade.
    tsConfig: { compilerOptions: { noUncheckedIndexedAccess: false } },
  },
  css: ['~/assets/styles/main.scss', '~/assets/styles/registry.scss'],
  components: [
    {
      path: '~/components',
      pathPrefix: false,
    },
  ],
  build: {
    transpile: ['vuetify'],
  },
  vue: {
    compilerOptions: {
      isCustomElement: (tag: string) => tag.startsWith('swiper-'),
    },
  },
  vite: {
    plugins: [vuetify({ autoImport: true })],
  },
  nitro: {
    compressPublicAssets: true,
    hooks: {
      'prerender:generate'(route) {
        if (
          ['/200.html', '/404.html'].includes(route.route) &&
          typeof route.contents === 'string'
        ) {
          route.contents = noindexStaticFallback(route.contents);
        }
      },
    },
    prerender: {
      crawlLinks: false,
      routes: [
        ...localizedRoutes.map((route) => route.path),
        '/api/registry/catalog',
        '/api/registry/empty',
        ...clientLandingPages.map((client) => `/api/registry/client/${client.id}`),
        ...registryIndex.plugins.map((plugin) => `/api/registry/plugin/${plugin.name}`),
        '/api/releases/latest',
        '/sitemap.xml',
        '/robots.txt',
        '/llms.txt',
        '/.well-known/ai-catalog.json',
        '/.well-known/ard.json',
      ],
    },
  },
  routeRules: {
    '/_nuxt/**': {
      headers: { 'Cache-Control': 'public, max-age=31536000, immutable' },
    },
  },
  i18n: {
    vueI18n: './i18n.config.ts',
    locales: [...supportedLocales],
    defaultLocale: 'en',
    strategy: 'prefix_except_default',
    trailingSlash: true,
    langDir: 'locales',
    // Published locales have explicit URLs. Keep the requested route instead
    // of redirecting automatically from the browser's language preference.
    detectBrowserLanguage: false,
  },
  runtimeConfig: {
    // The complete reviewed Directory is server/build-only. Route-scoped API
    // projections keep unrelated plugin records out of every page payload.
    registryIndex,
    seo: {
      sitemapRoutes,
    },
    github: {
      token: process.env.GITHUB_TOKEN,
    },
    public: {
      siteUrl,
      // Route identities only: never expose the reviewed registry records.
      seoRoutes: htmlRoutes,
      githubRepo,
      productName,
      githubReleasesUrl,
      docsUrl,
      quickstartUrl,
      docsSitemapUrl,
      baseURL,
      repositoryUrl: registryRepositoryUrl,
      registryPagesOrigin,
      discoveryKeyID,
      discoveryPublicKey,
      muxPlaybackId,
      skillspectorCohortLatestUrl:
        process.env.NUXT_PUBLIC_SKILLSPECTOR_COHORT_LATEST_URL ||
        'https://raw.githubusercontent.com/777genius/universal-agent-plugins-registry/skillspector-cohort-releases/reports/skillspector/cohort/v1/latest.json',
      skillspectorV3ManifestUrl:
        process.env.NUXT_PUBLIC_SKILLSPECTOR_V3_MANIFEST_URL ||
        'https://raw.githubusercontent.com/777genius/universal-agent-plugins-registry/skillspector-reports/reports/skillspector/v3/index.json',
      skillspectorManifestUrl:
        process.env.NUXT_PUBLIC_SKILLSPECTOR_MANIFEST_URL ||
        'https://raw.githubusercontent.com/777genius/universal-agent-plugins-registry/skillspector-reports/reports/skillspector/v2/index.json',
      skillspectorReportsUrl:
        process.env.NUXT_PUBLIC_SKILLSPECTOR_REPORTS_URL ||
        'https://raw.githubusercontent.com/777genius/universal-agent-plugins-registry/skillspector-reports/reports/skillspector/v1/index.json',
      skillsCatalogEndpoint:
        process.env.NUXT_PUBLIC_SKILLS_CATALOG_ENDPOINT ||
        'https://api.universal-agent-plugins.com/v1/skills',
    },
  },
});
