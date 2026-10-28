import React from 'react';
import {AbsoluteFill} from 'remotion';
import {C, ease, Eyebrow, Logo, Reveal} from '../visuals';
import {CurveLine, curvePoint, type Curve, DEMO_PACKAGES, DependencyGraph, FileCard, GRAPH_NODES, StatusMark, WorkEnvironment} from './PortableVisuals';

export function EnvironmentSave({frame}: {frame: number}) {
  const compact = ease(frame, 0, 36);
  const graphScale = 1 - .61 * compact;
  const handoff = ease(frame, 120, 150);
  const fileGeometry = (kind: 'toml' | 'lock') => {
    const left = kind === 'toml' ? 865 : 1360;
    const end = kind === 'toml' ? 210 : 409;
    return {left: left + (end - left) * handoff, top: 330 + 260 * handoff};
  };
  const origin = (x: number, y: number) => ({x: 96 + x * graphScale, y: 292 + compact * 104 + y * graphScale});
  const direct = [origin(390, 171), origin(390, 463), origin(1600, 561)];
  const resolved = [origin(195, 171), origin(195, 463), ...GRAPH_NODES.map((node) => origin(node.x + 175, node.y + 55))];
  return <AbsoluteFill>
    <div style={{position: 'absolute', left: 96, top: 78, opacity: 1 - ease(frame, 0, 18)}}>
      <Eyebrow>Dependencies, included</Eyebrow><h1 className="headline" style={{fontSize: 78, marginTop: 25}}>One plugin brings its dependencies</h1>
    </div>
    <div style={{position: 'absolute', left: 96, bottom: 61, opacity: 1 - ease(frame, 0, 18), display: 'flex', alignItems: 'center', gap: 14,
      fontSize: 28, color: C.muted}}><span style={{width: 8, height: 8, background: C.cyan, borderRadius: '50%'}}/>Shared dependencies are installed once</div>
    <Reveal frame={frame} from={4} duration={20} style={{position: 'absolute', left: 96, top: 78, opacity: 1 - handoff}}>
      <Eyebrow>Saved automatically</Eyebrow><h1 className="headline" style={{fontSize: 78, marginTop: 25}}>Your plugins and their exact versions</h1>
    </Reveal>
    <WorkEnvironment style={{opacity: handoff}}/>
    <div style={{position: 'absolute', left: 96, top: 292 + compact * 104, width: 1728, height: 630, opacity: 1 - ease(handoff, 0, .6),
      transform: `scale(${graphScale})`, transformOrigin: 'top left'}}><DependencyGraph frame={240} versions={frame > 20}/></div>
    <div style={{position: 'absolute', left: 96, top: 317, color: C.muted, fontSize: 24, opacity: compact * (1 - ease(handoff, 0, .6))}}>Your environment</div>
    {direct.map((point, i) => <CurveLine key={`intent-${i}`} curve={[point, {x: point.x + 135, y: point.y},
      {x: 745, y: 420 + i * 47}, {x: 865, y: 420 + i * 47}]}
      color={C.violet} progress={ease(frame, 34 + i * 4, 56 + i * 4)} opacity={compact * (1 - ease(handoff, 0, .6)) * .7}/>)}
    {resolved.map((point, i) => {
      const start = 45 + i * 3;
      const progress = ease(frame, start, start + 33);
      const curve: Curve = [point, {x: point.x + 200, y: 900}, {x: 1230, y: 920}, {x: 1360, y: 680 + i * 10}];
      const position = curvePoint(curve, progress);
      const item = DEMO_PACKAGES[i]!;
      const opacity = ease(frame, start - 3, start + 2) * (1 - ease(frame, start + 34, start + 41));
      return <React.Fragment key={item.id}><CurveLine curve={curve} progress={progress} color={C.cyan} opacity={opacity * .3}/>
        <div style={{position: 'absolute', left: position.x - 48, top: position.y - 14, display: 'flex', alignItems: 'center', gap: 8,
          padding: '4px 9px', border: '1px solid #81dfef55', borderRadius: 8, background: '#10212e', opacity}}><Logo file={item.icon} size={23}/>
          <span className="mono" style={{fontSize: 18, color: C.cyan}}>{item.version}</span></div></React.Fragment>;
    })}
    <Reveal frame={frame} from={28} duration={23} distance={18} style={{position: 'absolute', ...fileGeometry('toml')}}><FileCard kind="toml" frame={frame} from={48} compactness={handoff}/></Reveal>
    <Reveal frame={frame} from={43} duration={23} distance={18} style={{position: 'absolute', ...fileGeometry('lock')}}><FileCard kind="lock" frame={frame} from={65} compactness={handoff}/></Reveal>
    <Reveal frame={frame} from={110} duration={18} style={{position: 'absolute', left: 865, top: 840, display: 'flex', alignItems: 'center', gap: 14,
      fontSize: 28, color: C.green, opacity: 1 - handoff}}><StatusMark size={26}/>Updated after installation</Reveal>
  </AbsoluteFill>;
}
