import React from 'react';
import {AbsoluteFill} from 'remotion';
import {C, Check, DecorativeGlyph, ease, Eyebrow, Reveal, TerminalChrome, TypedCommand} from '../visuals';

// 225 frames / 7.5 seconds. One package, one version change, then one removal.
// Verified release tags: obra/superpowers v6.4.2 and v7.0.0.
export function ManagePlugins({frame}: {frame: number}) {
  const updated = ease(frame, 55, 67);
  const remove = ease(frame, 166, 180);
  const exit = 1 - ease(frame, 218, 225);
  return <AbsoluteFill style={{opacity: exit}}>
    <Reveal frame={frame} duration={12} style={{position: 'absolute', left: 96, top: 78}}>
      <Eyebrow>Keep your setup in your hands</Eyebrow>
      <h1 className="headline" style={{fontSize: 86, marginTop: 25}}>Update it. Remove it. That's it.</h1>
    </Reveal>
    <div className="terminal" style={{position: 'absolute', left: 96, top: 315, width: 1728, height: 590,
      opacity: ease(frame, 0, 10)}}>
      <TerminalChrome/>
      <div className="mono" style={{position: 'absolute', left: 49, top: 123, display: 'flex', alignItems: 'baseline',
        gap: 23, fontSize: 44, lineHeight: 1.25}}>
        <span style={{color: C.cyan}}>$</span>
        <TypedCommand frame={frame} start={7} duration={36} text="agentplugins update superpowers"/>
      </div>
      <div style={{position: 'absolute', left: 49, top: 220, display: 'flex', alignItems: 'center', gap: 18,
        fontSize: 33, color: C.green, opacity: updated}}>
        <Check selected size={28}/><span>Updated</span>
      </div>
      <div className="mono" style={{position: 'absolute', left: 49, top: 333, display: 'flex', alignItems: 'baseline',
        gap: 23, fontSize: 44, lineHeight: 1.25, opacity: ease(frame, 111, 117)}}>
        <span style={{color: C.cyan}}>$</span>
        <TypedCommand frame={frame} start={117} duration={36} text="agentplugins remove superpowers"/>
      </div>
      <div style={{position: 'absolute', left: 49, top: 430, display: 'flex', alignItems: 'center', gap: 18,
        fontSize: 33, color: C.green, opacity: ease(frame, 180, 188)}}>
        <Check selected size={28}/><span>Removed</span>
      </div>
    </div>
    <div style={{position: 'absolute', left: 1060, top: 523, width: 680, height: 86,
      display: 'flex', alignItems: 'center', gap: 19, padding: '18px 26px', borderRadius: 14,
      border: `1px solid ${updated > 0 ? C.green + '66' : C.violet + '55'}`,
      background: 'linear-gradient(120deg,#172238,#0e1726)',
      opacity: ease(frame, 1, 12) * (1 - remove), transform: `translateY(${-remove * 12}px)`,
      boxShadow: `0 0 ${Math.sin(updated * Math.PI) * 30}px #b8e8ad22`}}>
      <DecorativeGlyph kind="plugin" size={33} color={updated > 0 ? C.green : C.violet}/>
      <span style={{fontSize: 32, fontWeight: 500}}>Superpowers</span>
      <span className="mono" style={{position: 'relative', width: 125, height: 44, fontSize: 34,
        lineHeight: '44px', color: updated > 0 ? C.green : C.violet}}>
        <span style={{position: 'absolute', left: 0, opacity: 1 - updated,
          transform: `translateY(${-updated * 15}px)`}}>6.4.2</span>
        <span style={{position: 'absolute', left: 0, opacity: updated,
          transform: `translateY(${(1 - updated) * 15}px)`}}>7.0.0</span>
      </span>
    </div>
  </AbsoluteFill>;
}
