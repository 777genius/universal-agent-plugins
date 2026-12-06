import assert from 'node:assert/strict';
import {existsSync, readFileSync} from 'node:fs';
import {join, resolve} from 'node:path';
import {CLIENTS, FIXTURE, FPS, NARRATION, REQUIRED_ASSETS} from '../src/data.ts';
import {assertCompleteVoice, assertManifest, assertSchedule, createSchedule, eventFrame, normalizeManifest, sceneTiming, totalFrames, type AudioManifest} from '../src/timing.ts';
import {localPath, measuredDuration, PUBLIC, readManifest, ROOT} from './files.ts';
import {screenTransitionMotion} from '../src/screen-motion.ts';

const final = process.argv.includes('--final');
const propsArgument = process.argv.find((argument) => argument.startsWith('--props='));
const manifest: unknown = propsArgument
  ? (JSON.parse(readFileSync(resolve(ROOT, propsArgument.slice('--props='.length)), 'utf8')) as {audio: unknown}).audio
  : readManifest(final);
assertManifest(manifest);
const schedule = createSchedule(manifest);
assertSchedule(schedule);

// Independent edit contract: original scenes surround the new dependencies/transfer sequence.
assert.deepEqual(schedule.map(scene => scene.id), [
  'ecosystem', 'discover', 'command', 'choose', 'plan', 'progress',
  'dependencies', 'save', 'export', 'restore', 'projectRestore', 'manage', 'skills', 'creators', 'notifications', 'finale',
]);
assert.equal(totalFrames(createSchedule()), 2760, 'The v33 timeline keeps the command interstitial to 5.5 seconds.');
assert.equal(sceneTiming(createSchedule(), 'progress').duration, 87);
assert.equal(sceneTiming(schedule, 'manage').duration, 165, 'The command interstitial must remain exactly 5.5 seconds.');
assert.equal(sceneTiming(schedule, 'manage').from, sceneTiming(schedule, 'projectRestore').from + sceneTiming(schedule, 'projectRestore').duration);
assert.equal(sceneTiming(createSchedule(), 'dependencies').voiceOffset, 15);
assert.equal(sceneTiming(schedule, 'notifications').baseDuration, 390);
assert.ok(sceneTiming(schedule, 'finale').duration >= 90);
const skills = sceneTiming(schedule, 'skills');
assert.ok(skills.from + skills.duration - eventFrame(skills, 250) >= 45,
  'Keep the completed skill command visible for at least 1.5 seconds.');

// Stars stay fixed across internal UI states and travel during an actual screen change.
for (const id of ['command', 'choose', 'plan', 'progress', 'export'] as const) {
  const boundary = sceneTiming(schedule, id).from;
  assert.deepEqual(screenTransitionMotion(boundary - 1, schedule), screenTransitionMotion(boundary + 1, schedule),
    `Stars must stay still during the ${id} state change.`);
}
const discoveryBoundary = sceneTiming(schedule, 'discover').from;
assert.ok(screenTransitionMotion(discoveryBoundary + 1, schedule).travel >
  screenTransitionMotion(discoveryBoundary - 1, schedule).travel, 'Stars must move on screen changes.');

// A long real clip extends its scene without truncating voice or overlapping the next.
const longVoice: AudioManifest = {clips: [{scene: 'restore', file: 'audio/test.wav', durationSeconds: 17.5}]};
const expanded = createSchedule(longVoice);
assertSchedule(expanded);
const restore = sceneTiming(expanded, 'restore');
assert.ok(restore.duration >= 17.5 * FPS + restore.voiceOffset);
assert.equal(sceneTiming(expanded, 'projectRestore').from, restore.from + restore.duration);
assert.equal(sceneTiming(expanded, 'manage').from, sceneTiming(expanded, 'projectRestore').from + sceneTiming(expanded, 'projectRestore').duration);
assert.ok(totalFrames(expanded) > 2760);

// The approved nine-clip input cannot shift creators/notifications/finale into inserted scenes.
const legacy: AudioManifest = {clips: [7, 8, 9].map(scene => ({scene, file: 'audio/test.wav', durationSeconds: 1}))};
assert.deepEqual(normalizeManifest(legacy).clips.map(clip => clip.scene), ['creators', 'notifications', 'finale']);
assert.equal(sceneTiming(createSchedule(legacy), 'dependencies').voice, undefined);
assert.throws(() => assertCompleteVoice(legacy), /sixteen/);
assert.throws(() => assertManifest({clips: [...legacy.clips, {scene: 'creators', file: 'audio/test.wav', durationSeconds: 1}]}), /Duplicate/);
assert.throws(() => assertManifest({clips: [{scene: 10, file: 'audio/test.wav', durationSeconds: 1}]}), /legacy/);
assertManifest({clips: [{scene: 'command', file: 'audio/test.wav', durationSeconds: 1, offsetFrames: -27}]});
assertManifest({clips: [{scene: 'choose', file: 'audio/test.wav', durationSeconds: 1, offsetFrames: -36}]});
assert.throws(() => assertManifest({clips: [{scene: 'restore', file: 'audio/test.wav', durationSeconds: 1, offsetFrames: -27}]}), /offset/);

// The command voice prelaps its scene but never overlaps preceding narration.
const catalog = sceneTiming(schedule, 'discover');
const command = sceneTiming(schedule, 'command');
assert.equal(sceneTiming(createSchedule(), 'command').voiceOffset, -12);
if (catalog.voice && command.voice) {
  const catalogVoiceEnd = catalog.from + catalog.voiceOffset + Math.ceil(catalog.voice.durationSeconds * FPS);
  assert.ok(command.from + command.voiceOffset >= catalogVoiceEnd, 'Command narration overlaps catalog narration.');
}
const choose = sceneTiming(schedule, 'choose');
assert.equal(choose.voiceOffset, -36);
assert.equal(sceneTiming(createSchedule(), 'choose').duration, 105);
assert.equal(sceneTiming(createSchedule(), 'plan').duration, 72);
assert.equal(sceneTiming(createSchedule(), 'projectRestore').duration, 210);
assert.equal(NARRATION.plan, 'Review the plan.');
const plan = sceneTiming(schedule, 'plan');
assert.ok(Math.abs(eventFrame(plan, 188) - plan.from - Math.round(1.5 * FPS)) <= 1);
if (plan.voice) assert.ok(plan.voiceOffset + Math.ceil(plan.voice.durationSeconds * FPS) <= eventFrame(plan, 188) - plan.from, 'Finish Review the plan before confirmation.');
assert.ok(choose.from + choose.voiceOffset >= eventFrame(command, 126), 'Detection narration starts before its panel appears.');

// Preserve actual support boundaries and the selected three-client fixture.
assert.deepEqual(CLIENTS.map((client) => client.id), ['codex', 'claude', 'gemini']);
assert.ok(!FIXTURE.notificationsPlatform.macos.some((name: string) => name === 'Gemini'));
assert.deepEqual(FIXTURE.soundAndFocus, ['Claude', 'Codex']);
for (const client of CLIENTS) {
  for (const line of [...client.delivery, ...client.next])
    assert.ok(line.length <= 25, `${client.id} exceeds the 34px card text budget: ${line}`);
}

for (const file of REQUIRED_ASSETS)
  assert.ok(existsSync(join(PUBLIC, 'assets', file)), `Missing authentic asset: ${file}`);

if (final) assertCompleteVoice(manifest);
for (const clip of manifest.clips) {
  const path = localPath(clip.file);
  assert.ok(existsSync(path), `Missing voice: ${clip.file}`);
  if (final) {
    const actual = measuredDuration(path);
    assert.ok(Math.abs(actual - clip.durationSeconds) <= 1 / FPS,
      `${clip.file}: manifest ${clip.durationSeconds}s does not match measured ${actual}s.`);
  }
}
for (const file of [manifest.music, manifest.sfx?.notification, manifest.sfx?.click, manifest.sfx?.confirm]) {
  if (file) assert.ok(existsSync(localPath(file)), `Missing sound: ${file}`);
}
if (manifest.music && final)
  // ffprobe rounds seconds to six decimals; allow at most one 48kHz sample.
  assert.ok(measuredDuration(localPath(manifest.music)) + 1 / 48000 >= totalFrames(schedule) / FPS,
    'Music ends before the film. Regenerate after freezing the measured timeline.');

process.stdout.write(`Validated ${schedule.length} scenes, ${totalFrames(schedule)} frames, ${manifest.clips.length}/${schedule.length} voice clips.\n`);
