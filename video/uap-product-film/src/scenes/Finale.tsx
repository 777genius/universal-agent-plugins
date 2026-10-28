import React from 'react';
import {AbsoluteFill} from 'remotion';
import {SITE} from '../data';
import {C, Logo} from '../visuals';

// Intentionally no frame argument: every pixel of the final slate is static.
export function FinalSlate({opacity = 1}: {opacity?: number}) {
  return <AbsoluteFill style={{opacity, background: '#070a13'}}>
    <div style={{position: 'absolute', inset: 0,
      background: 'radial-gradient(ellipse at 50% 42%,rgba(82,101,188,.17),transparent 58%)'}}/>
    <div style={{position: 'absolute', left: 872, top: 210}}><Logo size={176}/></div>
    <div style={{position: 'absolute', left: 96, top: 465, width: 1728, textAlign: 'center'}}>
      <div className="headline" style={{fontSize: 73}}>Find your next plugin</div>
      <div style={{fontSize: 65, fontWeight: 500, color: '#c6ddff', letterSpacing: -1.8, marginTop: 54}}>{SITE}</div>
      <div style={{fontSize: 27, color: C.muted, marginTop: 69}}>Universal Agent Plugins</div>
    </div>
  </AbsoluteFill>;
}
