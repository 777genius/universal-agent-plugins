import React, {type CSSProperties} from 'react';
import {ECOSYSTEM} from './data';
import {C, ease, enter, Logo} from './visuals';

// Literal HeroAgentField.vue layer hierarchy and hero-agent-field.scss geometry.
// Animation is frame-derived so every render is deterministic.
export function AgentOrbit({frame}: {frame: number}) {
  const orbit = frame * .42;
  const tilt = Math.sin(frame / 150) * 9;
  const reveal = ease(frame, 0, 38);
  return <div className="hero-agent-field hero-agent-field--active film-orbit">
    <div className="hero-agent-field__plane" style={{
      transform: `rotateX(${36 - tilt}deg) rotateY(${-28 + tilt}deg) rotateZ(${-12 + tilt * .5}deg)`,
      scale: 1.035 * (.98 + .02 * Math.sin(frame / 180 * Math.PI) ** 2) * (.83 + .17 * reveal),
    }}>
      <svg width="720" height="720" style={{position: 'absolute', inset: 0, overflow: 'visible', opacity: .5}}>
        {ECOSYSTEM.map((client, index) => {
          const a = (index * 360 / ECOSYSTEM.length + orbit - 90) * Math.PI / 180;
          const p = ease(frame, 9 + index * 1.4, 35 + index * 1.4);
          return <path key={client.name} d={`M360 360L${360 + Math.cos(a) * 324} ${360 + Math.sin(a) * 324}`}
            fill="none" stroke={index % 2 ? C.violet : C.cyan} strokeWidth="1" strokeOpacity={p * .43}
            pathLength="1" strokeDasharray="1" strokeDashoffset={1 - p}/>;
        })}
        <circle cx="360" cy="360" r={105 + ease(frame, 12, 70) * 145} fill="none" stroke={C.cyan}
          strokeWidth="2" opacity={ease(frame, 10, 15) * (1 - ease(frame, 25, 70)) * .65}/>
      </svg>
      <div style={{position: 'absolute', inset: '17%', border: '1px dashed #b5a9ff45', borderRadius: '50%',
        transform: `translateZ(-36px) rotateZ(${-frame * .18}deg)`, opacity: reveal,
        boxShadow: '0 0 45px #81dfef0a, inset 0 0 35px #b5a9ff0c'}}/>
      <div className="hero-agent-field__track">
        <div className="hero-agent-field__orbit" style={{transform: `rotate(${orbit}deg)`}}>
          {ECOSYSTEM.map((client, index) => <span key={client.name} className="hero-agent-field__spoke"
            style={{'--angle': `${index * 360 / ECOSYSTEM.length}deg`} as CSSProperties}>
            <span className="hero-agent-field__node">
              <span className="hero-agent-field__rotor" style={{opacity: ease(frame, index * 1.4, 18 + index * 1.4),
                transform: `rotate(${-orbit}deg) translateZ(${(1 - ease(frame, index * 1.4, 28 + index * 1.4)) * 64}px) scale(${.35 + .65 * enter(frame, index * 1.4, 28)})`}}>
                {[1, 2, 3, 4].map((depth) => <span key={depth} className="hero-agent-field__rim"
                  style={{transform: `translateZ(${-depth * 1.5}px)`}}/>)}
                <span className={`hero-agent-field__face${['windsurf-dark.svg', 'opencode-dark.svg', 'cline-dark.svg'].includes(client.icon) ? ' hero-agent-field__face--dark' : ''}`}><Logo file={client.icon} size={30}/></span>
              </span>
            </span>
          </span>)}
        </div>
      </div>
      <span className="hero-agent-field__hub" style={{opacity: ease(frame, 2, 15),
        transform: `translate(-50%,-50%) translateZ(${12 + (1 - reveal) * 55}px) rotateY(${(1 - reveal) * -55}deg) scale(${.6 + .4 * enter(frame, 0, 34)})`,
        boxShadow: `0 0 ${36 + Math.sin(frame / 22) * 9}px #81dfef22`}}><Logo file="landing-icon.svg" size={76}/></span>
    </div>
  </div>;
}
