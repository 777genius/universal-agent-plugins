import assert from 'node:assert/strict';
import {execFileSync,spawnSync} from 'node:child_process';
import {readFileSync,writeFileSync,mkdirSync,statSync} from 'node:fs';
import {join} from 'node:path';
import {assertManifest,assertCompleteVoice,assertSchedule,createSchedule,totalFrames,eventFrame,sceneTiming,VISUAL_CUES,type AudioManifest} from '../src/timing.ts';
import {type SceneId} from '../src/data.ts';
import {mediaBinary,OUTPUT,ROOT,hash} from './files.ts';
type Stream = {codec_type:string;codec_name:string;width?:number;height?:number;pix_fmt?:string;
 r_frame_rate?:string;nb_frames?:string;channels?:number;sample_rate?:string};
const film=join(OUTPUT,'uap-product-film.mp4');
const props=JSON.parse(readFileSync(join(OUTPUT,'render-props.json'),'utf8')) as {audio:AudioManifest};
assertManifest(props.audio);
assertCompleteVoice(props.audio);
const schedule=createSchedule(props.audio);
assertSchedule(schedule);
const frames=totalFrames(schedule);
const probe=JSON.parse(execFileSync(mediaBinary('ffprobe'),['-v','error','-show_streams','-show_format','-of','json',film],
 {encoding:'utf8'})) as {streams:Stream[];format:{duration:string}};
const video=probe.streams.find(s=>s.codec_type==='video');
const audio=probe.streams.find(s=>s.codec_type==='audio');
assert.ok(video&&audio,'Both video and actual audio streams are required');
assert.equal(video.codec_name,'h264');assert.equal(video.pix_fmt,'yuv420p');
assert.equal(video.width,1920);assert.equal(video.height,1080);assert.equal(video.r_frame_rate,'30/1');
assert.equal(Number(video.nb_frames),frames);assert.equal(audio.codec_name,'aac');
assert.equal(audio.channels,2);assert.equal(audio.sample_rate,'48000');
assert.ok(Math.abs(Number(probe.format.duration)-frames/30)<1/30);
execFileSync(mediaBinary('ffmpeg'),['-v','error','-i',film,'-c:v','rawvideo','-c:a','pcm_s16le','-f','null','-'],{stdio:['ignore','ignore','pipe']});
const staticFrames=90;
const tail=spawnSync(mediaBinary('ffmpeg'),['-v','error','-ss',String(frames/30-staticFrames/30),'-i',film,
 '-map','0:v:0','-an','-vf','scale=480:270','-pix_fmt','gray','-frames:v',String(staticFrames),'-c:v','rawvideo','-f','image2pipe','pipe:1'],
 {maxBuffer:64*1024*1024});
if(tail.status!==0)throw new Error(tail.stderr.toString());
const pixels=480*270;
assert.equal(tail.stdout.length,pixels*staticFrames,'All final 90 frames must decode');
let worstMeanDifference=0;
for(let i=1;i<staticFrames;i++){
 let difference=0;
 for(let j=0;j<pixels;j++) difference+=Math.abs(tail.stdout[j]! - tail.stdout[i*pixels+j]!);
 worstMeanDifference=Math.max(worstMeanDifference,difference/pixels);
}
assert.ok(worstMeanDifference<.8,'Final slate must remain visually static after lossy encoding');
const receipt=JSON.parse(readFileSync(join(OUTPUT,'input-receipt.json'),'utf8')) as {
 source:{file:string;sha256:string}[];inputs:{file:string;sha256:string}[]};
for(const entry of receipt.source)assert.equal(hash(join(ROOT,entry.file)),entry.sha256,`Changed source ${entry.file}`);
for(const entry of receipt.inputs)assert.equal(hash(join(ROOT,'public',entry.file)),entry.sha256,`Changed input ${entry.file}`);
const qa=join(OUTPUT,'qa-final');mkdirSync(qa,{recursive:true});
const keys: Record<SceneId, number> = {ecosystem:90,discover:100,command:68,choose:92,
 plan:240,progress:230,dependencies:210,save:130,export:95,restore:245,projectRestore:180,skills:265,manage:52,creators:300,notifications:300,finale:80};
for(const scene of schedule){
 const frame=eventFrame(scene,keys[scene.id]);
 execFileSync(mediaBinary('ffmpeg'),['-v','error','-y','-ss',String(frame/30),'-i',film,'-frames:v','1',
  join(qa,`scene-${scene.id}.png`)],{stdio:['ignore','ignore','pipe']});
}
// Inspect the actual encoded interaction states, rather than relying on source geometry alone.
const interactionCues: {scene: SceneId; frame: number; name: string}[] = [
 {scene:'manage',frame:20,name:'update-command-typing'},
 {scene:'manage',frame:24,name:'large-package-old-version'},
 {scene:'manage',frame:44,name:'large-version-flip'},
 {scene:'manage',frame:62,name:'update-version-complete'},
 {scene:'manage',frame:72,name:'command-suffix-erasing'},
 {scene:'manage',frame:95,name:'remove-command-typing'},
 {scene:'manage',frame:145,name:'remove-complete'},
 {scene:'finale',frame:20,name:'final-url-typing'},
 {scene:'finale',frame:60,name:'final-url-complete'},
 {scene:'projectRestore',frame:20,name:'project-source-pairs'},
 {scene:'projectRestore',frame:65,name:'project-transfer'},
 {scene:'projectRestore',frame:100,name:'project-install'},
 {scene:'projectRestore',frame:180,name:'project-matching-pins'},
 {scene: 'plan',frame:180,name:'yes-before'},
 {scene: 'plan',frame:218,name:'yes-morph-early'},
 {scene: 'plan',frame:250,name:'yes-morph-middle'},
 {scene: 'plan',frame:299,name:'yes-morph-complete'},
 {scene: 'progress',frame:0,name:'progress-start'},
 {scene: 'notifications',frame:160,name:'terminal-hidden'},
 {scene: 'notifications',frame:185,name:'terminal-enter'},
 {scene: 'notifications',frame:196,name:'terminal-bounce'},
 {scene: 'discover',frame:82,name:'dropdown-hover'},
 {scene: 'discover',frame:91,name:'dropdown-click'},
 {scene: 'discover',frame:98,name:'dropdown-selected'},
 {scene: 'discover',frame:22,name:'catalog-enter-early'},
 {scene: 'discover',frame:32,name:'catalog-enter-middle'},
 {scene: 'discover',frame:44,name:'catalog-enter-complete'},
 {scene: 'notifications',frame:205,name:'notification-dismiss'},
 {scene: 'notifications',frame:220,name:'notification-dismiss-complete'},
 {scene: 'discover',frame:112,name:'pointer-to-search'},
 {scene: 'discover',frame:135,name:'pointer-search'},
 {scene: 'discover',frame:170,name:'pointer-to-install'},
 {scene: 'notifications',frame:250,name:'notification-stack'},
 {scene: 'notifications',frame:210,name:'focus-label-visible'},
 {scene: 'notifications',frame:248,name:'focus-label-fading'},
 {scene: 'notifications',frame:285,name:'focus-label-gone'},
 {scene: 'discover',frame:220,name:'install-before'},
 {scene: 'discover',frame:232,name:'install-click'},
 {scene: 'discover',frame:244,name:'install-release'},
 {scene: 'discover',frame:270,name:'install-morph'},
 {scene: 'discover',frame:359,name:'discover-end'},
 {scene: 'command',frame:0,name:'command-start'},
 {scene: 'command',frame:68,name:'installation-scopes'},
 {scene: 'skills',frame:250,name:'skills-command-complete'},
 {scene: 'skills',frame:299,name:'skills-command-hold-end'},
 {scene: 'creators',frame:60,name:'sdk-early'},
 {scene: 'creators',frame:120,name:'sdk-middle'},
 {scene: 'creators',frame:240,name:'sdk-integration'},
 {scene: 'creators',frame:300,name:'sdk-install'},
 {scene: 'creators',frame:390,name:'sdk-update'},
 {scene: 'creators',frame:480,name:'sdk-remove'},
 {scene: 'notifications',frame:VISUAL_CUES.focus-6,name:'notification-pointer'},
 {scene: 'notifications',frame:VISUAL_CUES.focus,name:'notification-click'},
 {scene: 'notifications',frame:VISUAL_CUES.focus+15,name:'notification-focused'},
  {scene: 'dependencies', frame: 12, name: 'dependencies-context7-retained'},
  {scene: 'dependencies', frame: 92, name: 'dependencies-marketing-branch'},
  {scene: 'dependencies', frame: 188, name: 'dependencies-shared-playwright'},
  {scene: 'dependencies', frame: 230, name: 'dependencies-complete'},
  {scene: 'save', frame: 22, name: 'save-graph-to-files'},
  {scene: 'save', frame: 85, name: 'save-generated-snippets'},
  {scene: 'save', frame: 140, name: 'save-two-files'},
  {scene: 'save', frame: 105, name: 'save-readable-excerpts'},
  {scene: 'save', frame: 149, name: 'save-handoff'},
  {scene: 'export', frame: 0, name: 'export-handoff'},
  {scene: 'export', frame: 60, name: 'export-file-copy'},
  {scene: 'export', frame: 104, name: 'export-pins-reveal'},
  {scene: 'export', frame: 119, name: 'export-end'},
  {scene: 'restore', frame: 0, name: 'restore-start'},
  {scene: 'export', frame: 42, name: 'export-command'},
  {scene: 'export', frame: 70, name: 'export-result'},
  {scene: 'export', frame: 108, name: 'export-two-files'},
  {scene: 'restore', frame: 25, name: 'restore-source-pins'},
  {scene: 'restore', frame: 34, name: 'transfer-start'},
  {scene: 'restore', frame: 60, name: 'transfer-middle'},
  {scene: 'restore', frame: 99, name: 'transfer-end'},
  {scene: 'restore', frame: 113, name: 'restore-command'},
  {scene: 'restore', frame: 147, name: 'restore-local-run'},
  {scene: 'restore', frame: 255, name: 'restore-matching-versions'},
  {scene: 'restore', frame: 285, name: 'restore-before-quick-exit'},
  {scene: 'restore', frame: 294, name: 'restore-quick-exit'},
];
for(const cue of interactionCues){
 const scene=sceneTiming(schedule,cue.scene);
 const frame=Math.min(eventFrame(scene,cue.frame),scene.from+scene.duration-1);
 execFileSync(mediaBinary('ffmpeg'),['-v','error','-y','-ss',String(frame/30),'-i',film,'-frames:v','1',
  join(qa,`${cue.name}.png`)],{stdio:['ignore','ignore','pipe']});
}
const mastering=JSON.parse(readFileSync(join(OUTPUT,'audio-mastering-receipt.json'),'utf8')) as {
 after:{input_i:string;input_tp:string}};
assert.ok(Math.abs(Number(mastering.after.input_i)+16)<.6);
assert.ok(Number(mastering.after.input_tp)<=-1);
writeFileSync(join(OUTPUT,'e2e-verification.json'),JSON.stringify({status:'PASS',checkedOn:new Date().toISOString().slice(0,10),
 output:'uap-product-film.mp4',sha256:hash(film),bytes:statSync(film).size,frames,seconds:frames/30,
 video,audio,fullDecode:'PASS',sourceAndInputHashes:'PASS',
 staticFinalFrames:staticFrames,staticTailWorstMeanGrayDifference:worstMeanDifference,
 encodedInteractionKeyframes:interactionCues.map(cue=>cue.name),
 loudnessLUFS:Number(mastering.after.input_i),truePeakDBTP:Number(mastering.after.input_tp),
 scope:'Remotion production E2E. Installer and notification scenes are deterministic reenactments; no live installer or agent execution.'},null,2)+'\n');
console.log(`PASS: full decode, ${frames} frames, ${schedule.length} voiced scenes, static ${staticFrames}-frame ending, verified sources and loudness.`);
