import React, {type CSSProperties} from 'react';
import {ECOSYSTEM} from './data';
import {Logo} from './visuals';

// Literal HeroAgentField.vue layer hierarchy and hero-agent-field.scss geometry.
// Animation is frame-derived so every render is deterministic.
export function AgentOrbit({frame}: {frame: number}) {
  const orbit = frame * .42;
  const tilt = Math.sin(frame / 150) * 9;
  return <div className="hero-agent-field hero-agent-field--active film-orbit">
    <div className="hero-agent-field__plane" style={{
      transform: `rotateX(${36 - tilt}deg) rotateY(${-28 + tilt}deg) rotateZ(${-12 + tilt * .5}deg)`,
      scale: 1.035 * (.98 + .02 * Math.sin(frame / 180 * Math.PI) ** 2),
    }}>
      <div className="hero-agent-field__track">
        <div className="hero-agent-field__orbit" style={{transform: `rotate(${orbit}deg)`}}>
          {ECOSYSTEM.map((client, index) => <span key={client.name} className="hero-agent-field__spoke"
            style={{'--angle': `${index * 360 / ECOSYSTEM.length}deg`} as CSSProperties}>
            <span className="hero-agent-field__node">
              <span className="hero-agent-field__rotor" style={{transform: `rotate(${-orbit}deg)`}}>
                {[1, 2, 3, 4].map((depth) => <span key={depth} className="hero-agent-field__rim"
                  style={{transform: `translateZ(${-depth * 1.5}px)`}}/>)}
                <span className={`hero-agent-field__face${['windsurf-dark.svg', 'opencode-dark.svg', 'cline-dark.svg'].includes(client.icon) ? ' hero-agent-field__face--dark' : ''}`}><Logo file={client.icon} size={30}/></span>
              </span>
            </span>
          </span>)}
        </div>
      </div>
      <span className="hero-agent-field__hub"><Logo file="landing-icon.svg" size={76}/></span>
    </div>
  </div>;
}
