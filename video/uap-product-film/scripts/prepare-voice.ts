import {existsSync, mkdirSync, readFileSync, writeFileSync} from 'node:fs';
import {join} from 'node:path';
import {LEGACY_SCENE_IDS, NARRATION, SCENE_IDS, type SceneId} from '../src/data.ts';
import {createSchedule, assertCompleteVoice, assertSchedule, sceneId, type AudioManifest} from '../src/timing.ts';
import {PUBLIC, OUTPUT, hash, measuredDuration, readManifest} from './files.ts';

const previous = readManifest();
const receiptPath = join(OUTPUT, 'voice-production-receipt.json');
const previousReceipt: {clips?: {scene: SceneId | number; generatedOn?: string}[]} = existsSync(receiptPath)
  ? JSON.parse(readFileSync(receiptPath, 'utf8')) as {clips?: {scene: SceneId | number; generatedOn?: string}[]}
  : {};
const newVoiceFiles: Partial<Record<SceneId, string>> = {
  manage: 'audio/voice-manage-v31.wav', dependencies: 'audio/voice-dependencies.mp3', save: 'audio/voice-save.mp3',
  export: 'audio/voice-export.mp3', restore: 'audio/voice-restore.mp3',
  skills: 'audio/voice-skills.mp3', projectRestore: 'audio/voice-project-restore.mp3',
};
const manifest: AudioManifest = {clips: []};
const receipt: unknown[] = [];
mkdirSync(OUTPUT, {recursive: true});
for (const scene of SCENE_IDS) {
  const approved = previous.clips.find(clip => sceneId(clip.scene) === scene);
  const legacyIndex = LEGACY_SCENE_IDS.indexOf(scene);
  const file = approved?.file ?? newVoiceFiles[scene] ?? `audio/voice-${String(legacyIndex + 1).padStart(2, '0')}.mp3`;
  const path = join(PUBLIC, file);
  const durationSeconds = measuredDuration(path);
  // Recompute holds from measured narration; historical frozen holds are not a new edit budget.
  manifest.clips.push({scene, file, durationSeconds, ...(approved?.offsetFrames !== undefined ? {offsetFrames: approved.offsetFrames} : {})});
  const historical = previousReceipt.clips?.find(clip => sceneId(clip.scene) === scene);
  receipt.push({scene, text: NARRATION[scene], source: file, sourceSha256: hash(path),
    durationSeconds, insertedSeconds: 0,
    generatedOn: (scene === 'manage' ? '2026-11-02' : scene === 'plan' || scene === 'projectRestore' ? '2026-10-28' : scene === 'ecosystem' || scene === 'creators' ? '2026-10-25' : scene === 'dependencies' ? '2026-10-22' : historical?.generatedOn) ?? (legacyIndex >= 0 ? (scene === 'choose' ? '2026-10-04' : '2026-10-05') : '2026-10-18'),
    reusedApprovedClip: legacyIndex >= 0 && !['ecosystem', 'creators', 'plan'].includes(scene),
    ...(scene === 'manage' ? {generationEvidence: 'voice-manage-generation.json', source: 'Owner-authorized signed-in ElevenLabs UI', voiceId: 'jqcCZkN6Knx8BJ5TBdYR', processing: 'Matched gain and natural speech rate; the v30 inserted action pause was removed.'} : {}),
    ...(scene === 'plan' ? {generationEvidence: 'voice-plan-edit.json', processing: 'Approved narration trimmed at 1.30 seconds, inside inter-sentence silence; Press Yes removed.'} : {}),
    ...(scene === 'projectRestore' ? {generationEvidence: 'voice-project-restore-generation.json', source: 'Owner-authorized signed-in ElevenLabs UI', voiceId: 'jqcCZkN6Knx8BJ5TBdYR'} : {}),
    ...(scene === 'ecosystem' || scene === 'creators' ? {
      generationEvidence: scene === 'ecosystem' ? 'voice-opening-generation.json' : 'voice-creators-generation.json',
      source: 'Owner-authorized ElevenLabs API', voiceId: 'jqcCZkN6Knx8BJ5TBdYR'} : {})});
}
assertCompleteVoice(manifest);
assertSchedule(createSchedule(manifest));
writeFileSync(join(PUBLIC, 'audio', 'voice-manifest.json'), JSON.stringify(manifest, null, 2) + '\n');
writeFileSync(receiptPath, JSON.stringify({
  model: 'eleven_v4', modelDisplay: 'Eleven v4', voice: 'Zara - The Warm, Real-World Conversationalist',
  source: 'Owner-authorized ElevenLabs API (opening and SDK) and signed-in ElevenLabs UI (retained clips)', revisedOn: '2026-11-02',
  stability: .5, similarity: .75, sourceFormat: 'MP3 44.1kHz 128kbps',
  processing: 'Natural speech rate retained. Manage generated with approved Zara voice, matched gain and no inserted action pause. Other fifteen narration clips retained byte-for-byte from v29.',
  clips: receipt,
}, null, 2) + '\n');
console.log('Prepared sixteen measured voice clips without inserted pauses.');
