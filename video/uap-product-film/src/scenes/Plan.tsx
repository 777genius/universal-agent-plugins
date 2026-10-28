import React from 'react';
import {AbsoluteFill} from 'remotion';
import {CLIENTS, FIXTURE, type Client} from '../data';
import {VISUAL_CUES} from '../timing';
import {C, ease, Eyebrow, FlowLabel, Logo, mix, Pill, Reveal} from '../visuals';
import {PROGRESS_BOUNDS, ProgressTerminal} from './Progress';

const YES_BOUNDS = {left: 1513, top: 833, width: 136, height: 66} as const;
const MORPH_END = 286;

function ClientPlan({client}: {client: Client}) {
  const next = client.id === 'codex' ? 'Start a new session'
    : client.id === 'claude' ? 'Reload plugins or restart' : 'Reload or restart';
  return <div className="terminal" style={{width: 560, height: 420, padding: '38px 32px'}}>
    <div style={{display: 'flex', alignItems: 'center', gap: 18}}>
      <Logo file={client.icon} size={57}/>
      <h2 style={{fontSize: 40, margin: 0, fontWeight: 600, letterSpacing: -1.1}}>{client.name}</h2>
    </div>
    <div style={{marginTop: 38}}>
      <Pill active color={C.green} style={{fontSize: 27}}>✓ Automatic install</Pill>
    </div>
    <div className="soft-rule" style={{marginTop: 38}}/>
    <div style={{marginTop: 28, color: client.tint, fontSize: 25}}>After installation</div>
    <div style={{fontSize: 32, lineHeight: '42px', marginTop: 10}}>{next}</div>
  </div>;
}

export function Plan({frame}: {frame: number}) {
  const consent = ease(frame, 56, 70);
  const confirm = VISUAL_CUES.planConfirm;
  const morph = ease(frame, confirm, MORPH_END);
  const overviewOpacity = 1 - ease(frame, confirm + 4, confirm + 38);
  const yesOpacity = 1 - ease(frame, confirm + 4, confirm + 20);
  const buttonStyle = {fontSize: 31, padding: 0, borderRadius: 5,
    justifyContent: 'center', width: YES_BOUNDS.width, height: YES_BOUNDS.height} as const;
  return <AbsoluteFill>
    <div style={{opacity: overviewOpacity}}>
      <Reveal frame={frame} duration={24} style={{position: 'absolute', left: 96, top: 72, width: 1728}}>
        <div className="terminal" style={{height: 244, padding: '21px 26px', borderRadius: 6}}>
          <div style={{display: 'flex', alignItems: 'center', gap: 20}}>
            <Eyebrow>Install plan</Eyebrow>
            <div style={{fontSize: 41, fontWeight: 600, letterSpacing: -1, marginLeft: 12}}>{FIXTURE.package}</div>
            <div style={{fontSize: 29, marginLeft: 'auto', color: C.muted}}>3 selected agents</div>
          </div>
          <div style={{marginTop: 34, display: 'flex', gap: 26, alignItems: 'center', fontSize: 30}}>
            <span style={{color: C.muted}}>1 skill · 3 MCP dependencies · Sign-in after install</span>
            <Pill active color={C.green} style={{fontSize: 25, marginLeft: 'auto'}}>✓ Package validated</Pill>
          </div>
        </div>
      </Reveal>
      <Reveal frame={frame} duration={24} style={{position: 'absolute', left: 96, top: 344, display: 'flex', gap: 24}}>
        {CLIENTS.map((client) => <ClientPlan key={client.id} client={client}/>)}
      </Reveal>
      <div className="terminal" style={{position: 'absolute', left: 96, top: 810 + (1 - consent) * 25,
        width: 1728, height: 112, padding: '22px 32px', opacity: consent,
        borderRadius: 6, display: 'flex', alignItems: 'center', gap: 24}}>
        <div className="mono" style={{fontSize: 37, color: C.violet}}>Apply this plan?</div>
        <Pill active={false} color={C.muted} style={{...buttonStyle, position: 'absolute',
          left: 1568, top: 22, width: 128}}>No</Pill>
      </div>
    </div>
    {frame < confirm ? <div style={{position: 'absolute', ...YES_BOUNDS,
      top: YES_BOUNDS.top + (1 - consent) * 25, opacity: consent}}>
      <Pill active color={C.green} style={buttonStyle}>Yes</Pill>
    </div> : <>
      <ProgressTerminal frame={0} contentOpacity={ease(frame, confirm + 32, confirm + 74)}
        style={{position: 'absolute',
          left: mix(morph, YES_BOUNDS.left, PROGRESS_BOUNDS.left, 0, 1),
          top: mix(morph, YES_BOUNDS.top, PROGRESS_BOUNDS.top, 0, 1),
          width: mix(morph, YES_BOUNDS.width, PROGRESS_BOUNDS.width, 0, 1),
          height: mix(morph, YES_BOUNDS.height, PROGRESS_BOUNDS.height, 0, 1),
          borderRadius: mix(morph, 5, 6, 0, 1),
          borderColor: `rgba(${mix(morph, 184, 198, 0, 1)},${mix(morph, 232, 214, 0, 1)},${mix(morph, 173, 255, 0, 1)},${mix(morph, 1, .18, 0, 1)})`,
          background: `rgba(${mix(morph, 184, 9, 0, 1)},${mix(morph, 232, 12, 0, 1)},${mix(morph, 173, 18, 0, 1)},${mix(morph, 20 / 255, 1, 0, 1)})`,
          boxShadow: morph === 1 ? '0 20px 70px #0002' : `0 0 ${28 * (1 - morph)}px #b8e8ad44`}}/>
      <div style={{position: 'absolute', ...YES_BOUNDS, opacity: yesOpacity,
        display: 'flex', alignItems: 'center', justifyContent: 'center', color: C.green,
        fontSize: 31, fontWeight: 500}}>Yes</div>
    </>}
    <FlowLabel/>
  </AbsoluteFill>;
}
