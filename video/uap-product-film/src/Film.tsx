import React, {useEffect, useState} from 'react';
import {AbsoluteFill, Audio, cancelRender, continueRender, delayRender, Sequence, staticFile, useCurrentFrame} from 'remotion';
import {FPS, type SceneId} from './data';
import {EMPTY_AUDIO, assertCompleteVoice, createSchedule, eventFrame, sceneTiming, totalFrames, visualFrame, VISUAL_CUES, type AudioManifest, type SceneTiming} from './timing';
import {Background, mix} from './visuals';
import {Ecosystem} from './scenes/Ecosystem';
import {Discover} from './scenes/Discover';
import {Command} from './scenes/Command';
import {Choose} from './scenes/Choose';
import {Plan} from './scenes/Plan';
import {Progress} from './scenes/Progress';
import {Dependencies} from './scenes/Dependencies';
import {EnvironmentSave} from './scenes/EnvironmentSave';
import {ExportSetup} from './scenes/ExportSetup';
import {RestoreSetup} from './scenes/RestoreSetup';
import {ProjectRestore} from './scenes/ProjectRestore';
import {InstallSkills} from './scenes/InstallSkills';
import {ManagePlugins} from './scenes/ManagePlugins';
import {Creators} from './scenes/Creators';
import {Notifications} from './scenes/Notifications';
import {FinalSlate} from './scenes/Finale';
import {Atmosphere, EditorialTransitions, SceneCamera} from './MotionDesign';
import {InstallScope} from './scenes/InstallScope';
import './style.css';

export type FilmProps = {audio: AudioManifest; requireVoice: boolean};
export const DEFAULT_PROPS: FilmProps = {audio: EMPTY_AUDIO, requireVoice: false};

const SCENES: Record<Exclude<SceneId, 'notifications' | 'finale'>, React.ComponentType<{frame: number}>> = {
  ecosystem: Ecosystem, discover: Discover, command: Command, choose: Choose, plan: Plan,
  progress: Progress, dependencies: Dependencies, save: EnvironmentSave, export: ExportSetup,
  restore: RestoreSetup, projectRestore: ProjectRestore, skills: InstallSkills, manage: ManagePlugins, creators: Creators,
};

function Scene({timing}: {timing: SceneTiming}) {
  const localFrame = useCurrentFrame();
  const frame = visualFrame(localFrame, timing);
  if (timing.id === 'notifications') return <Notifications frame={frame} virtualFramesPerSecond={FPS * timing.baseDuration / timing.duration}/>;
  if (timing.id === 'finale') return <FinalSlate frame={localFrame}/>;
  const Component = SCENES[timing.id];
  return <SceneCamera timing={timing} frame={localFrame}><Component frame={frame}/></SceneCamera>;
}

function FontReady() {
  const [handle] = useState(() => delayRender('Loading pinned local fonts'));
  useEffect(() => {
    Promise.all([
      document.fonts.load('400 34px "JetBrains Mono"'),
      document.fonts.load('500 34px "JetBrains Mono"'),
      document.fonts.load('400 48px Inter'),
      document.fonts.load('500 48px Inter'),
      document.fonts.load('600 48px Inter'),
      document.fonts.load('700 48px Inter'),
    ]).then(() => document.fonts.ready).then(() => continueRender(handle)).catch(cancelRender);
  }, [handle]);
  return null;
}

function Soundtrack({audio, schedule}: {audio: AudioManifest; schedule: readonly SceneTiming[]}) {
  const duration = totalFrames(schedule);
  const notificationScene = sceneTiming(schedule, 'notifications');
  const confirmScene = sceneTiming(schedule, 'plan');
  const musicVolume = (frame: number) => {
    let duck = 0;
    for (const scene of schedule) {
      if (!scene.voice) continue;
      const start = scene.from + scene.voiceOffset;
      const end = start + scene.voice.durationSeconds * FPS;
      duck = Math.max(duck, mix(frame, 0, 1, start - 12, start) * mix(frame, 1, 0, end, end + 15));
    }
    return mix(frame, 0, 1, 0, 45) * mix(frame, 1, 0, duration - 60, duration) * (.22 - duck * .07);
  };
  return <>
    {schedule.map((scene) => scene.voice && <Sequence key={scene.id}
      from={scene.from + scene.voiceOffset} durationInFrames={Math.ceil(scene.voice.durationSeconds * FPS) + 1}>
      <Audio src={staticFile(scene.voice.file)} volume={scene.id === 'command' ? .8 : 1}/>
    </Sequence>)}
    {audio.music && <Audio src={staticFile(audio.music)} volume={musicVolume}/>}
    {audio.sfx?.notification && <Sequence from={eventFrame(notificationScene, VISUAL_CUES.notification)} durationInFrames={45}>
      <Audio src={staticFile(audio.sfx.notification)} volume={.55}/>
    </Sequence>}
    {audio.sfx?.click && <Sequence from={eventFrame(notificationScene, VISUAL_CUES.focus)} durationInFrames={12}>
      <Audio src={staticFile(audio.sfx.click)} volume={.22}/>
    </Sequence>}
    {audio.sfx?.confirm && <Sequence from={eventFrame(confirmScene, VISUAL_CUES.planConfirm)} durationInFrames={24}>
      <Audio src={staticFile(audio.sfx.confirm)} volume={.22}/>
    </Sequence>}
  </>;
}

export function ProductFilm({audio, requireVoice}: FilmProps) {
  const frame = useCurrentFrame();
  const schedule = createSchedule(audio);
  if (requireVoice) assertCompleteVoice(audio);
  const finalFrom = sceneTiming(schedule, 'finale').from;
  let sceneIndex = 0;
  for (let i = 0; i < schedule.length; i++) if (frame >= schedule[i]!.from) sceneIndex = i;
  const timing = schedule[sceneIndex]!;
  const local = frame - timing.from;
  const energy = Math.max(0, 1 - Math.min(local, timing.duration - local) / 24);
  const sceneHue = (i: number) => Math.sin(i * 2.3) * 18;
  const hue = (sceneIndex > 0 ? mix(frame, sceneHue(sceneIndex - 1), sceneHue(sceneIndex), timing.from, timing.from + 24) : sceneHue(0))
    + Math.sin(frame / 240) * 6;
  return <AbsoluteFill className="film">
    <FontReady/>
    {frame < finalFrom && <Background frame={frame} hue={hue} energy={energy}/>}
    {frame < finalFrom && <Atmosphere frame={frame} schedule={schedule}/>}
    {schedule.map((timing) => <Sequence key={timing.id} from={timing.from}
      durationInFrames={timing.duration} name={`${timing.id}. ${timing.name}`}>
      <Scene timing={timing}/>
    </Sequence>)}
    <EditorialTransitions frame={frame} schedule={schedule}/>
    {(['command', 'choose', 'plan', 'progress'].includes(timing.id) || (timing.id === 'discover' && visualFrame(local, timing) >= 320)) && <InstallScope/>}
    <Soundtrack audio={audio} schedule={schedule}/>
  </AbsoluteFill>;
}
