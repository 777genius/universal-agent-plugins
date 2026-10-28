import {mkdirSync, writeFileSync} from 'node:fs';
import {join} from 'node:path';
import {FPS} from '../src/data.ts';
import {createSchedule, totalFrames} from '../src/timing.ts';
import {OUTPUT, PUBLIC, readManifest} from './files.ts';

const SAMPLE_RATE = 48000;
const TAU = Math.PI * 2;
const schedule = createSchedule(readManifest());
const duration = totalFrames(schedule) / FPS;
const audioDir = join(PUBLIC, 'audio');
mkdirSync(audioDir, {recursive: true});
mkdirSync(OUTPUT, {recursive: true});

type StereoSample = readonly [number, number];
type Synth = (time: number) => StereoSample;

function writeWav(filename: string, seconds: number, synth: Synth) {
  const frames = Math.ceil(seconds * SAMPLE_RATE);
  const dataBytes = frames * 4;
  const output = Buffer.alloc(44 + dataBytes);
  output.write('RIFF', 0);
  output.writeUInt32LE(36 + dataBytes, 4);
  output.write('WAVE', 8);
  output.write('fmt ', 12);
  output.writeUInt32LE(16, 16);
  output.writeUInt16LE(1, 20);
  output.writeUInt16LE(2, 22);
  output.writeUInt32LE(SAMPLE_RATE, 24);
  output.writeUInt32LE(SAMPLE_RATE * 4, 28);
  output.writeUInt16LE(4, 32);
  output.writeUInt16LE(16, 34);
  output.write('data', 36);
  output.writeUInt32LE(dataBytes, 40);
  for (let frame = 0; frame < frames; frame++) {
    const sample = synth(frame / SAMPLE_RATE);
    for (let channel = 0; channel < 2; channel++) {
      const value = Math.max(-.97, Math.min(.97, sample[channel] ?? 0));
      output.writeInt16LE(Math.round(value * 32767), 44 + frame * 4 + channel * 2);
    }
  }
  writeFileSync(join(audioDir, filename), output);
}

const midi = (note: number) => 440 * 2 ** ((note - 69) / 12);
const sine = (time: number, frequency: number) => Math.sin(TAU * time * frequency);
const transitionTimes = schedule.filter(scene => ['discover', 'dependencies', 'restore', 'creators'].includes(scene.id)).map(scene => scene.from / FPS);
const CHORDS = [
  [50, 57, 60, 64], [46, 53, 57, 60], [48, 55, 60, 64], [45, 52, 57, 60],
] as const;

// Original restrained electronic bed: low pad, slow harmony and sparse glass pulses.
// No downloaded music, imitation of a named artist, nondeterministic noise or network.
writeWav('music.wav', duration, (time) => {
  const cycle = 8;
  const chordIndex = Math.floor(time / cycle) % CHORDS.length;
  const current = CHORDS[chordIndex]!;
  const previous = CHORDS[(chordIndex + CHORDS.length - 1) % CHORDS.length]!;
  const blend = Math.min(1, (time % cycle) / 1.4);
  const envelope = Math.min(1, time / 2) * Math.min(1, (duration - time) / 3);
  const channels = [0, 1].map((channel) => {
    let pad = 0;
    for (let i = 0; i < current.length; i++) {
      const phase = time + channel * .0008 + i * .07;
      const tone = (note: number) => sine(phase, midi(note)) * .085
        + sine(phase, midi(note) * 2.002) * .018;
      pad += tone(previous[i]!) * (1 - blend) + tone(current[i]!) * blend;
    }
    const beat = time % .8;
    const step = Math.floor(time / .8);
    const note = current[step % current.length]! + 24;
    const pulse = Math.exp(-beat * 13) * Math.min(1, beat * 140)
      * (sine(time, midi(note)) * .041 + sine(time, midi(note) * 2) * .008);
    const air = sine(time, .075) * .012 * sine(time, 523.5 + channel * .7);
    // Soft stereo air sweeps mark chapter cuts; low impact resolves just after the cut.
    let editorial = 0;
    for (const cut of transitionTimes) {
      const d = time - cut;
      if (d > -.30 && d < .40) {
        const sweep = Math.exp(-Math.pow(d / .14, 2));
        const phase = time * (900 + channel * 110) + d * d * 2100;
        editorial += Math.sin(TAU * phase) * Math.sin(TAU * time * 137.3) * sweep * .035;
        if (d > 0) editorial += sine(d, 72 + 35 * Math.exp(-d * 25)) * Math.exp(-d * 16) * .055;
      }
    }
    return (pad + pulse + air + editorial) * envelope;
  });
  return [channels[0]!, channels[1]!];
});

writeWav('notification.wav', 1.2, (time) => {
  const note1 = Math.exp(-time * 5.7) * Math.min(1, time * 190) * sine(time, 783.99);
  const second = Math.max(0, time - .14);
  const note2 = Math.exp(-second * 5) * Math.min(1, second * 170) * sine(second, 1046.5);
  const value = (note1 * .20 + note2 * .17) * Math.min(1, (1.2 - time) * 12);
  return [value, value * .93];
});
writeWav('click.wav', .10, (time) => {
  const value = Math.exp(-time * 95) * Math.min(1, time * 1500)
    * (sine(time, 1700) + sine(time, 2430) * .35) * .14;
  return [value, value];
});
writeWav('confirm.wav', .55, (time) => {
  const value = Math.exp(-time * 9) * Math.min(1, time * 180)
    * (sine(time, 523.25) * .15 + sine(time, 659.25) * .1);
  return [value, value];
});
writeFileSync(join(OUTPUT, 'sound-manifest.json'), JSON.stringify({
  music: 'audio/music.wav',
  sfx: {notification: 'audio/notification.wav', click: 'audio/click.wav', confirm: 'audio/confirm.wav'},
  license: 'Original synthesized composition and effects created for this film. Owner may use, modify and distribute.',
  sampleRate: SAMPLE_RATE, channels: 2, durationSeconds: duration,
}, null, 2) + '\n');
process.stdout.write(`Created original 48kHz stereo music and three sparse effects for ${duration}s. Voice manifest was not modified.\n`);
