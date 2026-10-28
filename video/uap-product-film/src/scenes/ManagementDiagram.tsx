import React from 'react';
import {C, DecorativeGlyph, ease, Logo} from '../visuals';
import {CurvePackets, type Curve} from './PortableVisuals';
import {SignalRing} from './SceneAccents';

const ACTIONS = [
  {label: 'Install', start: 230, end: 300, color: C.cyan},
  {label: 'Update', start: 330, end: 390, color: C.violet},
  {label: 'Remove', start: 410, end: 470, color: C.amber},
] as const;
const AGENTS = [
  {name: 'Codex', icon: 'openai.svg', y: 10},
  {name: 'Claude', icon: 'claude.svg', y: 150},
  {name: 'Gemini', icon: 'gemini.svg', y: 290},
] as const;

function operationStatus(frame: number): string {
  if (frame >= 470) return 'Removed';
  if (frame >= 410) return 'Removing…';
  if (frame >= 390) return 'Updated';
  if (frame >= 330) return 'Updating…';
  if (frame >= 300) return 'Installed';
  if (frame >= 230) return 'Installing…';
  return 'Ready to install';
}

// Illustrative SDK calls and state transitions; no runtime or published-version claims.
export function ManagementDiagram({frame}: {frame: number}) {
  const action = ACTIONS.find(item => frame >= item.start && frame < item.end);
  const progress = action ? ease(frame, action.start, action.end) : 0;
  const status = operationStatus(frame);
  const removed = frame >= 470;
  const installed = frame >= 300 && frame < 470;
  const statusColor = action?.color ?? (removed ? C.muted : installed ? C.green : C.muted);
  return <div style={{position: 'absolute', left: 96, top: 420, width: 1728, height: 440}}>
    <svg width="1728" height="440" style={{position: 'absolute', inset: 0, overflow: 'visible'}}>
      <path d="M600 200H740" fill="none" stroke="#a99bfa66" strokeWidth="2"/>
      {AGENTS.map(agent => <path key={agent.name} d={`M1130 200C1205 200 1205 ${agent.y + 50} 1280 ${agent.y + 50}`}
        fill="none" stroke="#a99bfa66" strokeWidth="2"/>)}
    </svg>
    {action && <>
      <CurvePackets curve={[{x: 600, y: 200}, {x: 645, y: 200}, {x: 695, y: 200}, {x: 740, y: 200}]}
        progress={Math.min(1, progress / .4)} color={action.color}/>
      {AGENTS.map(agent => {
        const curve: Curve = [{x: 1130, y: 200}, {x: 1205, y: 200}, {x: 1205, y: agent.y + 50}, {x: 1280, y: agent.y + 50}];
        return <CurvePackets key={agent.name} curve={curve} progress={Math.max(0, (progress - .6) / .4)} color={action.color}/>;
      })}
    </>}
    {ACTIONS.flatMap(item => AGENTS.map(agent => <SignalRing key={item.label + agent.name} frame={frame}
      start={item.end - 3} x={1331} y={agent.y + 50} radius={55} duration={26} color={item.color}/>))}

    <div className="panel" style={{position: 'absolute', left: 0, top: 0, width: 600, height: 400, borderRadius: 22, overflow: 'hidden'}}>
      <div style={{height: 76, padding: '0 27px', display: 'flex', alignItems: 'center', gap: 15,
        borderBottom: '1px solid #b6c4e622'}}>
        <DecorativeGlyph kind="code" size={28} color={C.cyan}/>
        <div style={{fontSize: 30, fontWeight: 600}}>Your app</div>
        <div style={{marginLeft: 'auto', fontSize: 21, color: C.violet}}>Plugins + skills</div>
      </div>
      <div style={{position: 'absolute', left: 28, top: 109, right: 28, display: 'flex', alignItems: 'center', gap: 21,
        opacity: removed ? .5 : 1}}>
        <Logo size={57}/>
        <div><div style={{fontSize: 33, fontWeight: 500}}>marketing-kit</div>
          <div style={{fontSize: 22, color: C.muted, marginTop: 8}}>Plugin</div></div>
      </div>
      <div style={{position: 'absolute', left: 29, top: 215, color: statusColor, fontSize: 25,
        display: 'flex', alignItems: 'center', gap: 12}}>
        <span style={{width: 8, height: 8, background: statusColor, borderRadius: '50%'}}/>{status}
      </div>
      <div style={{position: 'absolute', left: 28, right: 28, top: 293, display: 'flex', gap: 12}}>
        {ACTIONS.map(item => {
          const active = action === item;
          const press = active ? 1 - ease(frame, item.start + 3, item.start + 13) : 0;
          return <div key={item.label} style={{flex: 1, height: 64, borderRadius: 10, display: 'grid', placeItems: 'center',
            fontSize: 25, fontWeight: 600, color: active ? '#0b101a' : item.color,
            border: `1px solid ${item.color}${active ? 'bb' : '55'}`, background: active ? item.color : `${item.color}0b`,
            transform: `scale(${1 - press * .035})`, boxShadow: active ? `0 0 24px ${item.color}22` : 'none'}}>{item.label}</div>;
        })}
      </div>
    </div>

    <div className="panel" style={{position: 'absolute', left: 740, top: 75, width: 390, height: 250, borderRadius: 26,
      display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center',
      borderColor: action ? `${action.color}88` : '#c6d6ff38', boxShadow: action ? `0 0 52px ${action.color}16` : '0 25px 70px #0003'}}>
      <div style={{position: 'relative', width: 75, height: 75}}>
        {action && <svg width="111" height="111" viewBox="0 0 111 111" style={{position: 'absolute', left: -18, top: -18,
          transform: `rotate(${(frame - action.start) * 4}deg)`, opacity: Math.sin(progress * Math.PI)}}>
          <circle cx="55.5" cy="55.5" r="51" fill="none" stroke={action.color} strokeWidth="2" strokeDasharray="45 16 8 16"/>
          <circle cx="55.5" cy="55.5" r="45" fill="none" stroke={action.color} strokeOpacity=".25"/>
        </svg>}
        <Logo size={75}/>
      </div>
      <div style={{fontSize: 32, fontWeight: 600, marginTop: 18}}>UAP</div>
      <div style={{fontSize: 28, color: '#d0d7ee', marginTop: 7}}>Management SDK</div>
    </div>

    {AGENTS.map(agent => <div key={agent.name} style={{position: 'absolute', left: 1280, top: agent.y, width: 448, height: 100,
      display: 'flex', alignItems: 'center', gap: 21, padding: '17px 26px', borderRadius: 18,
      border: `1px solid ${action ? `${action.color}55` : '#c6d6ff2c'}`, background: '#101624'}}>
      <Logo file={agent.icon} size={51}/>
      <div style={{fontSize: 30, fontWeight: 500}}>{agent.name}</div>
      <div style={{marginLeft: 'auto', color: statusColor, fontSize: 20}}>{frame < 230 ? 'Ready' : status}</div>
    </div>)}
  </div>;
}
