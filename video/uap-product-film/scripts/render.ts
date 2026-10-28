import {existsSync, readFileSync} from 'node:fs';
import {execFileSync} from 'node:child_process';
import {join} from 'node:path';
import {assertCompleteVoice, assertManifest, assertSchedule, createSchedule, eventFrame, sceneTiming} from '../src/timing.ts';
import {OUTPUT, ROOT, readManifest} from './files.ts';

const mode = process.argv[2] ?? 'final';
const propsPath = join(OUTPUT, 'render-props.json');
const props = existsSync(propsPath)
  ? JSON.parse(readFileSync(propsPath, 'utf8')) as {audio: unknown; requireVoice: boolean}
  : {audio: readManifest(), requireVoice: false};
assertManifest(props.audio);
const schedule = createSchedule(props.audio);
assertSchedule(schedule);
const cli = join(ROOT, 'node_modules', '.bin', 'remotion');

if (mode === 'final') {
  if (!existsSync(propsPath) || !props.requireVoice)
    throw new Error('Final export requires npm run freeze with actual voice clips.');
  assertCompleteVoice(props.audio);
  execFileSync(process.execPath, ['--experimental-strip-types', join(ROOT, 'scripts', 'validate.ts'), '--final', `--props=${propsPath}`],
    {stdio: 'inherit', cwd: ROOT});
  execFileSync(cli, ['render', 'src/index.ts', 'UapProductFilm', 'out/render-master.mp4',
    '--props=out/render-props.json', '--codec=h264', '--pixel-format=yuv420p', '--audio-codec=aac', '--crf=17', '--concurrency=8'],
    {stdio: 'inherit', cwd: ROOT});
  execFileSync(process.execPath,['--experimental-strip-types',join(ROOT,'scripts','master.ts')],
    {stdio:'inherit',cwd:ROOT});
} else if (mode === 'poster') {
  const frame = eventFrame(sceneTiming(schedule, 'command'), 68);
  const args = ['still', 'src/index.ts', 'UapProductFilm', 'out/poster.png', `--frame=${frame}`];
  if (existsSync(propsPath)) args.push('--props=out/render-props.json');
  execFileSync(cli, args, {stdio: 'inherit', cwd: ROOT});
} else {
  throw new Error('Choose final or poster. Use npm run preview for a development proxy.');
}
