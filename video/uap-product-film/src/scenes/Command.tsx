import React from 'react';
import {AbsoluteFill} from 'remotion';
import {HERO_COMMAND} from '../data';
import {C, ease, Eyebrow, FlowLabel, mix, TerminalChrome, TypedCommand} from '../visuals';
import {ChoosePanel} from './Choose';
import {InstallScope} from './InstallScope';

export function Command({frame}: {frame: number}) {
  const shift = ease(frame, 96, 146);
  const panel = ease(frame, 126, 168);
  return <AbsoluteFill>
    <div style={{position: 'absolute', left: 96, top: 119, opacity: 1 - shift}}>
      <Eyebrow>From discovery to your agents</Eyebrow>
      <h1 className="headline" style={{fontSize: 98, marginTop: 25}}>One command</h1>
    </div>
    <div className="terminal" style={{position: 'absolute', left: 96, top: mix(shift, 384, 122, 0, 1),
      width: 1728, height: 388 + shift * 375,
      overflow: 'hidden'}}>
      <TerminalChrome/>
      <div className="mono" style={{padding: `${mix(shift, 50, 35, 0, 1)}px 49px ${mix(shift, 50, 0, 0, 1)}px`,
        display: 'flex', alignItems: 'baseline', gap: 23, fontSize: mix(shift, 47, 37, 0, 1),
        letterSpacing: mix(shift, -1.1, -.8, 0, 1), opacity: 1}}>
        <span style={{color: C.cyan}}>$</span>
        <span style={{whiteSpace: 'nowrap'}}><TypedCommand frame={frame} start={0} duration={0} text={HERO_COMMAND}/></span>
      </div>
      <InstallScope opacity={1 - ease(frame, 90, 110)}/>
      <div style={{opacity: panel}}>
        <ChoosePanel frame={0}/>
      </div>
    </div>
    <FlowLabel/>
  </AbsoluteFill>;
}
