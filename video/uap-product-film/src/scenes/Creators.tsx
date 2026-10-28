import React from 'react';
import {AbsoluteFill} from 'remotion';
import {ManagementDiagram} from './ManagementDiagram';
import {C, DecorativeGlyph, ease, Eyebrow, Logo, mix, Reveal} from '../visuals';

const FEATURES = ['Detect installed agents', 'Install for selected agents', 'Plugin management CLI', 'Typed hooks'] as const;
const AGENTS = ['openai.svg', 'claude.svg', 'gemini.svg'] as const;

function ScanDiagram({frame}: {frame: number}) {
  const scan = mix(frame, 66, 344, 18, 112);
  return <div style={{position: 'absolute', inset: 0}}>
    <svg width="432" height="224" viewBox="0 0 432 224" style={{position: 'absolute', top: 20}}>
      <path d="M72 86V68h22m244 0h22v18M72 158v18h22m244 0h22v-18" fill="none" stroke="#91c9db55" strokeWidth="2"/>
    </svg>
    {AGENTS.map((file, i) => <div key={file} style={{position: 'absolute', left: 87 + i * 88, top: 110,
      opacity: mix(frame, .28, 1, 28 + i * 27, 45 + i * 27)}}>
      <Logo file={file} size={49}/>
      <div style={{position: 'absolute', top: 66, left: 21, width: 7, height: 7, borderRadius: '50%',
        background: C.green, boxShadow: '0 0 14px #b8e8ad55', opacity: ease(frame, 31 + i * 27, 47 + i * 27)}}/>
    </div>)}
    <div style={{position: 'absolute', top: 88, left: scan, height: 108, width: 2,
      background: 'linear-gradient(transparent,#81dfef,transparent)', opacity: 1 - ease(frame, 112, 133),
      boxShadow: '0 0 25px #81dfef99'}}/>
  </div>;
}

function InstallDiagram({frame}: {frame: number}) {
  return <div style={{position: 'absolute', inset: 0}}>
    <svg width="432" height="224" viewBox="0 0 432 224" style={{position: 'absolute', top: 20}}>
      <path d="M144 127h37q24 0 24-24V62h51M205 127h51M205 127v41q0 24 24 24h27"
        fill="none" stroke="#a99bfa" strokeWidth="2" strokeDasharray="390" strokeDashoffset={mix(frame, 390, 0, 30, 105)}/>
    </svg>
    <div style={{position: 'absolute', left: 73, top: 114}}><Logo size={67}/></div>
    {AGENTS.map((file, i) => <div key={file} style={{position: 'absolute', left: 269, top: 62 + i * 65,
      transform: `scale(${mix(ease(frame, 40 + i * 15, 62 + i * 15), .86, 1, 0, 1)})`,
      opacity: ease(frame, 40 + i * 15, 62 + i * 15)}}>
      <Logo file={file} size={42}/>
      <div style={{position: 'absolute', right: -12, bottom: -3, width: 19, height: 19, borderRadius: '50%',
        display: 'grid', placeItems: 'center', background: '#13241d', border: '1px solid #b8e8ad88'}}>
        <svg width="12" height="12" viewBox="0 0 12 12"><path d="m2 6 2.5 2.5L10 3" fill="none" stroke={C.green} strokeWidth="1.5"/></svg>
      </div>
    </div>)}
  </div>;
}

function CliDiagram({frame}: {frame: number}) {
  const typed = ease(frame, 31, 103);
  return <div style={{position: 'absolute', left: 53, top: 82, width: 326, height: 129,
    background: '#090c12', border: '1px solid #acbcda32', borderRadius: 9, overflow: 'hidden'}}>
    <div style={{height: 33, borderBottom: '1px solid #aab9d21f', display: 'flex', alignItems: 'center', paddingLeft: 14}}>
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="#7f8da7" strokeWidth="1.4"><path d="m5 6 6 6-6 6m8 0h7"/></svg>
    </div>
    <svg width="24" height="26" viewBox="0 0 24 26" style={{position: 'absolute', left: 24, top: 65}}>
      <path d="m7 5 8 8-8 8" stroke={C.cyan} strokeWidth="2" fill="none"/>
    </svg>
    <div style={{position: 'absolute', left: 66, top: 77, width: 211 * typed, height: 5,
      borderRadius: 3, background: 'linear-gradient(90deg,#aebdff 62%,#81dfef 62%)'}}/>
    <div style={{position: 'absolute', left: 71 + 211 * typed, top: 68, width: 3, height: 23,
      background: '#b5a9ff', opacity: 1 - ease(frame, 105, 131)}}/>
  </div>;
}

function HooksDiagram({frame}: {frame: number}) {
  return <div style={{position: 'absolute', inset: 0}}>
    <svg width="432" height="224" viewBox="0 0 432 224" style={{position: 'absolute', top: 20}}>
      <path d="M90 75h37q19 0 19 19v33h30M90 180h37q19 0 19-19v-34M256 127h86"
        fill="none" stroke="#7c9ebd" strokeWidth="2"/>
      <path d="M90 75h37q19 0 19 19v33h30M90 180h37q19 0 19-19v-34M256 127h86"
        fill="none" stroke={C.cyan} strokeWidth="2" strokeDasharray="330" strokeDashoffset={mix(frame, 330, 0, 42, 136)}/>
      <rect x="66" y="63" width="24" height="24" rx="6" stroke={C.violet} fill="#242039"/>
      <circle cx="78" cy="180" r="12" stroke={C.cyan} fill="#122b33"/>
      <rect x="342" y="115" width="24" height="24" rx="6" fill="#1b3027" stroke={C.green}/>
      <path d="m348 127 4 4 8-8" stroke={C.green} strokeWidth="1.6" fill="none"/>
    </svg>
    <div style={{position: 'absolute', left: 177, top: 112, width: 78, height: 68, display: 'grid', placeItems: 'center',
      border: '1px solid #aab5ff55', borderRadius: 16, background: '#151d2c',
      boxShadow: `0 0 ${ease(frame, 86, 124) * 27}px #aab5ff16`}}>
      <DecorativeGlyph kind="code" color={C.violet} size={38}/>
    </div>
  </div>;
}

function BuildPluginsBeat({frame}: {frame: number}) {
  const diagrams = [<ScanDiagram key="scan" frame={frame}/>, <InstallDiagram key="install" frame={frame}/>,
    <CliDiagram key="cli" frame={frame}/>, <HooksDiagram key="hooks" frame={frame}/>];
  return <AbsoluteFill>
    <Reveal frame={frame} duration={16} style={{position: 'absolute', left: 96, top: 138}}>
      <Eyebrow>UAP SDK + CLI</Eyebrow>
      <h1 className="headline" style={{fontSize: 90, marginTop: 27}}>Build universal plugins</h1>
      <div style={{display: 'flex', gap: 19, alignItems: 'center', marginTop: 33}}>
        <Logo size={48}/><span style={{fontSize: 37, color: C.muted}}>Create once. Connect your agents.</span>
      </div>
    </Reveal>
    <Reveal frame={frame} from={8} duration={20} style={{position: 'absolute', left: 96, top: 481, width: 1728, height: 385}}>
      <div style={{position: 'absolute', inset: 0, borderRadius: 24, border: '1px solid #c6d6ff24',
        background: 'linear-gradient(135deg,rgba(20,28,43,.8),rgba(10,14,25,.86))'}}/>
      <div style={{position: 'absolute', left: 64, right: 64, top: 147, height: 1,
        background: 'linear-gradient(90deg,#81dfef12,#aab5ff55,#81dfef12)'}}/>
      <div style={{position: 'absolute', left: mix(frame, 64, 1658, 24, 216), top: 145, width: 38, height: 4,
        borderRadius: 2, background: C.cyan, boxShadow: '0 0 22px #81dfef66', opacity: 1 - ease(frame, 216, 237)}}/>
      {FEATURES.map((title, i) => <Reveal key={title} frame={frame} from={12 + i * 6} duration={22}
        style={{position: 'absolute', left: i * 432, top: 0, width: 432, height: 385}}>
        {i > 0 && <div style={{position: 'absolute', left: 0, top: 32, bottom: 32, width: 1,
          background: 'linear-gradient(transparent,#b4c5ef22,transparent)'}}/>}
        {diagrams[i]}
        <h2 style={{position: 'absolute', left: 38, right: 33, top: 260, margin: 0,
          fontSize: 34, fontWeight: 500, lineHeight: '43px', letterSpacing: -.7}}>{title}</h2>
      </Reveal>)}
    </Reveal>
  </AbsoluteFill>;
}


export function Creators({frame}: {frame: number}) {
  const morph = ease(frame, 150, 210);
  const management = ease(frame, 180, 210);
  const exit = ease(frame, 510, 540);
  return <AbsoluteFill style={{opacity: 1 - exit, transform: `translateY(${-exit * 24}px)`}}>
    <AbsoluteFill style={{opacity: 1 - management, transform: `translateY(${-morph * 32}px)`}}>
      <BuildPluginsBeat frame={frame * 1.5}/>
    </AbsoluteFill>
    <AbsoluteFill style={{opacity: management, transform: `translateY(${(1 - management) * 32}px)`}}>
      <div style={{position: 'absolute', left: 96, top: 128}}>
        <Eyebrow>For app builders</Eyebrow>
        <h1 className="headline" style={{fontSize: 76, marginTop: 27}}>Add plugin management to your app</h1>
      </div>
      <div style={{position: 'absolute', right: 96, top: 122, padding: '10px 19px', borderRadius: 999,
        border: `1px solid ${C.amber}66`, background: '#201d25', color: C.amber, fontSize: 22}}>Integration preview</div>
      <ManagementDiagram frame={frame}/>
      <div style={{position: 'absolute', left: 96, right: 96, top: 921, textAlign: 'center',
        fontSize: 36, fontWeight: 500, color: '#d6dcef'}}>Build plugins. Power your app.</div>
    </AbsoluteFill>
  </AbsoluteFill>;
}
