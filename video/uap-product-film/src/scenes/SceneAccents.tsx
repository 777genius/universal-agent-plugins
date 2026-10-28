import React from 'react';
import {C, ease} from '../visuals';

// One-shot feedback, always derived from the scene's virtual frame.
export function SignalRing({frame, start, x, y, radius = 72, color = C.cyan, duration = 28}: {
  frame: number; start: number; x: number; y: number; radius?: number; color?: string; duration?: number;
}) {
  const p = ease(frame, start, start + duration);
  const opacity = ease(frame, start, start + 3) * (1 - p);
  if (frame < start || frame >= start + duration) return null;
  return <svg width={radius * 4} height={radius * 4} aria-hidden style={{position: 'absolute',
    left: x - radius * 2, top: y - radius * 2, overflow: 'visible', pointerEvents: 'none', opacity}}>
    <circle cx={radius * 2} cy={radius * 2} r={radius * (.48 + p * .88)} fill="none" stroke={color}
      strokeWidth={3 - p * 2} style={{filter: `drop-shadow(0 0 7px ${color})`}}/>
    <circle cx={radius * 2} cy={radius * 2} r={radius * (.3 + p * .7)} fill="none" stroke={color}
      strokeOpacity=".45" strokeDasharray="3 15" strokeWidth="2"/>
    {[0, 1, 2, 3].map(i => {
      const angle = (i * Math.PI / 2) + p * .6;
      const d = radius * (.6 + p * 1.12);
      return <circle key={i} cx={radius * 2 + Math.cos(angle) * d} cy={radius * 2 + Math.sin(angle) * d}
        r={2.5 * (1 - p)} fill={color}/>;
    })}
  </svg>;
}

export function SurfaceSweep({frame, start, duration = 25, color = C.cyan}: {
  frame: number; start: number; duration?: number; color?: string;
}) {
  const p = ease(frame, start, start + duration);
  if (frame < start || frame >= start + duration) return null;
  return <div aria-hidden style={{position: 'absolute', inset: 0, overflow: 'hidden', borderRadius: 'inherit', pointerEvents: 'none'}}>
    <div style={{position: 'absolute', inset: '-40% -100%', opacity: Math.sin(p * Math.PI) * .22,
      background: `linear-gradient(105deg,transparent 42%,${color} 50%,transparent 58%)`,
      transform: `translateX(${-34 + p * 68}%)`}}/>
  </div>;
}
