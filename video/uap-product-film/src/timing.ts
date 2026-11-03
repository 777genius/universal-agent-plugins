import {FPS, LEGACY_SCENE_IDS, SCENE_IDS, type SceneId} from './data.ts';

export type VoiceClip = {
  // Numeric identities are accepted only for the original approved nine-scene manifest.
  scene: SceneId | number;
  file: string;
  durationSeconds: number;
  offsetFrames?: number;
  sceneDurationFrames?: number;
};
export type AudioManifest = {
  clips: VoiceClip[];
  music?: string;
  sfx?: {notification?: string; click?: string; confirm?: string};
};
export type SceneTiming = {
  id: SceneId;
  name: string;
  from: number;
  duration: number;
  baseDuration: number;
  voiceOffset: number;
  voice?: VoiceClip;
};

// Motion cues retain their original virtual coordinates while measured speech sets edit length.
export const SCENE_DEFINITIONS = [
  {id: 'ecosystem', name: 'Ecosystem', baseDuration: 180, seconds: 5.5, voiceOffset: 6},
  {id: 'discover', name: 'Discover', baseDuration: 360, seconds: 4.6, voiceOffset: 6},
  {id: 'command', name: 'One command', baseDuration: 180, seconds: 5, voiceOffset: -12},
  {id: 'choose', name: 'Choose targets', baseDuration: 210, seconds: 3.5, voiceOffset: -36},
  {id: 'plan', name: 'Install plan', baseDuration: 300, seconds: 2.4, voiceOffset: 6},
  {id: 'progress', name: 'Individual results', baseDuration: 300, seconds: 2.9, voiceOffset: -12},
  {id: 'dependencies', name: 'Automatic dependencies', baseDuration: 240, seconds: 6.2, voiceOffset: 15},
  {id: 'save', name: 'Saved automatically', baseDuration: 150, seconds: 4.6, voiceOffset: 6},
  {id: 'export', name: 'Export two files', baseDuration: 120, seconds: 4, voiceOffset: 6},
  {id: 'restore', name: 'Restore the same versions', baseDuration: 300, seconds: 8, voiceOffset: 6},
  {id: 'projectRestore', name: 'Project-specific versions across teammates', baseDuration: 210, seconds: 7, voiceOffset: 6},
  {id: 'manage', name: 'Update and remove plugins', baseDuration: 165, seconds: 5.5, voiceOffset: 21},
  {id: 'skills', name: 'Install skills', baseDuration: 300, seconds: 9.5, voiceOffset: 6},
  {id: 'creators', name: 'Build plugins and integrate UAP', baseDuration: 540, seconds: 9, voiceOffset: 6},
  {id: 'notifications', name: 'Agent Notifications', baseDuration: 390, seconds: 9.5, voiceOffset: 6},
  {id: 'finale', name: 'Find your next plugin', baseDuration: 150, seconds: 4.8, voiceOffset: 0},
] as const satisfies readonly {id: SceneId; name: string; baseDuration: number; seconds: number; voiceOffset: number}[];
export const VISUAL_CUES = {planConfirm: 188, notification: 144, focus: 175} as const;
export const EMPTY_AUDIO: AudioManifest = {clips: []};

export function sceneId(value: SceneId | number): SceneId {
  if (typeof value === 'number') {
    const id = Number.isInteger(value) ? LEGACY_SCENE_IDS[value - 1] : undefined;
    if (id) return id;
  } else if (SCENE_IDS.includes(value)) return value;
  throw new Error('Voice scene must be a semantic ID or an original legacy scene number 1..9.');
}

export function normalizeManifest(manifest: AudioManifest): AudioManifest {
  assertManifest(manifest);
  return {...manifest, clips: manifest.clips.map(clip => ({...clip, scene: sceneId(clip.scene)}))};
}

export function createSchedule(manifest: AudioManifest = EMPTY_AUDIO): SceneTiming[] {
  const normalized = normalizeManifest(manifest);
  let from = 0;
  return SCENE_DEFINITIONS.map(definition => {
    const voice = normalized.clips.find(clip => clip.scene === definition.id);
    const voiceOffset = voice?.offsetFrames ?? definition.voiceOffset;
    const measuredFrames = voice ? Math.ceil(voice.durationSeconds * FPS) : 0;
    // Extend only when speech requires it; never speed up voice or add sentence gaps.
    const automaticDuration = Math.max(Math.round(definition.seconds * FPS), voiceOffset + measuredFrames + 6);
    const duration = voice?.sceneDurationFrames ?? automaticDuration;
    const timing: SceneTiming = {id: definition.id, name: definition.name, from,
      duration, baseDuration: definition.baseDuration, voiceOffset, ...(voice ? {voice} : {})};
    from += duration;
    return timing;
  });
}

export function sceneTiming(schedule: readonly SceneTiming[], id: SceneId): SceneTiming {
  const timing = schedule.find(scene => scene.id === id);
  if (!timing) throw new Error(`Missing scene ${id}.`);
  return timing;
}
export function totalFrames(schedule: readonly SceneTiming[]): number {
  const last = schedule.at(-1);
  return last ? last.from + last.duration : 0;
}
export function visualFrame(localFrame: number, timing: SceneTiming): number {
  return localFrame * timing.baseDuration / timing.duration;
}
export function eventFrame(timing: SceneTiming, baseFrame: number): number {
  return timing.from + Math.ceil(baseFrame * timing.duration / timing.baseDuration);
}

export function assertSchedule(schedule: readonly SceneTiming[]): void {
  if (schedule.length !== SCENE_IDS.length) throw new Error('The film requires all sixteen scenes.');
  let expected = 0;
  let previousVoiceEnd = 0;
  for (const [index, scene] of schedule.entries()) {
    const definition = SCENE_DEFINITIONS[index]!;
    if (scene.id !== definition.id) throw new Error(`Unexpected scene identity at position ${index + 1}.`);
    if (scene.from !== expected) throw new Error(`Scene ${scene.id} has a gap or overlap.`);
    if (!Number.isInteger(scene.duration) || scene.duration < Math.round(definition.seconds * FPS))
      throw new Error(`Scene ${scene.id} violates its planned hold budget.`);
    if (scene.voice) {
      const start = scene.from + scene.voiceOffset;
      const end = start + Math.ceil(scene.voice.durationSeconds * FPS);
      if (end > scene.from + scene.duration) throw new Error(`Scene ${scene.id} truncates voice.`);
      if (start < previousVoiceEnd) throw new Error(`Scene ${scene.id} overlaps previous narration.`);
      previousVoiceEnd = end;
    }
    expected += scene.duration;
  }
  if (sceneTiming(schedule, 'finale').duration < 90) throw new Error('CTA requires 90 static frames.');
}

export function assertCompleteVoice(manifest: AudioManifest): void {
  const normalized = normalizeManifest(manifest);
  if (normalized.clips.length !== SCENE_IDS.length || SCENE_IDS.some(id => !normalized.clips.some(clip => clip.scene === id)))
    throw new Error('Final rendering requires all sixteen actual voice clips.');
}

export function assertManifest(value: unknown): asserts value is AudioManifest {
  if (!value || typeof value !== 'object' || !('clips' in value) || !Array.isArray(value.clips))
    throw new Error('Audio manifest must contain a clips array.');
  const used = new Set<SceneId>();
  for (const clip of value.clips as unknown[]) {
    if (!clip || typeof clip !== 'object') throw new Error('Invalid voice clip.');
    const c = clip as Partial<VoiceClip>;
    if (typeof c.scene !== 'string' && typeof c.scene !== 'number') throw new Error('Missing voice scene identity.');
    const id = sceneId(c.scene as SceneId | number);
    if (used.has(id)) throw new Error(`Duplicate voice scene ${id}.`);
    used.add(id);
    if (typeof c.file !== 'string' || !/^audio\/[\w./-]+\.(mp3|wav)$/.test(c.file) || c.file.includes('..'))
      throw new Error('Voice files must be local public/audio paths.');
    if (typeof c.durationSeconds !== 'number' || !Number.isFinite(c.durationSeconds) || c.durationSeconds <= 0)
      throw new Error('Voice duration must be measured and positive.');
    // Approved prelaps: command during catalog morph, detection as its panel appears,
    // and dependencies after progress speech ends. assertSchedule forbids speech overlap.
    if (c.offsetFrames !== undefined && (!Number.isInteger(c.offsetFrames) ||
      (c.offsetFrames < 0 && !((id === 'command' && (c.offsetFrames === -27 || c.offsetFrames === -12)) || (id === 'choose' && c.offsetFrames === -36) || (id === 'dependencies' && c.offsetFrames === -3) || (id === 'progress' && c.offsetFrames === -12)))))
      throw new Error('Voice offset must be nonnegative, except command (-27), choose (-36) and dependencies (-3) prelaps.');
    if (c.sceneDurationFrames !== undefined && (!Number.isInteger(c.sceneDurationFrames) || c.sceneDurationFrames < 1))
      throw new Error('Frozen scene duration must be a positive frame count.');
  }
  const manifest = value as Partial<AudioManifest>;
  const sounds = [manifest.music];
  if (manifest.sfx !== undefined) {
    if (!manifest.sfx || typeof manifest.sfx !== 'object') throw new Error('Invalid sound-effect manifest.');
    sounds.push(manifest.sfx.notification, manifest.sfx.click, manifest.sfx.confirm);
  }
  for (const file of sounds) {
    if (file !== undefined && (typeof file !== 'string' || !/^audio\/[\w./-]+\.(mp3|wav)$/.test(file) || file.includes('..')))
      throw new Error('Music and effects must be local public/audio paths.');
  }
}
