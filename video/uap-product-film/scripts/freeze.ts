import {existsSync, mkdirSync, readFileSync, readdirSync, writeFileSync} from 'node:fs';
import {execFileSync} from 'node:child_process';
import {join} from 'node:path';
import {FIXTURE, FPS, NARRATION, REQUIRED_ASSETS} from '../src/data.ts';
import {assertCompleteVoice, assertSchedule, createSchedule, sceneId, totalFrames, type AudioManifest} from '../src/timing.ts';
import {hash, localPath, mediaBinary, OUTPUT, PUBLIC, readManifest, ROOT} from './files.ts';

const final = !process.argv.includes('--visual-only');
let audio: AudioManifest = readManifest(final);
if (final) assertCompleteVoice(audio);
if (process.argv.includes('--with-sound')) {
  const sound = JSON.parse(readFileSync(join(OUTPUT, 'sound-manifest.json'), 'utf8')) as {
    music: string; sfx: NonNullable<AudioManifest['sfx']>;
  };
  audio = {...audio, music: sound.music, sfx: sound.sfx};
}
const schedule = createSchedule(audio);
assertSchedule(schedule);
mkdirSync(OUTPUT, {recursive: true});
writeFileSync(join(OUTPUT, 'render-props.json'), JSON.stringify({audio, requireVoice: final}, null, 2) + '\n');
writeFileSync(join(OUTPUT, 'timeline.json'), JSON.stringify({fps: FPS, durationInFrames: totalFrames(schedule),
  scenes: schedule}, null, 2) + '\n');

function timestamp(frame: number, separator: ',' | '.') {
  const millis = Math.round(frame * 1000 / FPS);
  return `${String(Math.floor(millis / 3600000)).padStart(2, '0')}:${String(Math.floor(millis / 60000) % 60).padStart(2, '0')}:${String(Math.floor(millis / 1000) % 60).padStart(2, '0')}${separator}${String(millis % 1000).padStart(3, '0')}`;
}

function captionLines(text: string): string {
  const words = text.split(' ');
  const lines: string[] = [];
  let line = '';
  for (const word of words) {
    if ((line + ' ' + word).trim().length > 60) {lines.push(line); line = word;}
    else line = (line + ' ' + word).trim();
  }
  if (line) lines.push(line);
  return lines.join('\n');
}

const srt: string[] = [];
const vtt: string[] = ['WEBVTT\n'];
for (const [index, scene] of schedule.entries()) {
  if (!scene.voice) continue;
  const start = scene.from + scene.voiceOffset;
  const end = start + Math.ceil(scene.voice.durationSeconds * FPS);
  const copy = captionLines(NARRATION[scene.id]);
  srt.push(`${index + 1}\n${timestamp(start, ',')} --> ${timestamp(end, ',')}\n${copy}\n`);
  vtt.push(`${timestamp(start, '.')} --> ${timestamp(end, '.')}\n${copy}\n`);
}
writeFileSync(join(OUTPUT, 'uap-product-film.srt'), srt.join('\n'));
writeFileSync(join(OUTPUT, 'uap-product-film.vtt'), vtt.join('\n'));

const files = [
  ...REQUIRED_ASSETS.map((file) => `assets/${file}`),
  ...audio.clips.map((clip) => clip.file),
  ...[audio.music, audio.sfx?.notification, audio.sfx?.click, audio.sfx?.confirm].filter((file): file is string => Boolean(file)),
];
function sourceFiles(directory: string): string[] {
  return readdirSync(join(ROOT, directory), {withFileTypes: true}).filter((entry) => !entry.name.startsWith('._')).flatMap((entry) => {
    const path = `${directory}/${entry.name}`;
    return entry.isDirectory() ? sourceFiles(path) : [path];
  });
}
const source = [...sourceFiles('src'), ...sourceFiles('scripts'), 'package.json', 'tsconfig.json', 'remotion.config.ts'];
if (existsSync(join(ROOT, 'package-lock.json'))) source.push('package-lock.json');
writeFileSync(join(OUTPUT, 'input-receipt.json'), JSON.stringify({
  fixture: FIXTURE, package: JSON.parse(readFileSync(join(ROOT, 'package.json'), 'utf8')),
  totalFrames: totalFrames(schedule),
  source: source.map((file) => ({file, sha256: hash(join(ROOT, file))})),
  inputs: files.map((file) => ({file, sha256: hash(join(PUBLIC, file))})),
}, null, 2) + '\n');

if (process.argv.includes('--stems')) {
  const stemDir = join(OUTPUT, 'stems');
  mkdirSync(stemDir, {recursive: true});
  for (const scene of schedule) {
    if (!scene.voice) continue;
    execFileSync(mediaBinary('ffmpeg'), ['-v', 'error', '-y', '-i', localPath(scene.voice.file),
      '-ar', '48000', '-ac', '2', '-c:a', 'pcm_s24le',
      join(stemDir, `voice-${scene.id}.wav`)], {stdio: 'inherit'});
  }
  // Full aligned narration stem for straightforward re-mixing.
  if (audio.clips.length) {
    const inputs = audio.clips.flatMap((clip) => ['-i', localPath(clip.file)]);
    const delays = audio.clips.map((clip, i) => {
      const scene = schedule.find((value) => value.id === sceneId(clip.scene))!;
      const millis = Math.round((scene.from + scene.voiceOffset) * 1000 / FPS);
      return `[${i}:a]aresample=48000,adelay=${millis}:all=1[a${i}]`;
    });
    const mix = `${audio.clips.map((_, i) => `[a${i}]`).join('')}amix=inputs=${audio.clips.length}:normalize=0,apad,atrim=duration=${totalFrames(schedule) / FPS}[voice]`;
    execFileSync(mediaBinary('ffmpeg'), ['-v', 'error', '-y', ...inputs,
      '-filter_complex', [...delays, mix].join(';'), '-map', '[voice]', '-ar', '48000', '-ac', '2',
      '-c:a', 'pcm_s24le', join(stemDir, 'narration.wav')], {stdio: 'inherit'});
  }
}
process.stdout.write(`Frozen ${totalFrames(schedule)} frames with ${audio.clips.length} measured clips; subtitles and input hashes saved.\n`);
