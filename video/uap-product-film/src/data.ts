export const FPS = 30;
export const WIDTH = 1920;
export const HEIGHT = 1080;
export const HERO_COMMAND = 'npx universal-agent-plugins add marketing-kit';
export const SITE = 'universal-agent-plugins.com';

export type ClientId = 'codex' | 'claude' | 'gemini';
export type Client = {
  id: ClientId;
  name: string;
  short: string;
  icon: string;
  tint: string;
  delivery: readonly string[];
  next: readonly string[];
  result: 'Installed' | 'Prepared' | 'Activation required';
};

// Frozen editorial reenactment. No client runtime or account is accessed.
export const CLIENTS: readonly Client[] = [
  {id: 'codex', name: 'OpenAI Codex', short: 'Codex', icon: 'openai.svg',
    tint: '#aebdff', delivery: ['Projected', '1 skill + 3 MCP servers'],
    next: ['Start a new session'], result: 'Installed'},
  {id: 'claude', name: 'Claude Code', short: 'Claude', icon: 'claude.svg',
    tint: '#eeab8f', delivery: ['Projected', '1 skill + 3 MCP servers'],
    next: ['/reload-plugins or', 'start a new session'], result: 'Installed'},
  {id: 'gemini', name: 'Gemini CLI', short: 'Gemini', icon: 'gemini.svg',
    tint: '#aab5ff', delivery: ['Native', '1 skill + 3 MCP servers'],
    next: ['Reload or restart', 'Gemini CLI'], result: 'Installed'},
];

export const ECOSYSTEM = [
  {name: 'Codex', icon: 'openai.svg'},
  {name: 'Claude Code', icon: 'claude.svg'},
  {name: 'Gemini CLI', icon: 'gemini.svg'},
  {name: 'Cursor', icon: 'cursor.svg'},
  {name: 'ChatGPT', icon: 'openai.svg'},
  {name: 'Copilot CLI', icon: 'github-copilot.svg'},
  {name: 'Kiro', icon: 'kiro.svg'},
  {name: 'OpenCode', icon: 'opencode-dark.svg'},
  {name: 'Cline', icon: 'cline-dark.svg'},
  {name: 'Windsurf', icon: 'windsurf-dark.svg'},
  {name: 'Grok', icon: 'grok.svg'},
  {name: 'Kimi', icon: 'kimi.svg'},
  {name: 'Qoder', icon: 'qoder.svg'},
  {name: 'Hermes Agent', icon: 'hermes.webp'},
  {name: 'Google Antigravity', icon: 'antigravity.svg'},
  {name: 'Pi', icon: 'pi.svg'},
  {name: 'Qwen Code', icon: 'qwen.svg'},
  {name: 'Goose', icon: 'goose.svg'},
  {name: 'Continue', icon: 'continue.svg'},
  {name: 'Amp', icon: 'amp.svg'},
] as const;

export const FIXTURE = {
  checkedOn: '2026-10-04',
  installerVersion: '0.1.74',
  package: 'marketing-kit',
  version: '0.1.0',
  source: '777genius/universal-agent-plugins-registry',
  sourcePath: 'plugins/marketing-kit',
  fullSource: 'github.com/777genius/universal-agent-plugins-registry/plugins/marketing-kit',
  authentication: 'Notion and HubSpot sign-in required after installation',
  verification: 'package validated',
  scope: 'user',
  referenceCommit: '128b01ff2b4f',
  referenceTree: '8f0c8ac61097',
  snapshotPlugins: 2521,
  notificationStars: 814,
  notificationsPlatform: {
    macos: ['Claude', 'Codex', 'OpenCode'],
    linux: ['Claude', 'Codex', 'OpenCode', 'Gemini'],
    windows: ['Claude', 'Codex', 'OpenCode', 'Gemini'],
  },
  soundAndFocus: ['Claude', 'Codex'],
  sdkModule: 'github.com/777genius/plugin-kit-ai/sdk',
  authoringAvailability: 'Source-build preview',
  reenactment: 'Illustrative flow · timing condensed',
} as const;

// Scene identity stays stable when scenes are inserted or display copy changes.
export const SCENE_IDS = [
  'ecosystem', 'discover', 'command', 'choose', 'plan', 'progress',
  'dependencies', 'save', 'export', 'restore', 'projectRestore', 'manage', 'skills', 'creators', 'notifications', 'finale',
] as const;
export type SceneId = typeof SCENE_IDS[number];
export const LEGACY_SCENE_IDS: readonly SceneId[] = [
  'ecosystem', 'discover', 'command', 'choose', 'plan', 'progress', 'creators', 'notifications', 'finale',
];
export const NARRATION: Record<SceneId, string> = {
  ecosystem: 'Easily install a plugin or skill for all your agents. Universal Agent Plugins.',
  discover: 'Find your next plugin. Filter by capability.',
  command: 'One simple command installs it across your selected agents.',
  choose: 'UAP detects your installed clients. Choose the agents you want.',
  plan: 'Review the plan.',
  progress: 'Follow progress for every agent.',
  dependencies: 'When you install dependencies, UAP pulls them in automatically.',
  save: 'Your plugins and exact versions are saved automatically.',
  export: 'Move your setup to another computer. Export two files.',
  restore: 'Copy them over, then import. Same plugins. Same versions. For you, or share with a friend.',
  projectRestore: 'Each project keeps its own versions. Your teammate installs the exact same dependencies.',
  skills: 'And you can install skills, too. Choose the skills section on the site. Or enter a path to a skill — from GitHub, or other sources.',
  manage: 'Update when you need to. Remove when you’re done.',
  creators: 'Build universal plugins, or bring plugin and skill management into your own app.',
  notifications: 'Agent Notifications. Built with UAP. Desktop alerts and webhooks, with sound and click-to-focus.',
  finale: 'Universal agent plugins dot com.',
};

export const REQUIRED_ASSETS = [
  'uap-logo-v34.svg', 'logo.png', 'agent-notifications-logo.png',
  'device-laptop.png', 'device-desktop.png',
  'os-apple.svg', 'os-linux.svg', 'os-windows.svg',
  'landing-icon.svg', 'context7.svg', 'googlechrome.svg', 'atlassian.svg', 'playwright.svg',
  'hubspot.svg', 'notion.svg', 'figma.svg', 'pi.svg',
  ...new Set(ECOSYSTEM.map((client) => client.icon)),
  'terminal-ghostty.svg',
  'terminal-iterm2.svg',
  'terminal-warp.svg',
  'terminal-kitty.svg',
  'terminal-wezterm.svg',
  'terminal-vscode.svg',
  'terminal-cursor.svg',
  'terminal-jetbrains.svg',
  'terminal-generic-terminal.svg',
  'terminal-alacritty.svg',
  'terminal-hyper.svg',
  'terminal-gnome-terminal.svg',
  'terminal-konsole.svg',
  'terminal-tilix.svg',
  'terminal-terminator.svg',
  'terminal-xfce4-terminal.svg',
  'terminal-mate-terminal.png',
  'terminal-windows-terminal.png',
  'terminal-powershell.svg',
  'terminal-conemu.png',
  'terminal-tmux.svg',
  'terminal-zellij.svg',

];
