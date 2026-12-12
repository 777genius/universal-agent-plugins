import type { ClientTarget } from '../types/registry';
import { assertClientCoverage } from '../utils/clientContract.ts';
import { clientIds, type ClientID } from './clientIds.generated.ts';

export interface ClientLandingPage extends ClientTarget {
  slug: string;
  presentationKey?: string;
  intro: string;
  delivery: string;
  activation: string;
  vendorDocsUrl?: string;
}

/** Public presentation only: keep technical compatibility and previously installed profiles intact.
 * Public activation must pass the published-capability guard against the qualified CLI release.
 */
// VS Code stays excluded by the owner freeze; public clients require release qualification.
export const hiddenPublicClientIds: ReadonlySet<string> = new Set<ClientID>([
  'vscode',
]);

const allClientLandingPages: ClientLandingPage[] = [
  {
    id: 'codex',
    slug: 'codex',
    name: 'Codex',
    icon: 'openai.svg',
    note: 'Skills and supported MCP transports',
    status: 'Supported',
    intro:
      'Install portable Agent Plugins 1.0 for Codex with one CLI command. Skills and supported MCP servers are prepared in the format Codex understands.',
    delivery:
      'The CLI prepares the OpenAI-compatible package and keeps its managed state reversible.',
    activation: 'Follow any activation hint printed by the CLI, then start a new Codex session.',
    vendorDocsUrl: 'https://developers.openai.com/codex/plugins',
  },
  {
    id: 'chatgpt',
    slug: 'chatgpt',
    name: 'ChatGPT',
    icon: 'openai.svg',
    note: 'Desktop: automatic via Codex CLI; Web: setup in ChatGPT',
    status: 'Supported',
    intro:
      'ChatGPT supports plugins on Desktop and Web. Desktop local plugins use the Codex CLI marketplace, while Web plugins require a compatible cloud app or marketplace connection.',
    delivery:
      'UAP installs eligible local Desktop packages through the Codex CLI and prepares qualified Web app bindings; it cannot silently install a cloud plugin into a ChatGPT account.',
    activation:
      'Desktop: open a new local thread and verify the plugin. Web: connect or install the app in ChatGPT and grant any required permissions.',
  },
  {
    id: 'cursor',
    slug: 'cursor',
    name: 'Cursor',
    icon: 'cursor.svg',
    note: 'Native Agent Plugin package',
    status: 'Supported',
    intro:
      'Install Agent Plugins 1.0 into Cursor projects without translating each plugin by hand. The CLI plans the native package before changing files.',
    delivery:
      'The CLI prepares supported Cursor plugin, skill and MCP components for the selected scope. The add command defaults to user scope; select project scope explicitly for add.',
    activation: 'Reload Cursor when requested, then verify that the plugin is discovered.',
    vendorDocsUrl: 'https://docs.cursor.com/context/mcp',
  },
  {
    id: 'copilot',
    slug: 'github-copilot-cli',
    name: 'GitHub Copilot CLI',
    icon: 'github-copilot.svg',
    note: 'Managed native plugin',
    status: 'Supported',
    intro:
      'Install Agent Plugins 1.0 through GitHub Copilot CLI using its native plugin workflow and the same lifecycle command used for other agents.',
    delivery:
      'The CLI uses the supported Copilot plugin layout and verifies the resulting install state. In project scope with stable Copilot CLI 1.0.81 or later, a compatible package is registered as a native project plugin.',
    activation: 'Restart or reload the client only when the native Copilot workflow asks for it.',
  },
  {
    id: 'vscode',
    slug: 'vscode',
    name: 'VS Code',
    icon: 'vscode.svg',
    note: 'Copilot plugin integration',
    status: 'Supported',
    intro:
      'Prepare Agent Plugins 1.0 for VS Code through the supported GitHub Copilot integration, with exact follow-up instructions when manual setup remains.',
    delivery:
      'The CLI reuses the compatible Copilot plugin package when the native client path is available.',
    activation:
      'If automatic activation is unavailable, follow the exact setting or import path printed by the CLI.',
  },
  {
    id: 'kiro',
    slug: 'kiro',
    name: 'Kiro',
    icon: 'kiro.svg',
    note: 'Managed skills and MCP configuration',
    status: 'Supported',
    intro:
      'Install Agent Plugins 1.0 for Kiro from the same portable package used by other AI agents.',
    delivery:
      'The CLI automatically installs owned Skills and MCP configuration for supported Kiro CLI versions, preserving unrelated settings. MCP requires the complete supported CLI distribution and writable configuration.',
    activation:
      'Sign in, approve access, and restart if prompted. Explicit preparation remains Prepared; installed files do not prove native loading, authentication, or live MCP execution.',
  },
  {
    id: 'claude',
    slug: 'claude-code',
    name: 'Claude Code',
    icon: 'claude.svg',
    note: 'Managed MCP configuration',
    status: 'Supported',
    intro:
      'Install Agent Plugins 1.0 for Claude Code with managed skills and MCP configuration instead of maintaining a separate setup by hand.',
    delivery:
      'The CLI creates the supported Claude Code projections and tracks them for update, repair, and removal.',
    activation:
      'Reload Claude Code when requested and complete any service sign-in in the client or provider.',
    vendorDocsUrl: 'https://code.claude.com/docs/en/discover-plugins',
  },
  {
    id: 'gemini',
    slug: 'gemini-cli',
    name: 'Gemini CLI',
    icon: 'gemini.svg',
    note: 'Managed MCP configuration',
    status: 'Supported',
    intro:
      'Install compatible Agent Plugins 1.0 for Gemini CLI while preserving the portable plugin package as the source of truth.',
    delivery:
      'The CLI writes the supported Gemini CLI configuration and compatible package components.',
    activation: 'Enable or reload the integration when Gemini CLI prints a follow-up step.',
    vendorDocsUrl: 'https://geminicli.com/docs/extensions/reference/',
  },
  {
    id: 'opencode',
    slug: 'opencode',
    name: 'OpenCode',
    icon: 'opencode.svg',
    note: 'Managed MCP configuration',
    status: 'Supported',
    intro:
      'Install Agent Plugins 1.0 into OpenCode projects with managed MCP configuration and reversible lifecycle state.',
    delivery:
      'The CLI prepares the supported project configuration and plugin components for OpenCode.',
    activation:
      'Open a new OpenCode session after installation so the project configuration is reloaded.',
    vendorDocsUrl: 'https://opencode.ai/docs/plugins/',
  },
  {
    id: 'cline',
    slug: 'cline',
    name: 'Cline',
    icon: 'cline.svg',
    note: 'Managed MCP configuration',
    status: 'Supported',
    intro:
      'Install compatible Agent Plugins 1.0 for Cline without rebuilding the MCP configuration for every plugin.',
    delivery: 'The CLI prepares and tracks the supported Cline MCP configuration.',
    activation:
      'Reload Cline and complete provider authentication. Project MCP requires the explicitly selected managed session and its CLINE_MCP_SETTINGS_PATH; ordinary startup does not select that configuration.',
  },
  {
    id: 'windsurf',
    slug: 'windsurf',
    name: 'Windsurf',
    icon: 'windsurf.svg',
    note: 'Managed skills and MCP configuration',
    status: 'Supported',
    intro: 'Install Agent Plugins 1.0 Skills and MCP servers for Windsurf / Devin with one CLI command.',
    delivery:
      'The CLI writes owned Skills and MCP configuration for Devin versions 3000.11.205 or 3000.12.57 in User and Project scope. Preparation does not prove discovery, trust, sign-in, or live execution.',
    activation:
      'Open or restart Devin in the selected project and review access. UAP checks installed Skills with the Devin CLI; verify MCP servers in Devin.',
  },
  {
    id: 'grok',
    slug: 'grok-build',
    name: 'Grok Build',
    icon: 'grok.svg',
    note: 'Native skills and MCP plugin; CLI verification',
    status: 'Supported',
    intro:
      'Install portable Agent Plugins 1.0 skills and MCP servers for Grok Build from the same CLI used for other clients.',
    delivery:
      "The CLI writes a native .grok-plugin manifest in Grok's user plugin directory and manages registration with the Grok CLI when available.",
    activation:
      'Grok Project preparation is limited to 1.0.67 (Skills only) and 1.0.70 (Skills and MCP). Grok 2.0.13 currently supports User scope only. Project MCP setup and Skill verification require 1.0.70. Opt-in Project enablement additionally requires Linux with Grok 1.0.70; existing trust and disabled preferences are preserved. Follow the printed trust and verification steps, then reload and verify.',
    vendorDocsUrl: 'https://docs.x.ai/build/features/skills-plugins-marketplaces',
  },
  {
    id: 'kimi',
    slug: 'kimi-code',
    name: 'Kimi Code',
    icon: 'kimi.svg',
    note: 'Managed user plugin with skills and MCP',
    status: 'Supported',
    intro:
      'Install portable Agent Plugins 1.0 skills and MCP servers into Kimi Code through a managed user plugin.',
    delivery:
      'The CLI writes a native .kimi-plugin manifest and registers the managed package while preserving unrelated Kimi plugins.',
    activation:
      'Run /reload or /new in Kimi Code. Runtime MCP connections and provider authentication still need confirmation in Kimi.',
    vendorDocsUrl: 'https://www.kimi.com/code/docs/en/kimi-code-cli/customization/plugins',
  },
  {
    id: 'qoder',
    slug: 'qoder',
    name: 'Qoder',
    icon: 'qoder.svg',
    note: 'Native skills and MCP plugin; CLI verification',
    status: 'Supported',
    intro:
      'Install portable Agent Plugins 1.0 skills and MCP servers for Qoder from the same CLI used for other clients.',
    delivery:
      'The CLI writes a native .qoder-plugin manifest and registers the managed package through the Qoder CLI when available.',
    activation:
      'Reload Qoder plugins or restart Qoder after installation. Runtime MCP connections and provider authentication still need confirmation in Qoder.',
  },
  {
    id: 'hermes',
    slug: 'hermes',
    name: 'Hermes Agent',
    icon: 'hermes.webp',
    note: 'User Skills/MCP; Project Skills and prepared MCP',
    status: 'Supported',
    intro:
      'Install native Hermes Agent Skills and MCP servers for your user or a selected Git project. Project MCP requires a verified standalone Hermes host bundle.',
    delivery:
      'UAP manages owned Skills and exact User MCP entries in config.yaml. Project MCP uses an explicitly confirmed managed project session. Project installation never modifies User MCP configuration.',
    activation:
      'Start a fresh Hermes session and review repository trust. Project MCP runs through the confirmed UAP project session; ordinary Hermes startup does not select it. Authentication and live MCP execution still need confirmation.',
    vendorDocsUrl: 'https://github.com/NousResearch/hermes-agent',
  },
  {
    id: 'antigravity',
    slug: 'antigravity',
    name: 'Google Antigravity',
    icon: 'antigravity.svg',
    note: 'Native User/Project plugins; activation requires verification',
    status: 'Prepared by CLI',
    intro:
      'Prepare native Google Antigravity plugins with supported Skills and MCP servers in the selected User or Project scope.',
    delivery:
      'UAP prepares a managed plugin folder under the selected user or project configuration, preserves unrelated plugins, and does not enable hooks implicitly.',
    activation:
      'Open or reload Antigravity and verify the plugin is discovered and enabled. Prepared files do not prove a model session, authentication, or live MCP execution.',
    vendorDocsUrl: 'https://antigravity.google/docs/build-plugins',
  },
  {
    id: 'pi',
    slug: 'pi',
    name: 'Pi',
    icon: 'pi.svg',
    note: 'Native Pi extensions, Skills and MCP',
    status: 'Supported',
    intro:
      'Install compatible Pi extensions, Skills, and stdio/Streamable HTTP MCP servers in user or project scope. Catalog packages require a compatible signed release; direct sources are validated by the CLI.',
    delivery:
      'The CLI installs eligible components in the selected Pi profile or project and tracks updates, repair, and removal.',
    activation:
      'Reload resources or restart Pi; trust the project and review MCP permissions if prompted.',
    vendorDocsUrl: 'https://pi.dev/docs/latest',
  },
  {
    id: 'qwen',
    slug: 'qwen-code',
    name: 'Qwen Code',
    icon: 'qwen.svg',
    note: 'User Skills/MCP; Project Skills and prepared MCP',
    status: 'Supported',
    intro:
      'Install portable Skills and MCP servers for Qwen Code in its user home or a selected project.',
    delivery:
      'The CLI writes owned Skill directories and exact MCP entries to settings.json in ~/.qwen (or $QWEN_HOME) or the project .qwen folder, preserving unrelated settings and comments. Native observations cover macOS arm64 only; Linux, Windows and editor runtime remain unverified.',
    activation: 'Approve project MCP servers with qwen mcp approve SERVER_NAME before starting a new interactive Qwen Code session; then restart Qwen Code or run /mcp. Workspace settings need a trusted folder when folder trust is enabled.',
    vendorDocsUrl: 'https://github.com/QwenLM/qwen-code',
  },
  {
    id: 'goose',
    slug: 'goose',
    name: 'Goose',
    icon: 'goose.svg',
    note: 'User Skills and MCP extensions',
    status: 'Supported',
    intro:
      'Install portable Agent Plugins 1.0 Skills and stdio or Streamable HTTP MCP servers for Goose in user scope.',
    delivery:
      'UAP writes owned extensions into Goose config.yaml without touching other settings, and Skills into the Goose config directory. Native observations cover macOS arm64 only; Linux, Windows and editor runtime remain unverified.',
    activation:
      'Start a new Goose session; extensions and Skills load when a session starts. Provider setup and authentication stay in Goose.',
    vendorDocsUrl: 'https://goose-docs.ai/',
  },
  {
    id: 'continue',
    slug: 'continue',
    name: 'Continue',
    icon: 'continue.svg',
    note: 'User Skills and MCP servers',
    status: 'Supported',
    intro:
      'Install portable Agent Plugins 1.0 Skills and stdio, Streamable HTTP or SSE MCP servers for Continue in user scope. Native observations cover the cn CLI on macOS arm64; editor extensions are not qualified by those observations.',
    delivery:
      'UAP adds owned entries to the mcpServers list of ~/.continue/config.yaml (or $CONTINUE_GLOBAL_DIR) without touching other settings, and Skills to its skills folder. Continue must have created config.yaml first. Native observations cover macOS arm64 only; Linux, Windows and editor runtime remain unverified.',
    activation:
      'Start a new cn session after Continue has created config.yaml; configure the model and provider in Continue.',
    vendorDocsUrl: 'https://docs.continue.dev/',
  },
  {
    id: 'amp',
    slug: 'amp',
    name: 'Amp',
    icon: 'amp.svg',
    note: 'User Skills/MCP; prepared project MCP',
    status: 'Supported',
    intro:
      'Install portable Skills and MCP servers for the Amp CLI in your user settings, or MCP servers in a selected project.',
    delivery:
      'The CLI writes owned Skill directories to ~/.config/amp/skills and exact amp.mcpServers entries to settings.json in ~/.config/amp or the project .amp folder, preserving unrelated settings and comments. Stdio servers start through the agentplugins launcher. Native observations cover macOS arm64 only; Linux, Windows and editor runtime remain unverified.',
    activation:
      'Start a new Amp thread. Project MCP servers wait for your approval: run amp mcp approve SERVER_NAME in the project or accept them when Amp asks.',
    vendorDocsUrl: 'https://ampcode.com/docs/cli',
  },
  {
    id: 'openclaw',
    slug: 'openclaw',
    name: 'OpenClaw',
    icon: 'openclaw.svg',
    note: 'User Skills and MCP servers',
    status: 'Supported',
    intro:
      'Install portable Skills and stdio, Streamable HTTP or SSE MCP servers for the OpenClaw personal assistant in user scope.',
    delivery:
      'The CLI adds owned entries to mcp.servers in ~/.openclaw/openclaw.json (or the OPENCLAW_STATE_DIR, OPENCLAW_PROFILE or OPENCLAW_HOME location) and Skill directories to the skills folder beside it, keeping unrelated settings and comments. A config that uses JSON5 syntax beyond comments and trailing commas, or $include for its MCP servers, is refused.',
    activation:
      'Start a new OpenClaw session. Model, channel and Gateway setup stay in OpenClaw.',
    vendorDocsUrl: 'https://docs.openclaw.ai/',
  },
  {
    id: 'zed',
    slug: 'zed',
    name: 'Zed',
    icon: 'zed.svg',
    note: 'User MCP servers',
    status: 'Supported',
    intro:
      'Install portable Agent Plugins 1.0 stdio or Streamable HTTP MCP servers for the Zed editor in user scope. Skills are not installed for Zed.',
    delivery:
      'UAP writes owned context_servers entries into Zed settings.json and keeps every other setting, comment and trailing comma.',
    activation:
      'Zed reloads settings.json while running; check Agent settings, MCP Servers for a green dot. Model provider setup stays in Zed.',
    vendorDocsUrl: 'https://zed.dev/docs/ai/mcp',
  },
];

assertClientCoverage(clientIds, allClientLandingPages, 'Agent presentation');

export const clientLandingPages: ClientLandingPage[] = allClientLandingPages.filter(
  (client) => !hiddenPublicClientIds.has(client.id),
);

export const clients: ClientTarget[] = clientLandingPages.map(
  ({ id, name, icon, note, status }) => ({ id, name, icon, note, status }),
);

// Shell consumers can use this contract with clients[] without importing message JSON.
export function clientPresentationKey(
  id: ClientTarget['id'],
): `registryUi.clients.${ClientTarget['id']}` {
  return `registryUi.clients.${id}`;
}

// IDs and URLs stay canonical; captions are resolved by the active locale at the UI boundary.
for (const client of clientLandingPages) client.presentationKey = clientPresentationKey(client.id);

export const clientLandingBySlug = new Map(
  clientLandingPages.map((client) => [client.slug, client]),
);

export const clientLandingById = new Map(clientLandingPages.map((client) => [client.id, client]));
