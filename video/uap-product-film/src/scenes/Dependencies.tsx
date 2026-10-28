import React from 'react';
import {AbsoluteFill} from 'remotion';
import {C, ease, Eyebrow, Reveal} from '../visuals';
import {DependencyGraph} from './PortableVisuals';

export function Dependencies({frame}: {frame: number}) {
  return <AbsoluteFill>
    <Reveal frame={frame} duration={18} style={{position: 'absolute', left: 96, top: 78}}>
      <Eyebrow>Dependencies, included</Eyebrow>
      <h1 className="headline" style={{fontSize: 78, marginTop: 25}}>One plugin brings its dependencies</h1>
    </Reveal>
    <div style={{position: 'absolute', left: 96, top: 292}}><DependencyGraph frame={frame}/></div>
    <div style={{position: 'absolute', left: 96, bottom: 61, opacity: ease(frame, 166, 184), display: 'flex', alignItems: 'center', gap: 14,
      fontSize: 28, color: C.muted}}><span style={{width: 8, height: 8, background: C.cyan, borderRadius: '50%'}}/>Shared dependencies are installed once</div>
  </AbsoluteFill>;
}
