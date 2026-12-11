import type { SkillCommandResolution } from '../utils/skillsCatalog';

export interface SkillDocument extends SkillCommandResolution {
  markdown?: string;
  sha256?: string;
  commit?: string;
  hasResources?: boolean;
}

const defaultRetrySeconds = 20;
const maxRetrySeconds = 30;

async function retryDelay(response: Response): Promise<number | undefined> {
  let retryAfter: unknown;
  try {
    retryAfter = ((await response.json()) as { retryAfter?: unknown }).retryAfter;
  } catch {
    // The header is not necessarily exposed by CORS, so use the API default.
  }
  if (retryAfter === undefined) return defaultRetrySeconds * 1000;
  if (typeof retryAfter !== 'number' || !Number.isInteger(retryAfter) || retryAfter < 1 || retryAfter > maxRetrySeconds) return undefined;
  return retryAfter * 1000;
}

function waitForRetry(signal: AbortSignal, delay: number): Promise<boolean> {
  return new Promise((resolve) => {
    if (signal.aborted) return resolve(false);
    const cancel = () => { clearTimeout(timer); resolve(false); };
    const timer = setTimeout(() => {
      signal.removeEventListener('abort', cancel);
      resolve(true);
    }, delay);
    signal.addEventListener('abort', cancel, { once: true });
  });
}

// Document resolution is independent of the catalog's bounded search result
// window, so a shared detail URL can load without a previous card click.
export function useSkillDocument(
  id: Ref<string>, name: Ref<string>,
  options: { enabled?: Ref<boolean>; retryBusy?: boolean; timeoutMs?: number } = {},
) {
  const requestTimeoutMs = options.timeoutMs ?? 15000;
  const retryBusy = options.retryBusy !== false;
  const config = useRuntimeConfig();
  // Share bounded public source results within this Nuxt app.
  const cache = useState<Record<string, { result: SkillDocument; expires: number }>>(
    'skills:source-documents', () => ({}),
  );
  const document = shallowRef<SkillDocument>();
  const loading = ref(false);
  const failed = ref(false);
  const waitingForRetry = ref(false);
  let current: AbortController | undefined;
  let generation = 0;

  async function load(force = false) {
    const request = ++generation;
    current?.abort();
    waitingForRetry.value = false;
    if (options.enabled?.value === false || !id.value || !name.value) {
      loading.value = false;
      return;
    }
    document.value = undefined;
    failed.value = false;
    const listingId = id.value;
    const skillName = name.value;
    const key = JSON.stringify([config.public.skillsCatalogEndpoint, listingId, skillName]);
    const saved = force ? undefined : cache.value[key];
    if (saved && saved.expires > Date.now()) {
      document.value = saved.result;
      loading.value = false;
      return;
    }
    const controller = new AbortController();
    current = controller;
    loading.value = true;
    try {
      const catalog = String(config.public.skillsCatalogEndpoint);
      const endpoint = catalog.replace(/\/v1\/skills\/?$/, '/v1/skills/document');
      if (endpoint === catalog) throw new Error('Invalid Skills endpoint');
      const params = new URLSearchParams({ id: listingId, name: skillName });
      const options = {
        signal: controller.signal,
        headers: { Accept: 'application/json' },
      };
      const fetchDocument = async () => {
        const timeout = setTimeout(() => controller.abort(), requestTimeoutMs);
        try {
          const response = await fetch(endpoint + '?' + params, options);
          return new Response(await response.text(), { status: response.status, headers: response.headers });
        }
        finally { clearTimeout(timeout); }
      };
      let response = await fetchDocument();
      if (response.status === 429 && retryBusy) {
        const delay = await retryDelay(response);
        if (delay !== undefined && request === generation && !controller.signal.aborted) {
          waitingForRetry.value = true;
          const ready = await waitForRetry(controller.signal, delay);
          if (!ready || request !== generation) return;
          waitingForRetry.value = false;
          response = await fetchDocument();
        }
      }
      if (!response.ok) throw new Error('Skill document unavailable');
      const result = (await response.json()) as SkillDocument;
      if (
        !['resolved', 'selection_required', 'not_found', 'incomplete', 'unavailable'].includes(result.status) ||
        result.status === 'resolved' &&
          (typeof result.markdown !== 'string' || result.markdown.length > 65536)
      ) throw new Error('Invalid Skill document');
      if (request === generation && !controller.signal.aborted) {
        const bound = { ...result, listingId, skillName };
        document.value = bound;
        const entries = Object.entries(cache.value).filter(([, item]) => item.expires > Date.now()).slice(-63);
        cache.value = { ...Object.fromEntries(entries), [key]: { result: bound, expires: Date.now() + 300000 } };
      }
    } catch {
      if (request === generation) failed.value = true;
    } finally {
      if (request === generation) {
        loading.value = false;
        waitingForRetry.value = false;
      }
    }
  }

  onMounted(() => { void load(); });
  watch(options.enabled ? [id, name, options.enabled] : [id, name], () => { void load(); });
  onScopeDispose(() => {
    generation++;
    current?.abort();
  });
  return { document, loading, failed, waitingForRetry, retry: () => load(true) };
}
