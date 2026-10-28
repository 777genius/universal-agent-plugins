import {createHash} from 'node:crypto';
import {existsSync, readFileSync} from 'node:fs';
import {execFileSync} from 'node:child_process';
import {resolve, join} from 'node:path';
import {assertManifest, normalizeManifest, EMPTY_AUDIO, type AudioManifest} from '../src/timing.ts';

export const ROOT = resolve(import.meta.dirname, '..');
export const PUBLIC = join(ROOT, 'public');
export const OUTPUT = join(ROOT, 'out');

export function readManifest(required = false): AudioManifest {
  const path = join(PUBLIC, 'audio', 'voice-manifest.json');
  if (!existsSync(path)) {
    if (required) throw new Error('Missing actual voice-manifest.json.');
    return EMPTY_AUDIO;
  }
  const value: unknown = JSON.parse(readFileSync(path, 'utf8'));
  assertManifest(value);
  return normalizeManifest(value);
}

export function localPath(file: string): string {
  if (!/^[\w./-]+$/.test(file) || file.includes('..')) throw new Error('Only local public paths are allowed.');
  return join(PUBLIC, file);
}

export function hash(path: string): string {
  return createHash('sha256').update(readFileSync(path)).digest('hex');
}

export function mediaBinary(name: 'ffmpeg' | 'ffprobe'): string {
  const override = process.env[name === 'ffmpeg' ? 'FILM_FFMPEG_BINARY' : 'FILM_FFPROBE_BINARY'];
  if (override) return override;
  const directories = [
    '@remotion/compositor-linux-x64-gnu', '@remotion/compositor-linux-arm64-gnu',
    '@remotion/compositor-darwin-arm64', '@remotion/compositor-darwin-x64',
  ];
  for (const directory of directories) {
    const path = join(ROOT, 'node_modules', directory, name);
    if (existsSync(path)) return path;
  }
  return name;
}

export function measuredDuration(path: string): number {
  const response = execFileSync(mediaBinary('ffprobe'), ['-v', 'error', '-show_entries',
    'format=duration', '-of', 'default=noprint_wrappers=1:nokey=1', path], {encoding: 'utf8'});
  const duration = Number(response.trim());
  if (!Number.isFinite(duration) || duration <= 0) throw new Error(`Invalid measured audio: ${path}`);
  return duration;
}
