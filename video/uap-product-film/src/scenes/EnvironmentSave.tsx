import React from 'react';
import {AbsoluteFill} from 'remotion';
import {C, ease, Eyebrow, Reveal} from '../visuals';
import {DependencyGraph, FileCard, StatusMark, WorkEnvironment} from './PortableVisuals';

export function EnvironmentSave({frame}: {frame: number}) {
  const compact = ease(frame, 0, 36);
  const graphScale = 1 - .61 * compact;
  const handoff = ease(frame, 120, 150);
  const fileGeometry = (kind: 'toml' | 'lock') => {
    const left = kind === 'toml' ? 865 : 1360;
    const end = kind === 'toml' ? 210 : 409;
    return {left: left + (end - left) * handoff, top: 330 + 260 * handoff};
  };
  return <AbsoluteFill>
    <div style={{position: 'absolute', left: 96, top: 78, opacity: 1 - ease(frame, 0, 18)}}>
      <Eyebrow>Dependencies, included</Eyebrow><h1 className="headline" style={{fontSize: 78, marginTop: 25}}>One plugin brings its dependencies</h1>
    </div>
    <div style={{position: 'absolute', left: 96, bottom: 61, opacity: 1 - ease(frame, 0, 18), display: 'flex', alignItems: 'center', gap: 14,
      fontSize: 28, color: C.muted}}><span style={{width: 8, height: 8, background: C.cyan, borderRadius: '50%'}}/>Shared dependencies are installed once</div>
    <Reveal frame={frame} from={4} duration={20} style={{position: 'absolute', left: 96, top: 78, opacity: 1 - handoff}}>
      <Eyebrow>Saved automatically</Eyebrow><h1 className="headline" style={{fontSize: 78, marginTop: 25}}>Your plugins and their exact versions</h1>
    </Reveal>
    <WorkEnvironment style={{opacity: handoff}}/>
    <div style={{position: 'absolute', left: 96, top: 292 + compact * 104, width: 1728, height: 630, opacity: 1 - ease(handoff, 0, .6),
      transform: `scale(${graphScale})`, transformOrigin: 'top left'}}><DependencyGraph frame={240} versions={frame > 20}/></div>
    <div style={{position: 'absolute', left: 96, top: 317, color: C.muted, fontSize: 24, opacity: compact * (1 - ease(handoff, 0, .6))}}>Your environment</div>
    <Reveal frame={frame} from={28} duration={23} distance={18} style={{position: 'absolute', ...fileGeometry('toml')}}><FileCard kind="toml" frame={frame} from={48} compactness={handoff}/></Reveal>
    <Reveal frame={frame} from={61} duration={23} distance={18} style={{position: 'absolute', ...fileGeometry('lock')}}><FileCard kind="lock" frame={frame} from={77} compactness={handoff}/></Reveal>
    <Reveal frame={frame} from={110} duration={18} style={{position: 'absolute', left: 865, top: 840, display: 'flex', alignItems: 'center', gap: 14,
      fontSize: 28, color: C.green, opacity: 1 - handoff}}><StatusMark size={26}/>Updated after installation</Reveal>
  </AbsoluteFill>;
}
