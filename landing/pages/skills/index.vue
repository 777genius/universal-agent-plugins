<script setup lang="ts">
import type { SkillListing, SkillsView } from '~/types/skillsCatalog';
import type { InstallScope } from '~/types/registry';
import { useInstallPreferencesStore } from '~/stores/installPreferences';
import { skillClients, skillTargetSupported } from '~/data/skillClients';
import {
  SKILL_AGENT_TARGET_PLACEHOLDER,
  skillAgentCommands,
  skillDetailIdAvailable,
  skillIdentityFromId,
  skillMatchesSelection,
  skillListCommand,
  skillInstallation,
  skillPublisherUrl,
  skillRemoveCommand,
  skillRepositoryUrl,
} from '~/utils/skillsCatalog';

const { t, n } = useI18n({ useScope: 'local' });
const localePath = useLocalePath();
const route = useRoute();
const { asset } = useSite();
const selectedSkill = useState<SkillListing | null>('skills-catalog:selected-skill', () => null);

const listingId = computed(() => {
  const value = route.query.id;
  return typeof value === 'string' && skillDetailIdAvailable(value) ? value : '';
});
const sourceIdentity = computed(() => skillIdentityFromId(listingId.value));
function queryName(): string {
  const value = route.query.q;
  if (typeof value === 'string' && value.trim() && value.length <= 512) return value.trim();
  return listingId.value.split(':').at(-1) ?? '';
}
const name = ref(queryName());
watch(() => route.query, () => { name.value = queryName(); });
const search = ref(name.value);
watch(name, (value) => { search.value = value; });
const view = ref<SkillsView>('popular');
const { items, loading: catalogLoading } = useSkillsCatalog(search, view);
const listedSkill = computed(() =>
  items.value.find((item) => skillMatchesSelection(item, listingId.value, name.value)) ??
  (selectedSkill.value && skillMatchesSelection(selectedSkill.value, listingId.value, name.value)
    ? selectedSkill.value : undefined),
);
// Never preview one Skill while offering the install command for a different
// name just because the URL's untrusted query parameter was changed.
const documentName = computed(() => listedSkill.value?.skillNameHint ?? name.value);
const {
  document: sourceDocument,
  loading: documentLoading,
  failed: documentFailed,
  waitingForRetry: documentWaitingForRetry,
  retry: retryDocument,
} = useSkillDocument(listingId, documentName);
const resolvedDocument = computed(() => {
  const result = sourceDocument.value;
  const source = sourceIdentity.value;
  if (!result || !source || typeof result.source !== 'string' ||
      result.listingId !== listingId.value || result.skillName !== documentName.value) return undefined;
  // An untrusted listing ID can look like a domain yet fail IDNA parsing.
  // It must not crash a directly linked Skill page or leak another source.
  try {
    const expectedSource = source.repository ?? new URL(source.url).hostname;
    return result.source.toLowerCase() === expectedSource.toLowerCase() ? result : undefined;
  } catch {
    return undefined;
  }
});
// The catalog search may omit an existing Skill. A successful source read
// still supplies a valid install identity, without fabricating install metrics.
const fallbackSkill = computed<SkillListing | undefined>(() => {
  if (resolvedDocument.value?.status !== 'resolved' || !sourceIdentity.value) return undefined;
  return {
    id: listingId.value,
    providerId: 'skills-sh',
    providerUrl: '',
    title: name.value,
    skillNameHint: name.value,
    source: sourceIdentity.value,
    metrics: { installs: 0, window: 'all-time' },
    availability: 'unverified',
  };
});
const skill = computed(() => listedSkill.value ?? fallbackSkill.value);
const repositoryUrl = computed(() => skill.value ? skillRepositoryUrl(skill.value) : undefined);
const publisherUrl = computed(() => skill.value ? skillPublisherUrl(skill.value) : undefined);
const sourceUrl = computed(() => repositoryUrl.value ?? publisherUrl.value);
const sourceName = computed(() =>
  skill.value?.source.repository ??
  publisherUrl.value?.replace('https://', '') ??
  t('registryUi.skills.externalSource'),
);
const isBusy = computed(() => !skill.value && (catalogLoading.value || documentLoading.value));
const preferences = useInstallPreferencesStore();
const allowedTargets = skillClients.map((client) => client.id);
const chooseInTerminal = ref(true);
const targets = ref<string[]>(['codex']);
const scope = ref<InstallScope>('user');
watch(() => skill.value?.id, (id) => {
  if (!id) return;
  const saved = preferences.readPackage(`skill:${id}`, allowedTargets);
  chooseInTerminal.value = saved.autoDetect;
  targets.value = saved.targetIds.length ? saved.targetIds : ['codex'];
  scope.value = saved.scope;
}, { immediate: true });
const activeTab = ref<'command' | 'prompt'>('command');
const installation = computed(() => skill.value
  ? skillInstallation(skill.value, chooseInTerminal.value ? undefined : targets.value, scope.value, resolvedDocument.value)
  : { mode: 'unavailable' as const, command: undefined });
const command = computed(() => installation.value.command);
const removeCommand = computed(() =>
  installation.value.mode === 'exact' && skill.value ? skillRemoveCommand(skill.value, chooseInTerminal.value ? undefined : targets.value, scope.value) : undefined,
);
const listCommand = computed(() => skillListCommand(scope.value));
const prompt = computed(() => {
  const agent = installation.value.mode === 'exact' && skill.value
    ? skillAgentCommands(skill.value, chooseInTerminal.value ? undefined : targets.value, scope.value)
    : undefined;
  if (!agent) return '';
  const text = t('registryUi.skills.detail.promptText', { preview: agent.preview, apply: agent.apply });
  return agent.needsTarget
    ? text + '\n' + t('registryUi.skills.detail.promptTargetNote', {
      placeholder: SKILL_AGENT_TARGET_PLACEHOLDER,
      agents: allowedTargets.filter(id => skillTargetSupported(id, scope.value)).join(', '),
    })
    : text;
});
watch(() => installation.value.mode, mode => { if (mode !== 'exact') activeTab.value = 'command'; });
const options = computed(() =>
  skillClients.map((client) => ({
    value: client.id,
    disabled: !skillTargetSupported(client.id, scope.value),
    label: client.name,
    icon: asset('client-icons/' + client.icon),
  })),
);
const terminalOption = computed(() => ({
  label: t('registryUi.skills.chooseInTerminal'),
  summary: t('registryUi.skills.chooseInTerminal'),
  description: t('registryUi.skills.chooseInTerminalHelp'),
}));
function saveChoice() {
  if (!skill.value) return;
  preferences.selectPackage(`skill:${skill.value.id}`, {
    targetIds: targets.value, autoDetect: chooseInTerminal.value, expanded: true, scope: scope.value,
  }, allowedTargets);
}
function updateTargets(values: string[]) {
  const supported = new Set<string>(allowedTargets);
  const next = values.filter((value) => supported.has(value) && skillTargetSupported(value, scope.value));
  if (next.length) {
    targets.value = next;
    saveChoice();
  }
}
function updateTerminal(value: boolean) {
  chooseInTerminal.value = value;
  saveChoice();
}
function updateScope(value: InstallScope) {
  scope.value = value;
  targets.value = targets.value.filter(id => skillTargetSupported(id, value));
  if (!targets.value.length) chooseInTerminal.value = true;
  saveChoice();
}
function selectTab(tab: 'command' | 'prompt', focus = false) {
  if (tab === 'prompt' && !prompt.value) tab = 'command';
  activeTab.value = tab;
  if (focus) void nextTick(() => document.getElementById('skills-' + tab + '-tab')?.focus());
}
function onTabKeydown(event: KeyboardEvent) {
  if (!['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(event.key)) return;
  event.preventDefault();
  const next = event.key === 'Home' ? 'command' :
    event.key === 'End' ? 'prompt' :
      activeTab.value === 'command' ? 'prompt' : 'command';
  selectTab(next, true);
}

// Preserve the published route's locale, canonical identity and structured
// metadata. Query-specific Skills are client-resolved and must remain noindex.
usePageSeo(
  () =>
    skill.value
      ? skill.value.title + ' | Universal Agent Plugins'
      : 'Agent Skills | Universal Agent Plugins',
  () => t('registryUi.skills.intro'),
  { translate: false, robots: 'noindex, follow' },
);
</script>

<template>
  <div class="registry-surface skills-detail">
    <PageBackground />
    <div class="container skills-detail__container">
      <DetailBreadcrumbs
        :back-to="localePath({ path: '/plugins/', query: { tab: 'skills' } })"
        :back-label="t('registryUi.skills.detail.backToSkills')"
        :label="t('registryUi.skills.detail.breadcrumb')"
        :parents="[
          {
            label: t('registryUi.skills.skills'),
            to: localePath({ path: '/plugins/', query: { tab: 'skills' } }),
          },
        ]"
        :current="skill?.title ?? t('registryUi.skills.detail.skill')"
      />

      <div v-if="isBusy" class="skills-detail__panel" role="status">
        {{ t(documentWaitingForRetry ? 'registryUi.skills.detail.waitingDocument' : 'registryUi.skills.loading') }}
      </div>
      <div v-else-if="!skill" class="skills-detail__panel skills-detail__empty">
        <h1>{{ t('registryUi.skills.detail.notFound') }}</h1>
        <p>{{ t(documentFailed ? 'registryUi.skills.detail.documentUnavailable' : 'registryUi.skills.detail.notFoundHelp') }}</p>
        <div class="skills-detail__actions">
          <button v-if="documentFailed" type="button" class="button button--secondary" @click="retryDocument">
            {{ t('registryUi.skills.retry') }}
          </button>
          <NuxtLink class="button button--secondary" :to="localePath({ path: '/plugins/', query: { tab: 'skills' } })">
            {{ t('registryUi.skills.detail.backToSkills') }}
          </NuxtLink>
        </div>
      </div>
      <div v-else class="skills-detail__columns">
        <main class="skills-detail__main">
          <header class="skills-detail__header">
            <p class="skills-detail__eyebrow">{{ t('registryUi.skills.detail.skill') }}</p>
            <h1>{{ skill.title }}</h1>
            <p class="skills-detail__origin">
              <a v-if="sourceUrl" :href="sourceUrl" target="_blank" rel="noopener noreferrer">
                {{ sourceName }} <span aria-hidden="true">↗</span>
              </a>
              <span v-else>{{ sourceName }}</span>
            </p>
          </header>

          <section id="skill-install" class="skills-detail__panel">
            <h2>{{ t('registryUi.skills.detail.installation') }}</h2>
            <template v-if="command">
              <div class="skills-detail__tabs" role="tablist" :aria-label="t('registryUi.skills.detail.installation')" @keydown="onTabKeydown">
                <button
                  id="skills-command-tab"
                  type="button"
                  role="tab"
                  aria-controls="skills-install-panel"
                  :aria-selected="activeTab === 'command'"
                  :tabindex="activeTab === 'command' ? 0 : -1"
                  :class="{ 'skills-detail__tab--active': activeTab === 'command' }"
                  @click="selectTab('command')"
                >{{ t('registryUi.skills.detail.command') }}</button>
                <button
                  id="skills-prompt-tab"
                  :disabled="!prompt"
                  type="button"
                  role="tab"
                  aria-controls="skills-install-panel"
                  :aria-selected="activeTab === 'prompt'"
                  :tabindex="activeTab === 'prompt' ? 0 : -1"
                  :class="{ 'skills-detail__tab--active': activeTab === 'prompt' }"
                  @click="selectTab('prompt')"
                >{{ t('registryUi.skills.detail.prompt') }}</button>
              </div>
              <div
                id="skills-install-panel"
                role="tabpanel"
                tabindex="0"
                :aria-labelledby="'skills-' + activeTab + '-tab'"
                class="skills-detail__install-body"
              >
                <InstallScopeSelect
                  :model-value="scope"
                  :project-available="true"
                  @update:model-value="updateScope"
                />
                <AppMultiSelect
                  :model-value="targets"
                  :auto-selected="chooseInTerminal"
                  :auto-option="terminalOption"
                  :label="t('registryUi.skills.chooseAgents')"
                  :options="options"
                  :automatic-help="t('registryUi.skills.chooseInTerminalHelp')"
                  @update:model-value="updateTargets"
                  @update:auto-selected="updateTerminal"
                />
                <CommandSnippet
                  :command="activeTab === 'command' ? command : prompt"
                  :label="activeTab === 'command' ? t(installation.mode === 'picker' ? 'registryUi.skills.selectInCli' : 'registryUi.skills.detail.command') : t('registryUi.skills.detail.prompt')"
                  kind="add"
                />
                <p v-if="installation.mode === 'picker'" class="skills-detail__hint">
                  {{ t('registryUi.skills.unverifiedSelection', { name: skill.title }) }}
                </p>
                <NativeCliCheckbox />
                <template v-if="activeTab === 'command'">
                  <CommandSnippet
                    v-if="removeCommand"
                    :command="removeCommand"
                    :label="t('registryUi.skills.detail.remove')"
                    kind="remove"
                  />
                  <CommandSnippet
                    v-else-if="listCommand"
                    :command="listCommand"
                    :label="t('registryUi.skills.detail.savedName')"
                  />
                  <p class="skills-detail__hint">
                    {{ t(removeCommand ? 'registryUi.skills.detail.removeHint' : 'registryUi.skills.detail.removeByListedName') }}
                  </p>
                </template>
              </div>
            </template>
            <p v-else class="skills-detail__hint">
              {{ t(installation.mode === 'missing' ? 'registryUi.skills.sourceNotFound' : 'registryUi.skills.detail.exactNameUnavailable') }}
            </p>
          </section>

          <section class="skills-detail__panel skills-detail__document">
            <h2>SKILL.md</h2>
            <p v-if="documentLoading" role="status" class="skills-detail__hint">{{ t(documentWaitingForRetry ? 'registryUi.skills.detail.waitingDocument' : 'registryUi.skills.detail.loadingDocument') }}</p>
            <template v-else-if="resolvedDocument?.status === 'resolved' && resolvedDocument.markdown">
              <p class="skills-detail__hint skills-detail__document-caption">{{ t('registryUi.skills.detail.sourceDocumentNotice') }}</p>
              <SkillMarkdown
                :markdown="resolvedDocument.markdown"
                :raw-label="t('registryUi.skills.detail.rawDocument')"
              />
            </template>
            <div v-else class="skills-detail__document-empty">
              <p>{{ t('registryUi.skills.detail.documentUnavailable') }}</p>
              <button v-if="documentFailed" type="button" class="button button--secondary" @click="retryDocument">
                {{ t('registryUi.skills.retry') }}
              </button>
              <a v-if="sourceUrl" :href="sourceUrl" target="_blank" rel="noopener noreferrer">
                {{ t('registryUi.skills.detail.viewPublisher') }} <span aria-hidden="true">↗</span>
              </a>
            </div>
          </section>

          <section class="skills-detail__panel">
            <h2>{{ t('registryUi.skills.detail.security') }}</h2>
            <SkillSpectorAssessment
              :subject="skill.source.kind === 'github' && skill.source.repository
                ? { kind: 'skill', repository: skill.source.repository, name: skill.skillNameHint }
                : undefined"
              :applicable="skill.source.kind === 'github' && Boolean(skill.source.repository)"
              :name="skill.title"
              scope="skill"
            />
          </section>
        </main>

        <aside class="skills-detail__sidebar">
          <div class="skills-detail__panel skills-detail__facts">
            <dl>
              <div v-if="listedSkill">
                <dt>{{ t('registryUi.skills.detail.installs') }}</dt>
                <dd>{{ n(listedSkill.metrics.installs) }}</dd>
                <p class="skills-detail__hint">{{ t('registryUi.skills.metric.' + listedSkill.metrics.window, { count: n(listedSkill.metrics.installs) }) }}</p>
              </div>
              <div>
                <dt>{{ t('registryUi.skills.detail.source') }}</dt>
                <dd>
                  <a v-if="sourceUrl" :href="sourceUrl" target="_blank" rel="noopener noreferrer">{{ sourceName }} ↗</a>
                  <span v-else>{{ sourceName }}</span>
                </dd>
              </div>
              <div v-if="resolvedDocument?.commit">
                <dt>{{ t('registryUi.skills.detail.revision') }}</dt>
                <dd><code>{{ resolvedDocument.commit.slice(0, 12) }}</code></dd>
              </div>
            </dl>
            <p v-if="listedSkill" class="skills-detail__hint">{{ t('registryUi.skills.detail.metricsNotice') }}</p>
          </div>
        </aside>
      </div>
    </div>
  </div>
</template>

<i18n locale="en" lang="json" src="../../features/skills-catalog/locales/en.json" />
<i18n locale="ru" lang="json" src="../../features/skills-catalog/locales/ru.json" />
<i18n locale="uk" lang="json" src="../../features/skills-catalog/locales/uk.json" />
<i18n locale="zh" lang="json" src="../../features/skills-catalog/locales/zh.json" />
<i18n locale="es" lang="json" src="../../features/skills-catalog/locales/es.json" />
<i18n locale="hi" lang="json" src="../../features/skills-catalog/locales/hi.json" />
<i18n locale="ar" lang="json" src="../../features/skills-catalog/locales/ar.json" />
<i18n locale="pt" lang="json" src="../../features/skills-catalog/locales/pt.json" />
<i18n locale="fr" lang="json" src="../../features/skills-catalog/locales/fr.json" />

<style lang="scss" src="../../features/skills-catalog/detail.scss"></style>
