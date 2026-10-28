import React from 'react';
import {AbsoluteFill} from 'remotion';
import {C, ease, Eyebrow, Reveal, TypedCommand} from '../visuals';
import {FilePair, WorkEnvironment} from './PortableVisuals';
import {SignalRing, SurfaceSweep} from './SceneAccents';

// Export copies the two files from the computer into the command's output.
export function ExportSetup({frame}: {frame: number}) {
  const transfer = ease(frame, 42, 82);
  const left = 210 + (824 - 210) * transfer;
  const top = 590 + (515 - 590) * transfer;
  return <AbsoluteFill>
    <Reveal frame={frame} duration={15} style={{position: 'absolute', left: 96, top: 78}}><Eyebrow>Export your environment</Eyebrow>
      <h1 className="headline" style={{fontSize: 78, marginTop: 25}}>Take two files with you</h1></Reveal>
    <WorkEnvironment frame={frame}/>
    <div className="terminal" style={{position: 'absolute', left: 790, top: 341, width: 1034, height: 261, padding: '32px 34px', opacity: ease(frame, 0, 8)}}>
      <div className="mono" style={{fontSize: 39, lineHeight: 1.2, letterSpacing: -.9, whiteSpace: 'nowrap', color: '#f1f4ff'}}><span style={{color: C.cyan, marginRight: 18}}>$</span><TypedCommand frame={frame} start={8} duration={30} text="agentplugins deps export"/></div>
      <div style={{color: C.green, fontSize: 25, marginTop: 32, opacity: ease(frame, 82, 92)}}>Exported to the current folder</div>
      <SurfaceSweep frame={frame} start={82} duration={25} color={C.green}/>
    </div>
    <FilePair style={{left, top}}/>
    <SignalRing frame={frame} start={82} x={1015} y={540} radius={64} color={C.green} duration={24}/>
  </AbsoluteFill>;
}
