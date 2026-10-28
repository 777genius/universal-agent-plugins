import React from 'react';
import {AbsoluteFill} from 'remotion';
import {C, ease, Eyebrow, Reveal, TypedCommand} from '../visuals';
import {CurvePackets, curvePoint, type Curve, FilePair, WorkEnvironment} from './PortableVisuals';
import {SignalRing, SurfaceSweep} from './SceneAccents';

// 120 virtual frames: command is static from frame 8 through the scene end.
export function ExportSetup({frame}: {frame: number}) {
  const lift = Math.sin(Math.PI * ease(frame, 38, 102));
  return <AbsoluteFill>
    <Reveal frame={frame} duration={15} style={{position: 'absolute', left: 96, top: 78}}><Eyebrow>Export your environment</Eyebrow>
      <h1 className="headline" style={{fontSize: 78, marginTop: 25}}>Take two files with you</h1></Reveal>
    <WorkEnvironment frame={frame}/>
    <div className="terminal" style={{position: 'absolute', left: 790, top: 341, width: 1034, height: 261, padding: '32px 34px', opacity: ease(frame, 0, 8)}}>
      <div className="mono" style={{fontSize: 39, letterSpacing: -.9, whiteSpace: 'nowrap', color: '#f1f4ff'}}><span style={{color: C.cyan, marginRight: 18}}>$</span><TypedCommand frame={frame} start={8} duration={30} text="agentplugins deps export"/></div>
      <div style={{color: C.green, fontSize: 25, marginTop: 46, opacity: ease(frame, 51, 63)}}>Exported to the current folder</div>
      <SurfaceSweep frame={frame} start={51} duration={29} color={C.green}/>
    </div>
    {[0, 1].map(index => {
      const curve: Curve = [{x: 1040 + index * 140, y: 535}, {x: 820, y: 720}, {x: 650, y: 530}, {x: 305 + index * 192, y: 615}];
      const p = ease(frame, 49 + index * 4, 77 + index * 4);
      const point = curvePoint(curve, p);
      const color = index ? C.cyan : C.violet;
      return <React.Fragment key={index}>
        <CurvePackets curve={curve} progress={p} color={color} opacity={.8}/>
        {p > 0 && p < 1 && <svg width="28" height="34" viewBox="0 0 24 30" style={{position: 'absolute', left: point.x - 14, top: point.y - 17,
          transform: `rotate(${-15 + p * 30}deg)`, filter: `drop-shadow(0 0 10px ${color}66)`}}>
          <path d="M3 1h12l6 6v22H3Z M15 1v7h6" stroke={color} fill="#101624" strokeWidth="1.5"/>
        </svg>}
        <SignalRing frame={frame} start={77 + index * 4} x={305 + index * 192} y={615} radius={48} color={color} duration={24}/>
      </React.Fragment>;
    })}
    <FilePair style={{left: 210, top: 590, transform: `translateY(${-lift * 11}px) rotate(${-lift * 1.5}deg)`,
      filter: `drop-shadow(0 0 ${lift * 13}px #81dfef66)`}}/>
  </AbsoluteFill>;
}
