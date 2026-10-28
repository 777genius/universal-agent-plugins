import React, {type CSSProperties} from 'react';
import {AbsoluteFill} from 'remotion';
import {C, DecorativeGlyph, ease, Eyebrow, Reveal, TypedCommand} from '../visuals';
import {CurveLine, CurvePackets, curvePoint, type Curve, StatusMark} from './PortableVisuals';
import {SignalRing} from './SceneAccents';

// Two actual Superpowers releases illustrate separate, paired project locks.
// Auto-selecting the current project is a source preview, not a released claim.
const PROJECTS = [
  {name: 'Studio', version: '6.4.2', y: 345, color: C.cyan, depart: 30, land: 68},
  {name: 'Shop', version: '7.0.0', y: 665, color: C.violet, depart: 36, land: 75},
] as const;
const SOURCE_LEFT = 96;
const DEST_LEFT = 1104;
const PAIR_WIDTH = 324;

function Folder({color}: {color: string}) {
  return <svg width="31" height="28" viewBox="0 0 31 28" fill="none" aria-hidden>
    <path d="M2 6V3h10l4 4h13v18H2V6Z" stroke={color} strokeWidth="1.7" strokeLinejoin="round"/>
    <path d="M2 10h27" stroke={color} strokeOpacity=".45"/>
  </svg>;
}

function PairedFiles({color, style}: {color: string; style?: CSSProperties}) {
  return <div style={{position: 'absolute', width: PAIR_WIDTH, height: 52, display: 'flex', gap: 12,
    padding: 0, ...style}}>
    {['uap.toml', 'uap.lock'].map(name => <div key={name} className="mono" style={{width: 156, height: 52,
      display: 'grid', placeItems: 'center', fontSize: 24, borderRadius: 9, color,
      border: `1px solid ${color}88`, background: '#111b2b', boxShadow: `0 0 18px ${color}13`}}>{name}</div>)}
  </div>;
}

function ProjectRow({frame, index}: {frame: number; index: number}) {
  const project = PROJECTS[index]!;
  const shown = ease(frame, 3 + index * 4, 18 + index * 4);
  const result = ease(frame, 105 + index * 4, 135);
  const transfer = ease(frame, project.depart, project.land);
  const from = {x: SOURCE_LEFT + 28 + PAIR_WIDTH / 2, y: project.y + 203};
  const to = {x: DEST_LEFT + 28 + PAIR_WIDTH / 2, y: project.y + 224};
  const curve: Curve = [from, {x: 650, y: project.y + 260}, {x: 980, y: project.y + 164}, to];
  const point = curvePoint(curve, transfer);
  const flying = ease(frame, project.depart - 2, project.depart + 3) * (1 - ease(frame, project.land - 1, project.land + 4));
  return <>
    <div style={{position: 'absolute', left: SOURCE_LEFT, top: project.y, width: 660, height: 258,
      borderRadius: 20, border: `1px solid ${project.color}4d`, background: 'linear-gradient(135deg,#142033,#0b111c)',
      opacity: shown, transform: `translateY(${(1 - shown) * 18}px)`}}>
      <div style={{position: 'absolute', left: 28, top: 23, display: 'flex', alignItems: 'center', gap: 16,
        fontSize: 34, fontWeight: 600}}><Folder color={project.color}/>{project.name}</div>
      <div style={{position: 'absolute', left: 28, right: 28, top: 91, display: 'flex', alignItems: 'center', gap: 18}}>
        <DecorativeGlyph kind="plugin" size={39} color={project.color}/>
        <div style={{fontSize: 31, fontWeight: 500}}>Superpowers</div>
        <div className="mono" style={{fontSize: 34, color: project.color, marginLeft: 'auto'}}>{project.version}</div>
      </div>
      <PairedFiles color={project.color} style={{left: 28, top: 177}}/>
    </div>

    <div style={{position: 'absolute', left: DEST_LEFT, top: project.y, width: 720, height: 258,
      borderRadius: 20, border: `1px solid ${result > 0 ? `${C.green}77` : `${project.color}4d`}`,
      background: 'linear-gradient(135deg,#111b2b,#0b111c)', opacity: shown,
      transform: `translateY(${(1 - shown) * 18}px)`, boxShadow: `0 0 ${Math.sin(result * Math.PI) * 28}px #b8e8ad22`}}>
      <div style={{position: 'absolute', left: 28, right: 28, top: 23, display: 'flex', alignItems: 'center', gap: 16,
        fontSize: 34, fontWeight: 600}}><Folder color={project.color}/>{project.name}
        <span className="mono" style={{marginLeft: 'auto', fontSize: 24, fontWeight: 400, color: C.muted}}>~/work/{project.name}</span>
      </div>
      <div className="mono" style={{position: 'absolute', left: 28, right: 28, top: 84, height: 52, padding: '7px 14px',
        border: '1px solid #c6d6ff26', borderRadius: 7, background: '#080c13', fontSize: 31, whiteSpace: 'nowrap',
        opacity: ease(frame, 73, 77)}}>
        <span style={{color: C.cyan, marginRight: 12}}>$</span>
        <TypedCommand frame={frame} start={75} duration={30} text="agentplugins install"/>
      </div>
      <div style={{position: 'absolute', left: 28, right: 28, top: 147, display: 'flex', alignItems: 'center', gap: 14,
        fontSize: 30, color: C.green, opacity: result}}>
        <StatusMark size={26}/><span>Superpowers</span>
        <span className="mono" style={{fontSize: 34, marginLeft: 'auto'}}>{project.version}</span>
      </div>
      <PairedFiles color={project.color} style={{left: 28, top: 198, opacity: ease(frame, project.land, project.land + 4)}}/>
    </div>
    <CurveLine curve={curve} progress={transfer} color={project.color} opacity={flying * .55}/>
    <CurvePackets curve={curve} progress={transfer} color={project.color} opacity={flying}/>
    <PairedFiles color={project.color} style={{left: point.x - PAIR_WIDTH / 2, top: point.y - 26,
      opacity: flying, transform: `rotate(${Math.sin(transfer * Math.PI) * (index ? 2 : -2)}deg)`,
      filter: `drop-shadow(0 0 14px ${project.color}44)`}}/>
    <SignalRing frame={frame} start={project.land} x={to.x} y={to.y} radius={58} color={project.color} duration={20}/>
  </>;
}

// 210 virtual frames / seven seconds. The last 75 frames hold both exact matches.
export function ProjectRestore({frame}: {frame: number}) {
  return <AbsoluteFill>
    <Reveal frame={frame} duration={16} style={{position: 'absolute', left: 96, top: 78}}>
      <Eyebrow>Project environments</Eyebrow>
      <h1 className="headline" style={{fontSize: 76, marginTop: 25}}>Different projects. Exact versions.</h1>
    </Reveal>
    <div style={{position: 'absolute', right: 96, top: 78, padding: '11px 17px', borderRadius: 999,
      border: `1px solid ${C.amber}66`, color: C.amber, background: '#201d25', fontSize: 22,
      opacity: ease(frame, 0, 12)}}>Preview · project auto-detection</div>
    <div style={{position: 'absolute', left: SOURCE_LEFT, top: 286, fontSize: 28, color: C.muted}}>Your computer</div>
    <div style={{position: 'absolute', left: DEST_LEFT, top: 286, fontSize: 28, color: C.muted}}>Teammate’s computer</div>
    <ProjectRow frame={frame} index={0}/><ProjectRow frame={frame} index={1}/>
  </AbsoluteFill>;
}
