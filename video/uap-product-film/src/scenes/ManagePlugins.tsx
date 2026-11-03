import React from 'react';
import {AbsoluteFill} from 'remotion';
import {C, Check, DecorativeGlyph, ease, Eyebrow, Reveal, TerminalChrome, TypedCommand} from '../visuals';

function RollingVersion({frame}: {frame: number}) {
  const oldVersion = '6.4.2';
  const newVersion = '7.0.0';
  const accent = Math.sin(Math.PI * ease(frame, 44, 70));
  const pop = 1 + .12 * Math.sin(Math.PI * ease(frame, 48, 70));
  return <div className="mono" style={{position: 'relative', display: 'flex', height: 180,
    width: 410, fontSize: 136, fontWeight: 500, lineHeight: '180px',
    transform: `scale(${pop})`, transformOrigin: '50% 50%',
    textShadow: `0 0 ${accent * 28}px #b8e8ad66`}}>
    <div style={{position: 'absolute', inset: '-16px -24px', border: `2px solid ${C.green}`,
      borderRadius: 28, opacity: accent * .5, transform: `scale(${.88 + ease(frame, 44, 70) * .32})`}}/>
    {[...oldVersion].map((digit, i) => {
      const flip = ease(frame, 34 + Math.floor(i / 2) * 3, 48 + Math.floor(i / 2) * 3);
      return <div key={i} style={{position: 'relative', width: 82, height: 180, flexShrink: 0,
        overflow: 'hidden', perspective: 600, textAlign: 'center'}}>
        {digit === '.' ? <span style={{color: C.muted}}>.</span> : <>
          <span style={{position: 'absolute', inset: 0, color: C.violet, opacity: 1 - flip,
            transform: `translateY(${-flip * 180}px) rotateX(${flip * 65}deg)`}}>{digit}</span>
          <span style={{position: 'absolute', inset: 0, color: C.green, opacity: flip,
            transform: `translateY(${(1 - flip) * 180}px) rotateX(${-(1 - flip) * 65}deg)`}}>{newVersion[i]}</span>
        </>}
      </div>;
    })}
  </div>;
}

// 165 frames / 5.5 seconds. One compact input, then a large package/version below it.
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
  const remove = ease(frame, 108, 135);
  const removed = ease(frame, 135, 142);
  const exit = 1 - ease(frame, 159, 165);
  return <AbsoluteFill style={{opacity: exit}}>
    <Reveal frame={frame} duration={10} style={{position: 'absolute', left: 96, top: 78}}>
      <Eyebrow>Keep your setup in your hands</Eyebrow>
      <h1 className="headline" style={{fontSize: 86, marginTop: 25}}>Update it. Remove it. That's it.</h1>
    </Reveal>
    <div className="terminal" style={{position: 'absolute', left: 232, top: 300, width: 1456, height: 235,
      opacity: ease(frame, 0, 8)}}>
      <TerminalChrome/>
      <div className="mono" style={{position: 'absolute', left: 49, top: 102, display: 'flex', alignItems: 'baseline',
        gap: 23, fontSize: 42, lineHeight: 1.25}}>
        <span style={{color: C.cyan}}>$</span>
        <TypedCommand frame={editing ? 0 : frame} start={0} duration={0} text={'agentplugins ' + suffix}/>
      </div>
      <div style={{position: 'absolute', left: 49, top: 178, display: 'flex', alignItems: 'center', gap: 14,
        fontSize: 24, color: C.green, opacity: updated * (1 - ease(frame, 64, 70))}}>
        <Check selected size={24}/><span>Updated</span>
      </div>
      <div style={{position: 'absolute', left: 49, top: 178, display: 'flex', alignItems: 'center', gap: 14,
        fontSize: 24, color: C.green, opacity: removed}}>
        <Check selected size={24}/><span>Removed</span>
      </div>
    </div>
    <div style={{position: 'absolute', left: 96, top: 640, width: 1728, height: 210,
      display: 'flex', alignItems: 'center', justifyContent: 'center', gap: 48,
      opacity: ease(frame, 1, 10) * (1 - ease(remove, .82, 1)),
      transform: `translate(${remove * 610}px, ${remove * 100 - Math.sin(remove * Math.PI) * 150}px) scale(${1 - remove * .96}) rotate(${remove * 18}deg)`}}>
      <DecorativeGlyph kind="plugin" size={84} color={updated > 0 ? C.green : C.violet}/>
      <span style={{fontSize: 112, fontWeight: 600, letterSpacing: '-.045em', lineHeight: 1.05}}>Superpowers</span>
      <RollingVersion frame={frame}/>
    </div>
    <div style={{position: 'absolute', left: 1490, top: 790, width: 160, height: 170,
      color: C.muted, opacity: ease(frame, 96, 106), transform: `scale(${1 + .12 * Math.sin(Math.PI * ease(frame, 132, 150))})`}}>
      <svg viewBox="0 0 120 130" width="140" height="150" fill="none" stroke="currentColor" strokeWidth="5" strokeLinecap="round" strokeLinejoin="round">
        <path d="M30 40l6 77h48l6-77" fill="#101624"/>
        <path d="M25 34h70M45 32v-9h30v9" style={{transformOrigin: '28px 34px', transform: `rotate(${-38 * Math.sin(Math.PI * ease(frame, 104, 139))}deg)`}}/>
        <path d="M50 54v44M70 54v44"/>
      </svg>
    </div>
  </AbsoluteFill>;
}
