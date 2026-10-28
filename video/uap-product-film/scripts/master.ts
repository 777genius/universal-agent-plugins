import {execFileSync,spawnSync} from 'node:child_process';
import {writeFileSync,readFileSync} from 'node:fs';
import {join} from 'node:path';
import {mediaBinary, OUTPUT, hash} from './files.ts';
type Loudness = {input_i:string; input_tp:string; input_lra:string; input_thresh:string; target_offset:string};
const source=join(OUTPUT,'render-master.mp4');
const output=join(OUTPUT,'uap-product-film.mp4');
const ffmpeg=mediaBinary('ffmpeg');
const timeline=JSON.parse(readFileSync(join(OUTPUT,'timeline.json'),'utf8')) as {fps:number;durationInFrames:number};
const seconds=timeline.durationInFrames/timeline.fps;
function measure(file:string):Loudness {
 const result=spawnSync(ffmpeg,['-hide_banner','-i',file,'-vn','-af',
  'loudnorm=I=-16:TP=-1.5:LRA=9:print_format=json','-c:a','pcm_s16le','-f','null','-'],{encoding:'utf8'});
 if(result.status!==0) throw new Error(result.stderr);
 const json=result.stderr.match(/\{\s*"input_i"[\s\S]*?\}/)?.[0];
 if(!json) throw new Error('No measured loudness report');
 return JSON.parse(json) as Loudness;
}
const before=measure(source);
// TP ceiling is set below the -1.5 dBTP delivery target: AAC re-encode overshoots true peak by up to ~0.5 dB.
const filter='loudnorm=I=-16:TP=-2.2:LRA=9:linear=true'+
 `:measured_I=${before.input_i}:measured_TP=${before.input_tp}:measured_LRA=${before.input_lra}`+
 `:measured_thresh=${before.input_thresh}:offset=${before.target_offset}`;
execFileSync(ffmpeg,['-v','error','-y','-i',source,'-map','0:v:0','-map','0:a:0',
 '-c:v','copy','-af',filter,'-ar','48000','-ac','2','-c:a','aac','-b:a','192k',
 '-t',String(seconds),'-movflags','+faststart',output],{stdio:'inherit'});
const after=measure(output);
if(Math.abs(Number(after.input_i)+16)>.6 || Number(after.input_tp)>-1)
 throw new Error(`Master is outside loudness/peak budget: ${JSON.stringify(after)}`);
writeFileSync(join(OUTPUT,'audio-mastering-receipt.json'),JSON.stringify({targetLUFS:-16,
 truePeakTargetDBTP:-1.5,sourceSha256:hash(source),outputSha256:hash(output),before,after},null,2)+'\n');
console.log(`Mastered ${after.input_i} LUFS, ${after.input_tp} dBTP; video stream retained.`);
