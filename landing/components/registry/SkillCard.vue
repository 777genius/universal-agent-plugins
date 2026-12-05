<script setup lang="ts">
import { mdiGithub } from '@mdi/js';
import type { SkillListing } from '~/types/skillsCatalog';
import type { InstallScope } from '~/types/registry';
import { skillClients, skillTargetSupported } from '~/data/skillClients';
import {
  skillDetailIdAvailable,
  skillDetailRoute,
  skillInstallCommand,
  skillNeedsManualSelection,
  skillPublisherUrl,
  skillRepositoryUrl,
} from '~/utils/skillsCatalog';
import { useInstallPreferencesStore } from '~/stores/installPreferences';
import { recommendedSkillKey, recommendedSkillDescription } from '~/data/catalogCuration';

const props = defineProps<{ skill: SkillListing }>();
const localePath = useLocalePath();
const selectedSkill = useState<SkillListing | null>('skills-catalog:selected-skill', () => null);
function rememberSkill() {
  selectedSkill.value = props.skill;
}
const { t, n } = useI18n({ useScope: 'parent' });
const { asset } = useSite();
const preferences = useInstallPreferencesStore();
const identity = `skill:${props.skill.id}`;
const allowed = skillClients.map((client) => client.id);
const saved = preferences.readPackage(identity, allowed);
const expanded = ref(false);
const chooseInTerminal = ref(saved.autoDetect);
const targets = ref(saved.targetIds.length ? saved.targetIds : ['codex']);
const scope = ref<InstallScope>(saved.scope);
const repositoryUrl = computed(() => skillRepositoryUrl(props.skill));
const editorialKey = computed(() => recommendedSkillKey(props.skill));
// Use only the URL already validated by skillRepositoryUrl; never pass an
// arbitrary upstream DTO field to the public SkillSpector repository lookup.
const repositoryName = computed(
  () =>
    /^https:\/\/(?:github\.com|raw\.githubusercontent\.com)\/([^/]+\/[^/]+)/.exec(
      repositoryUrl.value ?? '',
    )?.[1],
);
const publisherUrl = computed(() => skillPublisherUrl(props.skill));
const detailAvailable = computed(
  () =>
    Boolean(repositoryUrl.value || publisherUrl.value) && skillDetailIdAvailable(props.skill.id),
);
const needsManualSelection = computed(() => skillNeedsManualSelection(props.skill));
const command = computed(() =>
  skillInstallCommand(props.skill, chooseInTerminal.value ? undefined : targets.value, scope.value),
);
const options = computed(() =>
  skillClients.map((client) => ({
    value: client.id,
    disabled: !skillTargetSupported(client.id, scope.value),
    label: client.name,
    icon: asset(`client-icons/${client.icon}`),
  })),
);
const terminalOption = computed(() => ({
  label: t('registryUi.skills.chooseInTerminal'),
  summary: t('registryUi.skills.chooseInTerminal'),
  description: t('registryUi.skills.chooseInTerminalHelp'),
}));
function saveChoice() {
  preferences.selectPackage(
    identity,
    {
      targetIds: targets.value,
      autoDetect: chooseInTerminal.value,
      expanded: expanded.value,
      scope: scope.value,
    },
    allowed,
  );
}
function updateTargets(values: string[]) {
  const next = values.filter((id) => allowed.includes(id as (typeof allowed)[number]) && skillTargetSupported(id, scope.value));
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
</script>

<template>
  <CatalogCard class="skill-card" :data-skill-id="skill.id">
    <div class="plugin-card__identity">
      <div class="plugin-card__identity-copy">
        <h3 :title="skill.title">
          <NuxtLink
            v-if="detailAvailable"
            :to="localePath(skillDetailRoute(skill))"
            @click="rememberSkill"
            >{{ skill.title }}</NuxtLink
          >
          <span v-else>{{ skill.title }}</span>
        </h3>
        <p class="plugin-card__source-label">
          <a
            v-if="repositoryUrl"
            :href="repositoryUrl"
            target="_blank"
            rel="noreferrer"
            class="skill-card__repository"
            ><svg viewBox="0 0 24 24" aria-hidden="true">
              <path :d="mdiGithub" fill="currentColor" /></svg
            >{{ repositoryName }}</a
          >
          <a
            v-else-if="publisherUrl"
            :href="publisherUrl"
            target="_blank"
            rel="noreferrer noopener"
            >{{ publisherUrl.replace('https://', '') }}</a
          >
          <span v-else>{{ t('registryUi.skills.externalSource') }}</span>
        </p>
      </div>
    </div>
    <p v-if="editorialKey" class="skill-card__benefit">
      {{ recommendedSkillDescription(editorialKey, t) }}
    </p>
    <SkillSpectorAssessment
      :subject="
        repositoryName
          ? { kind: 'skill', repository: repositoryName, name: skill.skillNameHint }
          : undefined
      "
      :applicable="Boolean(repositoryName)"
      :name="skill.title"
      scope="skill"
    />
    <p class="skill-card__metric">
      {{
        t(`registryUi.skills.metric.${skill.metrics.window}`, { count: n(skill.metrics.installs) })
      }}
    </p>
    <div class="plugin-card__bottom">
      <InstallDialog
        v-if="command"
        v-model:open="expanded"
        :title="t('registryUi.card.installName', { name: skill.title })"
        :source="repositoryName || publisherUrl || t('registryUi.skills.externalSource')"
        :source-url="repositoryUrl || publisherUrl || undefined"
        @update:open="saveChoice"
      >
        <template #trigger>
          <button
            type="button"
            class="plugin-card__install-toggle"
            :aria-label="t('registryUi.card.installName', { name: skill.title })"
          >
            {{ t('registryUi.card.install') }}
          </button>
        </template>
        <div class="plugin-card__install-panel">
          <div class="plugin-card__install">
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
              full-width
              :automatic-help="t('registryUi.skills.chooseInTerminalHelp')"
              @update:model-value="updateTargets"
              @update:auto-selected="updateTerminal"
            />
          </div>
          <p v-if="needsManualSelection" class="plugin-card__unavailable">
            {{ t('registryUi.skills.manualSkillSelection') }}
          </p>
        </div>
        <template #footer>
          <CommandSnippet :command="command" :label="t('registryUi.card.add')" kind="add" compact />
          <NativeCliCheckbox />
        </template>
      </InstallDialog>
      <p v-else class="plugin-card__unavailable">
        {{
          t(
            repositoryUrl
              ? 'registryUi.skills.unsupportedName'
              : publisherUrl
                ? 'registryUi.skills.invalidPublisherName'
                : 'registryUi.skills.unsupportedSource',
          )
        }}
      </p>
    </div>
  </CatalogCard>
</template>
