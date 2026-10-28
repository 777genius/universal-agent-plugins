import React from 'react';
import {AbsoluteFill} from 'remotion';
import {AgentOrbit} from '../AgentOrbit';
import {C, ease, Eyebrow, Pill, Reveal} from '../visuals';

export function Ecosystem({frame}: {frame: number}) {
  const exit = ease(frame, 159, 180);
  return <AbsoluteFill style={{transform: `scale(${1 + exit * .035})`, opacity: 1 - exit}}>
    <AgentOrbit frame={frame}/>
    <Reveal frame={frame} from={12} duration={20} style={{position: 'absolute', top: 735, left: 0, width: '100%', textAlign: 'center'}}>
      <Eyebrow>Universal Agent Plugins</Eyebrow>
      <h1 className="headline gradient-text" style={{fontSize: 76, marginTop: 21, lineHeight: 1.08}}>Easily install a plugin or skill<br/>for all your agents</h1>
      <div style={{display: 'flex', justifyContent: 'center', alignItems: 'center', gap: 24, marginTop: 24}}>
        <Pill active color={C.cyan} style={{fontSize: 24}}>Agent Plugins 1.0 standard</Pill>
        <span style={{fontSize: 23, color: C.muted}}>Agent Skills 1.0 standard</span>
      </div>
    </Reveal>
  </AbsoluteFill>;
}
