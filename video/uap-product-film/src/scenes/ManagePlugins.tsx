import React from 'react';
import {AbsoluteFill} from 'remotion';
import {C, Check, DecorativeGlyph, ease, Eyebrow, Reveal, TerminalChrome, TypedCommand} from '../visuals';

// 165 frames / 5.5 seconds. The command prefix stays fixed during backspace/retype.
// Verified release tags: obra/superpowers v6.4.2 and v7.0.0.
export function ManagePlugins({frame}: {frame: number}) {
  const progress = (start: number, end: number) => Math.max(0, Math.min(1, (frame - start) / (end - start)));
  const update = 'update superpowers';
  const removal = 'remove superpowers';
  const suffix = frame < 66 ? update.slice(0, Math.round(update.length * progress(5, 29)))
    : frame < 79 ? update.slice(0, Math.round(update.length * (1 - progress(66, 78))))
    : removal.slice(0, Math.round(removal.length * progress(79, 105)));
  const editing = frame < 29 || (frame >= 66 && frame <= 105);
  const updated = ease(frame, 36, 44);
  const remove = ease(frame, 116, 127);
  const removed = ease(frame, 127, 135);
  const exit = 1 - ease(frame, 159, 165);
  return <AbsoluteFill style={{opacity: exit}}>
    <Reveal frame={frame} duration={10} style={{position: 'absolute', left: 96, top: 78}}>
      <Eyebrow>Keep your setup in your hands</Eyebrow>
      <h1 className="headline" style={{fontSize: 86, marginTop: 25}}>Update it. Remove it. That's it.</h1>
    </Reveal>
    <div className="terminal" style={{position: 'absolute', left: 96, top: 340, width: 1728, height: 420,
      opacity: ease(frame, 0, 8)}}>
      <TerminalChrome/>
      <div className="mono" style={{position: 'absolute', left: 49, top: 123, display: 'flex', alignItems: 'baseline',
        gap: 23, fontSize: 44, lineHeight: 1.25}}>
        <span style={{color: C.cyan}}>$</span>
        <TypedCommand frame={editing ? 0 : frame} start={0} duration={0} text={'agentplugins ' + suffix}/>
      </div>
      <div style={{position: 'absolute', left: 49, top: 230, display: 'flex', alignItems: 'center', gap: 18,
        fontSize: 33, color: C.green, opacity: updated * (1 - ease(frame, 64, 70))}}>
        <Check selected size={28}/><span>Updated</span>
      </div>
      <div style={{position: 'absolute', left: 49, top: 230, display: 'flex', alignItems: 'center', gap: 18,
        fontSize: 33, color: C.green, opacity: removed}}>
        <Check selected size={28}/><span>Removed</span>
      </div>
    </div>
    <div style={{position: 'absolute', left: 1060, top: 548, width: 680, height: 86,
      display: 'flex', alignItems: 'center', gap: 19, padding: '18px 26px', borderRadius: 14,
      border: `1px solid ${updated > 0 ? C.green + '66' : C.violet + '55'}`,
      background: 'linear-gradient(120deg,#172238,#0e1726)',
      opacity: ease(frame, 1, 10) * (1 - remove), transform: `translateY(${-remove * 12}px)`,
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
