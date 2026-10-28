import React, {type CSSProperties, type ReactNode} from 'react';
import {AbsoluteFill, Easing, Img, interpolate, spring, staticFile} from 'remotion';
import {FPS} from './data';

export const C = {
  text: '#f1f4ff', muted: '#9da9c2', cyan: '#81dfef',
  violet: '#b5a9ff', green: '#b8e8ad', amber: '#edc68d', blue: '#a6bdff',
};
const clamp = {extrapolateLeft: 'clamp', extrapolateRight: 'clamp'} as const;
export const mix = (f: number, a: number, b: number, start = 0, end = 24) =>
  interpolate(f, [start, end], [a, b], clamp);
export const ease = (f: number, start: number, end: number) =>
  interpolate(f, [start, end], [0, 1], {...clamp, easing: Easing.bezier(.2, .75, .2, 1)});
export const enter = (f: number, start = 0, duration = 28): number => {
  if (f <= start) return 0;
  if (f >= start + duration) return 1;
  return spring({frame: f - start, fps: FPS, config: {damping: 22, stiffness: 120, mass: .8}, durationInFrames: duration});
};

export function TypedCommand({frame, text, start, duration = 30}: {frame: number; text: string; start: number; duration?: number}) {
  const progress = duration > 0 ? Math.max(0, Math.min(1, (frame - start) / duration)) : 1;
  const shown = text.slice(0, Math.round(progress * text.length));
  const caret = shown.length < text.length || Math.floor(frame / 15) % 2 === 0;
  // A single inline box prevents parent flex gaps from separating the text and caret.
  return <span style={{display: 'inline-flex', alignItems: 'center', whiteSpace: 'pre', lineHeight: 1.2,
    verticalAlign: 'middle'}}>
    <span>{shown}</span><span style={{display: 'inline-block', flexShrink: 0, width: '.55em', height: '.9em', background: C.cyan,
      marginLeft: '.08em', transform: 'translateY(.04em)', opacity: caret ? 1 : 0}}/>
  </span>;
}

export function Background({frame, still = false, hue = 0, energy = 0}: {frame: number; still?: boolean; hue?: number; energy?: number}) {
  const f = still ? 0 : frame;
  const boost = still ? 0 : energy;
  return <AbsoluteFill style={{background: '#070910', overflow: 'hidden'}}>
    <div style={{position: 'absolute', inset: 0, filter: `hue-rotate(${still ? 0 : hue}deg)`}}>
      <div style={{position: 'absolute', inset: -360,
        background: 'radial-gradient(ellipse at 24% 26%,rgba(118,60,213,.28),transparent 46%),radial-gradient(ellipse at 80% 70%,rgba(0,196,219,.17),transparent 47%)',
        transform: `translate(${Math.sin(f / 110) * 130 * (1 + boost * .8)}px,${Math.cos(f / 150) * 70 * (1 + boost * .8)}px) rotate(${Math.sin(f / 180) * 13}deg) scale(${1.02 + Math.sin(f / 140) * .06 + boost * .06})`}}/>
      <div style={{position: 'absolute', inset: -200, opacity: .55 + Math.sin(f / 100) * .13 + boost * .22,
        background: 'radial-gradient(ellipse at 65% 20%,rgba(76,76,206,.19),transparent 42%),radial-gradient(ellipse at 35% 84%,rgba(125,46,182,.12),transparent 42%)',
        transform: `translate(${Math.cos(f / 170) * 95 * (1 + boost)}px,${Math.sin(f / 120) * 80 * (1 + boost)}px) scale(${1 + boost * .09})`}}/>
      {boost > .01 && <div style={{position: 'absolute', inset: -140, opacity: boost * .18,
        background: `radial-gradient(ellipse at ${38 + Math.sin(f / 90) * 22}% ${44 + Math.cos(f / 120) * 18}%,rgba(129,223,239,.25),transparent 52%)`}}/>}
    </div>
    <div style={{position: 'absolute', inset: 0,
      background: 'radial-gradient(ellipse at 50% 42%,transparent 35%,rgba(0,0,0,.28) 100%)'}}/>
  </AbsoluteFill>;
}

export function Logo({file = 'logo.svg', size = 88, style}: {file?: string; size?: number; style?: CSSProperties}) {
  return <Img src={staticFile(`assets/${file}`)} style={{width: size, height: size,
    objectFit: 'contain', flexShrink: 0, ...style}}/>;
}

export function Eyebrow({children, color = C.cyan}: {children: ReactNode; color?: string}) {
  return <div className="micro" style={{color}}>{children}</div>;
}

export function Pill({children, active = false, color = C.violet, style}: {
  children: ReactNode; active?: boolean; color?: string; style?: CSSProperties;
}) {
  return <div style={{display: 'inline-flex', alignItems: 'center', gap: 10, borderRadius: 999,
    border: `1px solid ${active ? color : 'rgba(182,196,230,.20)'}`,
    padding: '10px 19px', fontSize: 25, fontWeight: 500, whiteSpace: 'nowrap',
    color: active ? color : '#c7d0e4', background: active ? `${color}14` : 'rgba(16,23,39,.7)', ...style}}>{children}</div>;
}

export function Reveal({frame, from = 0, children, style, distance = 32, duration = 28}: {
  frame: number; from?: number; children: ReactNode; style?: CSSProperties; distance?: number; duration?: number;
}) {
  const p = ease(frame, from, from + duration);
  const opacity = typeof style?.opacity === 'number' ? style.opacity : 1;
  const transform = style?.transform && style.transform !== 'none' ? `${style.transform} ` : '';
  // Caller fades compose with the reveal rather than replacing its first frames.
  return <div style={{...style, opacity: p * opacity,
    transform: `${transform}translateY(${(1 - p) * distance}px)`}}>{children}</div>;
}

export function TerminalChrome(_props: {title?: string} = {}) {
  return <div style={{height: 72, borderBottom: '1px solid rgba(188,204,238,.10)',
    display: 'flex', alignItems: 'center', padding: '0 30px', gap: 11}}>
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="#7f8da7" strokeWidth="1.4" strokeLinecap="round" strokeLinejoin="round">
      <rect x="3" y="5" width="18" height="14" rx="2"/><path d="m7 9 3 3-3 3m6 0h4"/>
    </svg>
    <div className="mono" style={{fontSize: 20, color: '#7f8da7'}}>Terminal</div>
  </div>;
}

// Retained as a no-op for existing scene call sites; the owner removed this overlay.
export function FlowLabel(_props: {style?: CSSProperties} = {}) {
  return null;
}

export function Check({selected, size = 35, tint = C.green}: {selected: boolean; size?: number; tint?: string}) {
  return <div style={{width: size, height: size, borderRadius: 7,
    border: `2px solid ${selected ? tint : '#66718b'}`, background: selected ? `${tint}17` : 'transparent',
    display: 'flex', alignItems: 'center', justifyContent: 'center', flexShrink: 0}}>
    {selected && <svg width={size - 9} height={size - 9} viewBox="0 0 24 24">
      <path d="m4 12 5 5 11-11" fill="none" stroke={tint} strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round"/>
    </svg>}
  </div>;
}

export function Pointer({x, y, pressed = false, opacity = 1}: {x: number; y: number; pressed?: boolean; opacity?: number}) {
  return <div style={{position: 'absolute', left: x, top: y, zIndex: 100,
    opacity, transform: `scale(${pressed ? .88 : 1})`, transformOrigin: '4px 3px',
    filter: 'drop-shadow(0 3px 6px rgba(0,0,0,.5))'}}>
    <svg width="39" height="44" viewBox="0 0 39 44">
      <path d="M4 3v31l8-8 8 15 7-4-8-14 13-2Z" fill="#f4f7ff" stroke="#101726" strokeWidth="2" strokeLinejoin="round"/>
    </svg>
  </div>;
}

export function PluginTile({frame, size = 170, x = 0, y = 0, label = false, rotation = 0}: {
  frame: number; size?: number; x?: number; y?: number; label?: boolean; rotation?: number;
}) {
  const p = enter(frame, 0, 32);
  return <div style={{position: 'absolute', left: x, top: y,
    width: size, height: size, opacity: mix(frame, 0, 1, 0, 10),
    transform: `perspective(1100px) rotateY(${rotation + (1 - p) * -16}deg) rotateX(${(1 - p) * 10}deg) scale(${.78 + .22 * p})`,
    filter: 'drop-shadow(0 24px 44px rgba(61,113,242,.23))'}}>
    <Logo size={size}/>
    {label && <div style={{position: 'absolute', bottom: -52, textAlign: 'center',
      width: '100%', fontSize: 27, color: C.muted}}>Portable by design</div>}
  </div>;
}

export function DecorativeGlyph({kind = 'plugin', size = 46, color = C.cyan}: {
  kind?: 'plugin' | 'search' | 'arrow' | 'code' | 'webhook' | 'star' | 'speaker'; size?: number; color?: string;
}) {
  const paths = {
    plugin: 'M8 5h8v4h4v8h-4v4H8v-4H4V9h4Z M10 2v3m4-3v3m-4 16v2m4-2v2',
    search: 'M16.5 16.5 22 22 M18 10a8 8 0 1 1-16 0 8 8 0 0 1 16 0Z',
    arrow: 'M3 12h17 M14 5l7 7-7 7',
    code: 'm8 5-7 7 7 7m8-14 7 7-7 7m-3-17-3 20',
    webhook: 'M4 6h16v12H4Z M4 6l8 7 8-7',
    star: 'm12 2 3 6 7 1-5 5 1 7-6-3-6 3 1-7-5-5 7-1Z',
    speaker: 'M3 9h4l5-5v16l-5-5H3Z M16 8c3 2 3 6 0 8m3-11c5 4 5 10 0 14',
  };
  return <svg width={size} height={size} viewBox="0 0 24 24" fill="none">
    <path d={paths[kind]} stroke={color} strokeWidth="1.4" strokeLinecap="round" strokeLinejoin="round"/>
  </svg>;
}
