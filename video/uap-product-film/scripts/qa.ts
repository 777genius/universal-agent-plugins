import {execFileSync} from 'node:child_process';
import {mkdirSync, readFileSync, writeFileSync} from 'node:fs';
import {join} from 'node:path';
import {assertManifest, assertSchedule, createSchedule, eventFrame, sceneTiming, VISUAL_CUES, type AudioManifest} from '../src/timing.ts';
import {type SceneId} from '../src/data.ts';
import {OUTPUT, ROOT} from './files.ts';

const props = JSON.parse(readFileSync(join(OUTPUT, 'render-props.json'), 'utf8')) as {audio: AudioManifest};
assertManifest(props.audio);
const schedule = createSchedule(props.audio);
assertSchedule(schedule);
const directory = join(OUTPUT, 'qa-revision');
mkdirSync(directory, {recursive: true});
const cues: {scene: SceneId; virtualFrame: number; name: string}[] = [
 {scene:'finale',virtualFrame:20,name:'final-url-typing'},
 {scene:'finale',virtualFrame:60,name:'final-url-complete'},
 {scene:'projectRestore',virtualFrame:20,name:'project-source-pairs'},
 {scene:'projectRestore',virtualFrame:65,name:'project-transfer'},
 {scene:'projectRestore',virtualFrame:100,name:'project-install'},
 {scene:'projectRestore',virtualFrame:180,name:'project-matching-pins'},
  {scene: 'ecosystem', virtualFrame: 24, name: 'orbit-start'},
  {scene: 'ecosystem', virtualFrame: 90, name: 'orbit-middle'},
  {scene: 'ecosystem', virtualFrame: 150, name: 'orbit-end'},
  {scene: 'discover', virtualFrame: 22, name: 'catalog-enter-early'},
  {scene: 'discover', virtualFrame: 32, name: 'catalog-enter-middle'},
  {scene: 'discover', virtualFrame: 44, name: 'catalog-enter-complete'},
  {scene: 'discover', virtualFrame: 91, name: 'dropdown-click'},
  {scene: 'discover', virtualFrame: 98, name: 'dropdown-selected'},
  {scene: 'discover', virtualFrame: 82, name: 'dropdown'},
  {scene: 'discover', virtualFrame: 112, name: 'pointer-to-search'},
  {scene: 'discover', virtualFrame: 135, name: 'pointer-search'},
  {scene: 'discover', virtualFrame: 170, name: 'pointer-to-install'},
  {scene: 'discover', virtualFrame: 220, name: 'install-before'},
  {scene: 'discover', virtualFrame: 232, name: 'install-click'},
  {scene: 'discover', virtualFrame: 244, name: 'install-release'},
  {scene: 'discover', virtualFrame: 270, name: 'install-morph'},
  {scene: 'discover', virtualFrame: 359, name: 'discover-end'},
  {scene: 'command', virtualFrame: 0, name: 'command-start'},
  {scene: 'command', virtualFrame: 68, name: 'installation-scopes'},
  {scene: 'command', virtualFrame: 120, name: 'command-morph'},
  {scene: 'command', virtualFrame: 175, name: 'command-panel'},
  {scene: 'choose', virtualFrame: 20, name: 'choose-arrow-start'},
  {scene: 'choose', virtualFrame: 62, name: 'choose-arrow-moving'},
  {scene: 'choose', virtualFrame: 84, name: 'choose-arrow-codex'},
  {scene: 'choose', virtualFrame: 104, name: 'choose-press-deselect'},
  {scene: 'choose', virtualFrame: 154, name: 'choose-press-reselect'},
  {scene: 'choose', virtualFrame: 110, name: 'selection'},
  {scene: 'plan', virtualFrame: 180, name: 'yes-before'},
  {scene: 'plan', virtualFrame: 218, name: 'yes-morph-early'},
  {scene: 'plan', virtualFrame: 250, name: 'yes-morph-middle'},
  {scene: 'plan', virtualFrame: 299, name: 'yes-morph-complete'},
  {scene: 'progress', virtualFrame: 0, name: 'progress-start'},
  {scene: 'notifications', virtualFrame: 160, name: 'terminal-hidden'},
  {scene: 'notifications', virtualFrame: 185, name: 'terminal-enter'},
  {scene: 'notifications', virtualFrame: 196, name: 'terminal-bounce'},
  {scene: 'plan', virtualFrame: 90, name: 'yes-default'},
  {scene: 'plan', virtualFrame: VISUAL_CUES.planConfirm + 4, name: 'yes-press'},
  {scene: 'progress', virtualFrame: 115, name: 'progress-mixed'},
  {scene: 'progress', virtualFrame: 230, name: 'progress-complete'},
  {scene: 'skills', virtualFrame: 60, name: 'skills-tab'},
  {scene: 'skills', virtualFrame: 100, name: 'skills-rows'},
  {scene: 'skills', virtualFrame: 180, name: 'skills-source'},
  {scene: 'skills', virtualFrame: 265, name: 'skills-command'},
  {scene: 'creators', virtualFrame: 180, name: 'sdk-features'},
  {scene: 'creators', virtualFrame: 60, name: 'sdk-early'},
  {scene: 'creators', virtualFrame: 120, name: 'sdk-middle'},
  {scene: 'creators', virtualFrame: 240, name: 'sdk-integration'},
  {scene: 'creators', virtualFrame: 300, name: 'sdk-install'},
  {scene: 'creators', virtualFrame: 390, name: 'sdk-update'},
  {scene: 'creators', virtualFrame: 480, name: 'sdk-remove'},
  {scene: 'notifications', virtualFrame: 90, name: 'notifications-brand'},
  {scene: 'notifications', virtualFrame: 160, name: 'notification-alert'},
  {scene: 'notifications', virtualFrame: 205, name: 'notification-dismiss'},
  {scene: 'notifications', virtualFrame: 220, name: 'notification-dismiss-complete'},
  {scene: 'notifications', virtualFrame: 250, name: 'notification-stack'},
  {scene: 'notifications', virtualFrame: VISUAL_CUES.focus - 6, name: 'notification-pointer'},
  {scene: 'notifications', virtualFrame: VISUAL_CUES.focus, name: 'notification-click'},
  {scene: 'notifications', virtualFrame: VISUAL_CUES.focus + 15, name: 'notification-focused'},
  {scene: 'notifications', virtualFrame: 210, name: 'focus-label-visible'},
  {scene: 'notifications', virtualFrame: 248, name: 'focus-label-fading'},
  {scene: 'notifications', virtualFrame: 285, name: 'focus-label-gone'},
  {scene: 'notifications', virtualFrame: 280, name: 'notification-platforms'},
  {scene: 'finale', virtualFrame: 80, name: 'final-url'},
  {scene: 'dependencies', virtualFrame: 12, name: 'dependencies-context7-retained'},
  {scene: 'dependencies', virtualFrame: 45, name: 'dependencies-lines-batch1'},
  {scene: 'dependencies', virtualFrame: 92, name: 'dependencies-marketing-branch'},
  {scene: 'dependencies', virtualFrame: 150, name: 'dependencies-lines-batch2'},
  {scene: 'dependencies', virtualFrame: 178, name: 'dependencies-connected'},
  {scene: 'dependencies', virtualFrame: 188, name: 'dependencies-shared-playwright'},
  {scene: 'dependencies', virtualFrame: 230, name: 'dependencies-complete'},
  {scene: 'save', virtualFrame: 22, name: 'save-graph-to-files'},
  {scene: 'save', virtualFrame: 85, name: 'save-generated-snippets'},
  {scene: 'save', virtualFrame: 140, name: 'save-two-files'},
  {scene: 'save', virtualFrame: 105, name: 'save-readable-excerpts'},
  {scene: 'save', virtualFrame: 149, name: 'save-handoff'},
  {scene: 'export', virtualFrame: 0, name: 'export-handoff'},
  {scene: 'export', virtualFrame: 60, name: 'export-files-on-computer'},
  {scene: 'export', virtualFrame: 104, name: 'export-pins-reveal'},
  {scene: 'export', virtualFrame: 119, name: 'export-end'},
  {scene: 'restore', virtualFrame: 0, name: 'restore-start'},
  {scene: 'export', virtualFrame: 42, name: 'export-command'},
  {scene: 'export', virtualFrame: 70, name: 'export-result'},
  {scene: 'export', virtualFrame: 108, name: 'export-two-files'},
  {scene: 'restore', virtualFrame: 25, name: 'restore-source-pins'},
  {scene: 'restore', virtualFrame: 34, name: 'transfer-start'},
  {scene: 'restore', virtualFrame: 60, name: 'transfer-middle'},
  {scene: 'restore', virtualFrame: 99, name: 'transfer-end'},
  {scene: 'restore', virtualFrame: 120, name: 'restore-files-landed'},
  {scene: 'restore', virtualFrame: 113, name: 'restore-command'},
  {scene: 'restore', virtualFrame: 147, name: 'restore-local-run'},
  {scene: 'restore', virtualFrame: 255, name: 'restore-matching-versions'},
  {scene: 'restore', virtualFrame: 285, name: 'restore-before-quick-exit'},
  {scene: 'restore', virtualFrame: 294, name: 'restore-quick-exit'},
  {scene: 'discover', virtualFrame: 312, name: 'hero-command-typing'},
  {scene: 'export', virtualFrame: 20, name: 'export-command-typing'},
  {scene: 'restore', virtualFrame: 118, name: 'restore-command-typing'},
];
const selected = process.argv.slice(2);
const requested = selected.length ? cues.filter(cue => selected.includes(cue.name)) : cues;
if (selected.some(name => !cues.some(cue => cue.name === name))) throw new Error('Unknown visual QA cue');
const receipt: unknown[] = [];
for (const cue of requested) {
  const timing = sceneTiming(schedule, cue.scene);
  const frame = Math.min(eventFrame(timing, cue.virtualFrame), timing.from + timing.duration - 1);
  const output = join(directory, `${cue.name}.png`);
  execFileSync(join(ROOT, 'node_modules', '.bin', 'remotion'), [
    'still', 'src/index.ts', 'UapProductFilm', output, `--frame=${frame}`,
    '--props=out/render-props.json', '--scale=0.5',
  ], {cwd: ROOT, stdio: 'inherit'});
  receipt.push({...cue, frame, seconds: frame / 30, output});
}
writeFileSync(join(directory, 'cue-frames.json'), JSON.stringify(receipt, null, 2) + '\n');
console.log(`Rendered ${requested.length} frame-mapped visual QA cues.`);
