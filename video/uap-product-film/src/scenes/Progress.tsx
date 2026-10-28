import React, {type CSSProperties} from 'react';
import {AbsoluteFill} from 'remotion';
import {CLIENTS, type Client} from '../data';
import {C, Check, ease, Eyebrow, FlowLabel, Logo, mix, Reveal, TerminalChrome} from '../visuals';

const FINISH = [95, 132, 167] as const;
const STATES = ['Preparing', 'Configuring', 'Installing'] as const;
export const PROGRESS_BOUNDS = {left: 96, top: 281, width: 1728, height: 684} as const;

function ProgressRow({client, frame, index}: {client: Client; frame: number; index: number}) {
  const done = frame >= FINISH[index]!;
  const stage = frame < 28 + index * 10 ? 0 : frame < 50 + index * 15 ? 1 : done ? 3 : 2;
  return <div style={{position: 'relative', height: 174, padding: '25px 30px', marginBottom: 20,
    borderBottom: '1px solid #a8b7d329', background: 'transparent'}}>
    <div style={{display: 'flex', alignItems: 'center', gap: 18}}>
      <Logo file={client.icon} size={49}/>
      <div style={{fontSize: 35, fontWeight: 500, width: 310, flexShrink: 0}}>{client.name}</div>
      <div style={{display: 'flex', alignItems: 'center', gap: 23, marginLeft: 9, flex: 1, justifyContent: 'space-between'}}>
        {STATES.map((state, i) => {
          const complete = stage > i;
          const active = stage === i;
          return <React.Fragment key={state}>
            <div className="mono" style={{fontSize: 28, display: 'flex', gap: 12, alignItems: 'center',
              width: 300, color: complete ? C.green : active ? C.violet : '#66738d'}}>
              {complete ? <Check selected size={25}/> : <div style={{width: 12, height: 12, flexShrink: 0,
                borderRadius: '50%', background: active ? C.violet : '#4a5670',
                opacity: active ? .65 + .35 * Math.sin(frame / 6) ** 2 : 1}}/>}
              {i === 2 && done ? client.result : state}
            </div>
            {i < 2 && <span style={{fontSize: 26, color: '#64718b'}}>→</span>}
          </React.Fragment>;
        })}
      </div>
    </div>
    <div style={{position: 'absolute', left: 434, right: 30, top: 88, height: 8,
      borderRadius: 4, background: '#aebdff16', overflow: 'hidden'}}>
      <div style={{height: '100%', width: `${mix(frame, 4, 100, 6 + index * 4, FINISH[index]!)}%`,
        background: done ? C.green : client.tint, borderRadius: 4,
        boxShadow: `0 0 18px ${done ? C.green : client.tint}44`}}/>
    </div>
    <div className="mono" style={{position: 'absolute', left: 434, top: 116, fontSize: 27,
      opacity: done ? mix(frame, 0, 1, FINISH[index]!, FINISH[index]! + 12) : 0, color: '#c5d0e5'}}>
      <span style={{color: client.tint, marginRight: 18}}>Next:</span>{client.next.join(' ')}
    </div>
  </div>;
}

// The plan's confirmation button grows into this same, unscaled terminal.
export function ProgressTerminal({frame, contentOpacity = 1, style}: {
  frame: number; contentOpacity?: number; style?: CSSProperties;
}) {
  return <div className="terminal" style={{width: PROGRESS_BOUNDS.width, height: PROGRESS_BOUNDS.height,
    overflow: 'hidden', ...style}}>
    <div style={{width: PROGRESS_BOUNDS.width - 2, height: PROGRESS_BOUNDS.height - 2,
      opacity: contentOpacity, paddingBottom: 9}}>
      <TerminalChrome title="uap · installation stages"/>
      <div style={{padding: '19px 29px 0'}}>
        {CLIENTS.map((client, index) => <ProgressRow key={client.id} client={client} frame={frame} index={index}/>)}
      </div>
    </div>
  </div>;
}

export function Progress({frame}: {frame: number}) {
  const exit = ease(frame, 275, 300);
  return <AbsoluteFill style={{opacity: 1 - exit, transform: `translateX(${-exit * 40}px)`}}>
    <Reveal frame={frame} from={4} duration={18} style={{position: 'absolute', left: 96, top: 78}}>
      <Eyebrow>marketing-kit · 3 selected clients</Eyebrow>
      <h1 className="headline" style={{fontSize: 75, marginTop: 25}}>A clear result for each agent</h1>
    </Reveal>
    <ProgressTerminal frame={frame} style={{position: 'absolute', ...PROGRESS_BOUNDS}}/>
    <Reveal frame={frame} from={24} duration={22} distance={12}
      style={{position: 'absolute', left: 96, top: 992, display: 'flex', alignItems: 'center', gap: 18}}>
      <Logo size={31}/><span style={{fontSize: 27, color: C.muted}}>Install · Update · Remove</span>
    </Reveal>
    <FlowLabel/>
  </AbsoluteFill>;
}
