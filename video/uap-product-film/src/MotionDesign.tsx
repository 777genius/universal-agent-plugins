import React, {type ReactNode} from 'react';
import {AbsoluteFill, interpolate, random} from 'remotion';
import {type SceneId} from './data';
import {ease, C} from './visuals';
import {type SceneTiming} from './timing';

// Frame-based photography: no clocks, CSS animations or mutable random seeds.
// UI scenes remain locked; only spacious overview shots receive camera travel.
const CAMERA = new Set<SceneId>(['ecosystem', 'discover', 'dependencies', 'creators']);
export function SceneCamera({children, timing, frame}: {children: ReactNode; timing: SceneTiming; frame: number}) {
  if (!CAMERA.has(timing.id)) return <>{children}</>;
  const progress = ease(frame, 0, timing.duration - 1);
  const intro = 1 - ease(frame, 0, 20);
  return <AbsoluteFill style={{transform: `translateY(${intro * 7 - progress * 3}px) scale(${.988 + progress * .012})`, transformOrigin: '50% 48%'}}>{children}</AbsoluteFill>;
}

export function Atmosphere({frame}: {frame: number}) {
  return <AbsoluteFill style={{pointerEvents: 'none', overflow: 'hidden'}}>
    <div style={{position: 'absolute', left: -220, right: -220, top: 700, height: 900,
      transform: `perspective(800px) rotateX(65deg) translateY(${frame % 90}px)`, transformOrigin: '50% 0', opacity: .12,
      backgroundImage: 'linear-gradient(#81dfef20 1px, transparent 1px),linear-gradient(90deg,#b5a9ff20 1px,transparent 1px)',
      backgroundSize: '90px 90px', maskImage: 'linear-gradient(transparent,black 20%,transparent 65%)'}}/>
    {Array.from({length: 20}, (_, i) => {
      const x = random(`dust-x-${i}`) * 1920;
      const y = (random(`dust-y-${i}`) * 1080 - frame * (.08 + random(`dust-speed-${i}`) * .08) + 2160) % 1080;
      return <div key={i} style={{position: 'absolute', left: x, top: y, width: i % 4 === 0 ? 3 : 2, height: i % 4 === 0 ? 3 : 2,
        borderRadius: '50%', background: i % 2 ? C.cyan : C.violet, opacity: .12 + .1 * Math.sin(frame / 50 + i), boxShadow: '0 0 8px #81dfef44'}}/>;
    })}
  </AbsoluteFill>;
}

const CUTS = new Set<SceneId>(['discover', 'dependencies', 'restore', 'creators']);
export function EditorialTransitions({frame, schedule}: {frame: number; schedule: readonly SceneTiming[]}) {
  const cut = schedule.find(s => CUTS.has(s.id) && frame >= s.from - 9 && frame < s.from + 12);
  if (!cut) return null;
  const p = (frame - cut.from + 9) / 20;
  const peak = Math.sin(Math.PI * p);
  const x = interpolate(p, [0, 1], [-800, 2500]);
  return <AbsoluteFill style={{pointerEvents: 'none', overflow: 'hidden'}}>
    <div style={{position: 'absolute', top: -600, bottom: -600, left: x, width: 230, transform: 'rotate(24deg)',
      background: 'linear-gradient(90deg,transparent,#81dfef12 25%,#c7c1ff33 55%,transparent)', filter: 'blur(22px)', opacity: peak * .7}}/>
    <div style={{position: 'absolute', inset: 0, opacity: peak * .07,
      background: 'radial-gradient(ellipse at 74% 30%,#b5a9ff,transparent 65%)'}}/>
    <div style={{position: 'absolute', left: 96, right: 96, bottom: 35, height: 1,
      background: 'linear-gradient(90deg,transparent,#81dfefbb,#b5a9ff55,transparent)', transform: `scaleX(${peak})`, opacity: peak * .7}}/>
  </AbsoluteFill>;
}
