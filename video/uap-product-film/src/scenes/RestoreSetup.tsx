import React from 'react';
import {AbsoluteFill} from 'remotion';
import {C, ease, Eyebrow, Logo, Reveal, TypedCommand} from '../visuals';
import {AgentTargets, CurveLine, CurvePackets, curvePoint, type Curve, DEMO_PACKAGES, Device, deviceGeometry, FilePair, PackageGrid, StatusMark} from './PortableVisuals';
import {SignalRing, SurfaceSweep} from './SceneAccents';

// Destinations: an all-in-one home machine and a stationary desktop. Two copies depart from
// the pair on the work computer and fly straight into each screen's glass,
// landing centered where the import picks them up.
const DEST_LEFT = [800, 1348] as const;
const DEST_TOP = 339;
const DEST_KINDS = ['allinone', 'desktop'] as const;
const DEST_CONTENT_W = 510;
const DEST_CONTENT_H = 330;
// Landed pair sits centered in the glass: scale .87 in the 510×330 design box.
const PAIR_CENTER = {x: 255, y: 164};
const GEOM = DEST_KINDS.map((kind) => deviceGeometry(kind, 510, DEST_CONTENT_W, DEST_CONTENT_H));
const screenPoint = (index: number, design: {x: number; y: number}) => {
  const g = GEOM[index]!;
  return {x: DEST_LEFT[index]! + g.contentLeft + design.x * g.k, y: DEST_TOP + g.contentTop + design.y * g.k};
};
const LANDINGS = [screenPoint(0, PAIR_CENTER), screenPoint(1, PAIR_CENTER)];
const ARRIVAL_SCALE = GEOM.map((g) => .87 * g.k);

// Flight source is the center of the pair on the work computer.
const SOURCE = {x: 401, y: 615};
const PATHS: readonly Curve[] = [
  [SOURCE, {x: 560, y: 775}, {x: 820, y: 615}, LANDINGS[0]!],
  [SOURCE, {x: 800, y: 885}, {x: 1340, y: 775}, LANDINGS[1]!],
];
const COLLECT = [
  {packageIndex: 2, curve: [{x: 894, y: 454}, {x: 912, y: 410}, {x: 934, y: 445}, {x: 960, y: 528}] as Curve},
  {packageIndex: 6, curve: [{x: 1405, y: 521}, {x: 1280, y: 525}, {x: 1100, y: 545}, {x: 960, y: 528}] as Curve},
] as const;

function Destination({frame, index, highlight}: {frame: number; index: number; highlight: number}) {
  const importing = 153 + index * 4;
  const result = ease(frame, 207 + index * 4, 220 + index * 4);
  const reveal = ease(frame, 12 + index * 4, 35 + index * 4);
  return <Device kind={DEST_KINDS[index]!} width={510} height={383} contentW={DEST_CONTENT_W} contentH={DEST_CONTENT_H}
    label={index === 0 ? 'Home computer' : 'Friend’s computer'} style={{left: DEST_LEFT[index]!, top: DEST_TOP,
      opacity: reveal, transform: `translateY(${(1 - reveal) * 24}px)`}}>
    <div style={{padding: '23px 23px'}}><AgentTargets small/>
      <div style={{height: 25}}/>
      <div style={{opacity: ease(frame, importing - 4, importing + 5)}}><PackageGrid frame={frame} installedFrom={importing + 22} highlight={highlight} dense/></div>
      {DEMO_PACKAGES.map((item, i) => {
        const start = importing + i * 4;
        const end: {x: number; y: number} = {x: 38 + (i % 2) * 239, y: 91 + Math.floor(i / 2) * 52};
        const curve: Curve = [{x: 276, y: 150}, {x: 276, y: 105}, {x: end.x, y: end.y - 33}, end];
        const progress = ease(frame, start, start + 22);
        const point = curvePoint(curve, progress);
        const opacity = ease(frame, start - 3, start + 2) * (1 - ease(frame, start + 18, start + 24));
        return <React.Fragment key={item.id}><CurveLine curve={curve} progress={progress} opacity={opacity * .45} color={item.tint}/>
          <div style={{position: 'absolute', left: point.x - 15, top: point.y - 15, opacity}}><Logo file={item.icon} size={30}/>
            <div className="mono" style={{position: 'absolute', left: 39, top: 15, fontSize: 17, color: C.cyan, padding: '2px 6px',
              border: '1px solid #81dfef44', background: '#0c1725', borderRadius: 5, whiteSpace: 'nowrap'}}>{item.version}</div>
          </div></React.Fragment>;
      })}
      <div style={{position: 'absolute', left: 23, top: 298, color: C.green, fontSize: 21, display: 'flex', gap: 10, alignItems: 'center', opacity: result}}>
        <StatusMark size={22}/>Installed</div>
      <SignalRing frame={frame} start={207 + index * 4} x={34} y={309} radius={38} duration={26} color={C.green}/>
    </div>
  </Device>;
}

export function RestoreSetup({frame}: {frame: number}) {
  const highlight = ease(frame, 231, 241) * (1 - ease(frame, 261, 276));
  const finish = ease(frame, 278, 300);
  return <AbsoluteFill>
    <div style={{opacity: 1 - finish, transform: `scale(${1 - finish * .035})`, transformOrigin: 'center center', position: 'absolute', inset: 0}}>
      <Reveal frame={frame} duration={18} style={{position: 'absolute', left: 96, top: 78}}><Eyebrow>Restore the same pinned environment</Eyebrow>
        <h1 className="headline" style={{fontSize: 78, marginTop: 25}}>Same plugins, same versions</h1></Reveal>
      <Device kind="laptop" width={610} height={420} contentW={610} contentH={394} label="Work computer" style={{left: 96, top: 341}}>
        <div style={{padding: '26px 28px'}}><AgentTargets/><div style={{height: 28}}/>
          <PackageGrid highlight={highlight}/></div>
      </Device>
      <Destination frame={frame} index={0} highlight={highlight}/><Destination frame={frame} index={1} highlight={highlight}/>
      <div style={{position: 'absolute', left: 790, top: 237, width: 1034, height: 72, display: 'flex', alignItems: 'center', padding: '0 22px',
        border: '1px solid #c6d6ff2e', background: '#090c12', borderRadius: 7, opacity: ease(frame, 90, 102)}}>
        <div className="mono" style={{fontSize: 38, letterSpacing: -1.1, whiteSpace: 'nowrap'}}><span style={{color: C.cyan, marginRight: 15}}>$</span><TypedCommand frame={frame} start={102} duration={32} text="agentplugins deps import --install"/></div>
        <SurfaceSweep frame={frame} start={134} duration={27}/>
      </div>
      {[0, 1].map((index) => <div key={index} style={{position: 'absolute', left: 814 + index * 548, top: 846, width: 493,
        opacity: ease(frame, 101, 112) * (1 - ease(frame, 198, 211))}}>
        <div style={{fontSize: 22, color: C.muted}}>Run locally · {index === 0 ? 'Home' : 'Friend'}</div>
      </div>)}
      <div style={{position: 'absolute', left: 96, top: 906, width: 1728, padding: '18px 25px', borderRadius: 12,
        border: '1px solid #81dfef36', background: 'linear-gradient(110deg, #10202be8, #17152be8)',
        opacity: ease(frame, 145, 158), transform: `translateY(${(1 - ease(frame, 145, 158)) * 12}px)`}}>
        <div style={{display: 'flex', alignItems: 'center', gap: 30}}>
          <div style={{fontSize: 28, fontWeight: 500}}>Already in the same project?</div>
          <div className="mono" style={{fontSize: 32, color: C.cyan}}>agentplugins install <span style={{color: C.violet}}>--scope project</span></div>
        </div>
        <div style={{fontSize: 25, color: '#b9c6dc', marginTop: 10}}>Restore dependencies saved with <span className="mono" style={{color: '#d0c6ff'}}>--scope project</span>.</div>
      </div>
      <div style={{position: 'absolute', left: 96, top: 1032, fontSize: 22, color: C.muted, opacity: ease(frame, 183, 201)}}>Accounts connect separately</div>
      <div style={{position: 'absolute', left: 96, top: 806, fontSize: 22, color: C.muted, opacity: ease(frame, 12, 24) * (1 - ease(frame, 32, 42))}}>Copy both files</div>
      <FilePair style={{left: 210, top: 590, opacity: 1 - ease(frame, 24, 36)}}/>
      {PATHS.map((curve, index) => {
        const start = 24 + index * 12;
        const end = 72 + index * 14;
        const progress = ease(frame, start, end);
        const point = curvePoint(curve, progress);
        const scale = .68 + (ARRIVAL_SCALE[index]! - .68) * progress;
        const visible = ease(frame, start - 4, start + 4) * (1 - ease(frame, 147, 161));
        return <React.Fragment key={index}><CurveLine curve={curve} progress={progress} color={index === 0 ? C.cyan : C.violet} opacity={visible * .75}/>
          <CurvePackets curve={curve} progress={progress} color={index === 0 ? C.cyan : C.violet} opacity={visible}/>
          <SignalRing frame={frame} start={end} x={LANDINGS[index]!.x} y={LANDINGS[index]!.y} radius={92}
            color={index === 0 ? C.cyan : C.violet} duration={28}/>
          <FilePair scale={scale} style={{left: point.x - 191 * scale, top: point.y - 25 * scale, opacity: visible}}/></React.Fragment>;
      })}
      <div style={{position: 'absolute', left: 800, top: 846, display: 'flex', gap: 14, alignItems: 'center', fontSize: 30,
        color: C.cyan, opacity: ease(frame, 226, 239)}}><StatusMark size={28}/>Matching package versions on all three computers</div>
    </div>
    {COLLECT.map(({packageIndex, curve}) => {
      const item = DEMO_PACKAGES[packageIndex]!;
      const point = curvePoint(curve, finish);
      const size = 30 + 18 * Math.sin(Math.PI * finish);
      const opacity = frame >= 278 ? 1 - ease(finish, .7, 1) : 0;
      return <React.Fragment key={item.id}>
        <CurveLine curve={curve} progress={finish} color={item.tint} opacity={opacity * finish * .45}/>
        <div style={{position: 'absolute', left: point.x - size / 2, top: point.y - size / 2, opacity,
          filter: `drop-shadow(0 0 ${finish * 14}px ${item.tint}55)`}}><Logo file={item.icon} size={size}/>
          <div className="mono" style={{position: 'absolute', left: size + 9, top: size / 2, fontSize: 17, color: C.cyan,
            opacity: 1 - ease(finish, .3, .68), padding: '2px 6px', border: '1px solid #81dfef44', background: '#0c1725',
            borderRadius: 5, whiteSpace: 'nowrap'}}>{item.version}</div>
        </div>
      </React.Fragment>;
    })}
    <div style={{position: 'absolute', left: 913, top: 481, opacity: ease(finish, .68, 1),
      transform: `scale(${.78 + .22 * finish})`, filter: `drop-shadow(0 0 ${Math.sin(Math.PI * finish) * 24}px #81dfef55)`}}><Logo size={94}/></div>
  </AbsoluteFill>;
}
