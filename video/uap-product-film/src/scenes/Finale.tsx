import React from 'react';
import {AbsoluteFill} from 'remotion';
import {ECOSYSTEM, SITE} from '../data';
import {Logo} from '../visuals';

// URL types once; the completed slate holds still for at least 90 frames.
export function FinalSlate({opacity = 1, frame = -1}: {opacity?: number; frame?: number}) {
  const count = Math.max(0, Math.min(SITE.length, Math.floor((frame - 6) / 36 * SITE.length)));
  const typing = frame >= 6 && frame < 42;
  const logos = ECOSYSTEM.filter((client, index) =>
    ECOSYSTEM.findIndex(candidate => candidate.icon === client.icon) === index);
  const logoOpacity = Math.max(0, Math.min(1, (frame - 34) / 18));
  return <AbsoluteFill style={{opacity, background: '#070a13'}}>
    <div style={{position: 'absolute', inset: 0,
      background: 'radial-gradient(ellipse at 50% 42%,rgba(82,101,188,.17),transparent 58%)'}}/>
    <div style={{position: 'absolute', left: 872, top: 210}}><Logo size={176}/></div>
    <div style={{position: 'absolute', left: 96, top: 465, width: 1728, textAlign: 'center'}}>
      <div className="headline" style={{fontSize: 73}}>Find your next plugin</div>
      <div style={{fontSize: 65, fontWeight: 500, color: '#c6ddff', letterSpacing: -1.8, marginTop: 54}}><span style={{position: 'relative', display: 'inline-block'}}>
        <span style={{visibility: 'hidden'}}>{SITE}</span>
        <span style={{position: 'absolute', left: 0, top: 0, whiteSpace: 'nowrap'}}>{SITE.slice(0, count)}
          {typing && <span style={{display: 'inline-block', width: 3, height: '.9em', marginLeft: 5, background: '#81dfef', verticalAlign: '-.08em'}}/>}
        </span>
      </span></div>
    </div>
    <div style={{position: 'absolute', top: 738, left: 529, width: 862, display: 'flex', flexWrap: 'wrap',
      justifyContent: 'center', columnGap: 18, rowGap: 14, opacity: logoOpacity}}>
      {logos.map(client => <div key={client.name} title={client.name} style={{width: 70, height: 70,
        borderRadius: 20, display: 'flex', alignItems: 'center', justifyContent: 'center',
        background: client.icon.endsWith('-dark.svg') ? '#202a3a' : 'rgba(225,235,255,.94)', boxShadow: '0 6px 22px #0004'}}>
        <Logo file={client.icon} size={43}/>
      </div>)}
    </div>
  </AbsoluteFill>;
}
