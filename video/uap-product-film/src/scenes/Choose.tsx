import React from 'react';
import {AbsoluteFill} from 'remotion';
import {CLIENTS, HERO_COMMAND} from '../data';
import {C, Check, ease, FlowLabel, Logo, TerminalChrome, TypedCommand} from '../visuals';

const ROW_STEP = 113;

function arrowRow(frame: number): number {
  if (frame <= 55) return 2;
  if (frame <= 68) return 2 - ease(frame, 55, 68);
  if (frame <= 78) return 1;
  if (frame <= 91) return 1 - ease(frame, 78, 91);
  return 0;
}

export function ChoosePanel({frame}: {frame: number}) {
  const arrow = arrowRow(frame);
  const focus = Math.round(arrow);
  const press = (frame >= 100 && frame <= 108) || (frame >= 150 && frame <= 158);
  return <div style={{padding: '40px 52px 0'}}>
    <div style={{display: 'flex', alignItems: 'baseline', gap: 27}}>
      <div style={{fontSize: 41, fontWeight: 600, letterSpacing: -1.2}}>Detected clients</div>
      <div className="muted" style={{fontSize: 26}}>3 installed clients · auto-detected</div>
    </div>
    <div className="mono" style={{fontSize: 28, color: '#b9b3dc', marginTop: 15}}>Choose targets (all selected by default)</div>
    <div style={{marginTop: 23, display: 'flex', flexDirection: 'column', gap: 11, position: 'relative'}}>
      {CLIENTS.map((client, index) => {
        const selected = index === 0 ? (frame < 104 || frame >= 154) : true;
        const focused = index === focus;
        return <div key={client.id} style={{display: 'flex', alignItems: 'center', gap: 26,
          padding: '19px 25px', height: 102, borderRadius: 5,
          border: `1px solid ${focused ? '#c0caff44' : '#889ec31c'}`,
          background: focused ? `rgba(181,169,255,${.06 + (press ? .12 : 0)})` : 'transparent'}}>
          <span className="mono" style={{fontSize: 28, width: 22, color: C.violet}}/>
          <Check selected={selected} size={34}/>
          <Logo file={client.icon} size={48}/>
          <div style={{fontSize: 37, fontWeight: 500}}>{client.name}</div>
          <span className="mono muted" style={{fontSize: 25, marginLeft: 'auto'}}>{client.id}</span>
        </div>;
      })}
      <span className="mono" style={{position: 'absolute', left: 25, top: arrow * ROW_STEP + 37,
        width: 22, fontSize: 28, lineHeight: '28px', color: C.violet}}>›</span>
    </div>
    <div className="mono muted" style={{marginTop: 20, fontSize: 24}}>Space to toggle · Enter to confirm</div>
  </div>;
}

export function Choose({frame}: {frame: number}) {
  const exit = ease(frame, 196, 210);
  return <AbsoluteFill>
    <div className="terminal" style={{position: 'absolute', left: 96, top: 122, width: 1728, height: 763,
      overflow: 'hidden', transform: `translateY(${-exit * 38}px)`, opacity: 1 - exit}}>
      <TerminalChrome/>
      <div className="mono" style={{padding: '35px 49px 0', display: 'flex', alignItems: 'baseline', gap: 23, fontSize: 37,
        letterSpacing: -.8}}><span style={{color: C.cyan}}>$</span><TypedCommand frame={frame} start={0} duration={0} text={HERO_COMMAND}/></div>
      <ChoosePanel frame={frame}/>
    </div>
    <FlowLabel/>
  </AbsoluteFill>;
}
