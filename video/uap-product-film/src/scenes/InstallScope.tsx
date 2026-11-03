import React from 'react';
import {C} from '../visuals';

// Shared by both sides of the continuous catalog-to-terminal handoff.
export function InstallScope({opacity = 1}: {opacity?: number}) {
  return <div style={{position: 'absolute', left: 97, right: 97, bottom: 22, textAlign: 'center', opacity,
    fontSize: 24, lineHeight: 1.5, color: C.muted}}>
    <div>Installed globally by default.</div>
    <div>For Git or local packages, use <span className="mono" style={{color: C.violet,
      fontWeight: 500, whiteSpace: 'nowrap'}}>--scope project</span>.</div>
  </div>;
}
