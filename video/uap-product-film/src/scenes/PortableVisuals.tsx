import React, {type CSSProperties, type ReactNode} from 'react';
import {Img, staticFile} from 'remotion';
import {CLIENTS} from '../data';
import {C, DecorativeGlyph, ease, Logo} from '../visuals';
import {SignalRing} from './SceneAccents';

export const DEMO_PACKAGES = [
  {id: 'marketing-kit', name: 'marketing-kit', icon: 'logo.svg', version: '0.1.0', tint: C.violet},
  {id: 'super-designer-plugin', name: 'Web Design Kit', icon: 'logo.svg', version: '1.0.0', tint: C.cyan},
  {id: 'playwright', name: 'Playwright', icon: 'playwright.svg', version: '0.0.80', tint: C.green},
  {id: 'hubspot-crm', name: 'HubSpot', icon: 'hubspot.svg', version: '0.1.0', tint: '#ff9875'},
  {id: 'notion', name: 'Notion', icon: 'notion.svg', version: '0.1.0', tint: '#dbe2f1'},
  {id: 'figma', name: 'Figma', icon: 'figma.svg', version: '0.1.0', tint: C.violet},
  {id: 'context7', name: 'Context7', icon: 'context7.svg', version: '0.2.3', tint: C.cyan},
] as const;

// Selected lines from docs/video/evidence-r12/uap.toml and uap.lock. Ellipses
// explicitly mark omitted JSON; this is an excerpt, not a complete lock file.
export const TOML_EXCERPT = ['schema_version = 1', '', '[dependencies.marketing-kit]', 'registry = "uap"', 'distribution = "acme/marketing-kit"', 'release = "1"', '', '[targets]'];
export const LOCK_EXCERPT = ['{', '  "lock_version": 1,', '  "packages": [', '    { "version": "0.2.3",', '      …', '      "alias": "context7",', '      "source_key":', '        "directory:acme/context7",', '      …'];

export type Point = {x: number; y: number};
export type Curve = readonly [Point, Point, Point, Point];
export function curvePoint(curve: Curve, progress: number): Point {
  const t = Math.max(0, Math.min(1, progress));
  const u = 1 - t;
  return {x: u ** 3 * curve[0].x + 3 * u ** 2 * t * curve[1].x + 3 * u * t ** 2 * curve[2].x + t ** 3 * curve[3].x,
    y: u ** 3 * curve[0].y + 3 * u ** 2 * t * curve[1].y + 3 * u * t ** 2 * curve[2].y + t ** 3 * curve[3].y};
}
export function CurveLine({curve, progress, color = C.cyan, opacity = 1}: {curve: Curve; progress: number; color?: string; opacity?: number}) {
  const p = Math.max(0, Math.min(1, progress));
  const head = curvePoint(curve, p);
  // De Casteljau gives the exact prefix of this cubic at the token's parameter.
  // A dash offset uses arc length and would drift away from curvePoint().
  const lerp = (a: Point, b: Point): Point => ({x: a.x + (b.x - a.x) * p, y: a.y + (b.y - a.y) * p});
  const first = lerp(curve[0], curve[1]);
  const second = lerp(first, lerp(curve[1], curve[2]));
  return <svg width="1920" height="1080" style={{position: 'absolute', inset: 0, overflow: 'visible', pointerEvents: 'none', opacity}}>
    <path d={`M${curve[0].x} ${curve[0].y} C${first.x} ${first.y} ${second.x} ${second.y} ${head.x} ${head.y}`}
      fill="none" stroke={color} strokeOpacity=".5" strokeWidth="2"/>
    {p > 0 && p < 1 && <circle cx={head.x} cy={head.y} r="5" fill={color} style={{filter: `drop-shadow(0 0 8px ${color})`}}/>}
  </svg>;
}

export function CurvePackets({curve, progress, color = C.cyan, opacity = 1}: {curve: Curve; progress: number; color?: string; opacity?: number}) {
  if (progress <= 0 || progress >= 1 || opacity <= 0) return null;
  return <svg width="1920" height="1080" aria-hidden style={{position: 'absolute', inset: 0, overflow: 'visible', pointerEvents: 'none', opacity}}>
    {Array.from({length: 8}, (_, i) => {
      const p = Math.max(0, progress - i * .024);
      const point = curvePoint(curve, p);
      return <circle key={i} cx={point.x} cy={point.y} r={Math.max(1, 5.5 - i * .57)} fill={color}
        opacity={(1 - i / 9) * Math.min(1, p * 12)} style={i === 0 ? {filter: `drop-shadow(0 0 8px ${color})`} : undefined}/>;
    })}
  </svg>;
}

export function StatusMark({opacity = 1, size = 23}: {opacity?: number; size?: number}) {
  return <span style={{display: 'inline-flex', alignItems: 'center', justifyContent: 'center', width: size, height: size,
    border: `1px solid ${C.green}88`, background: '#14231f', color: C.green, borderRadius: '50%', opacity}}>
    <svg width={size * .62} height={size * .62} viewBox="0 0 16 16"><path d="m3 8 3 3 7-7" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round"/></svg>
  </span>;
}

export const GRAPH_NODES = [
  {packageIndex: 2, x: 715, y: 224, arrival: 52, land: 52},
  {packageIndex: 3, x: 1250, y: 44, arrival: 57, land: 57},
  {packageIndex: 4, x: 1250, y: 198, arrival: 62, land: 62},
  {packageIndex: 5, x: 1250, y: 352, arrival: 163, land: 163},
  {packageIndex: 6, x: 1250, y: 506, arrival: -20, land: 168},
] as const;
// Each batch starts together so the connector lines animate as one wave, and
// every line head lands exactly when its dependency card pops in.
const GRAPH_EDGES = [
  {from: {x: 390, y: 164}, to: {x: 715, y: 279}, start: 26, end: 52, color: C.violet},
  {from: {x: 390, y: 146}, to: {x: 1250, y: 99}, start: 26, end: 57, color: C.violet},
  {from: {x: 390, y: 185}, to: {x: 1250, y: 253}, start: 26, end: 62, color: C.violet},
  {from: {x: 390, y: 455}, to: {x: 715, y: 279}, start: 132, end: 158, color: C.cyan},
  {from: {x: 390, y: 470}, to: {x: 1250, y: 407}, start: 132, end: 163, color: C.cyan},
  {from: {x: 390, y: 490}, to: {x: 1250, y: 561}, start: 132, end: 168, color: C.cyan},
] as const;

export function DependencyGraph({frame, versions = false}: {frame: number; versions?: boolean}) {
  return <div style={{position: 'relative', width: 1728, height: 630}}>
    {GRAPH_EDGES.map((edge, i) => {
      const curve: Curve = [edge.from, {x: edge.from.x + 185, y: i === 2 ? 90 : edge.from.y}, {x: edge.to.x - 195, y: i === 2 ? 160 : edge.to.y}, edge.to];
      return <React.Fragment key={i}><CurveLine color={edge.color} progress={ease(frame, edge.start, edge.end)} curve={curve}/>
        <CurvePackets color={edge.color} progress={ease(frame, edge.start, edge.end)} curve={curve}/></React.Fragment>;
    })}
    {GRAPH_NODES.map(node => <SignalRing key={node.packageIndex} frame={frame} start={node.land}
      x={node.x + 175} y={node.y + 55} radius={85} color={DEMO_PACKAGES[node.packageIndex]!.tint} duration={26}/>)}
    <SignalRing frame={frame} start={158} x={890} y={279} radius={135} duration={35}/>
    {[0, 1].map((index) => {
      const start = index === 0 ? 0 : 92;
      const installStart = start + 8;
      const finish = index === 0 ? 84 : 172;
      const installing = frame >= installStart && frame < finish;
      const done = frame >= finish;
      const item = DEMO_PACKAGES[index]!;
      const reveal = ease(frame, start, start + 18);
      const progress = ease(frame, installStart, finish);
      const reusing = ease(frame, index === 0 ? 48 : 138, index === 0 ? 62 : 152) * (1 - ease(frame, finish - 10, finish + 4));
      return <div key={item.id} className="panel" style={{position: 'absolute', left: 0, top: 68 + index * 292, width: 390, height: 234,
        padding: 25, borderRadius: 20, opacity: reveal, transform: `translateX(${(1 - reveal) * -28}px)`}}>
        <div style={{display: 'flex', alignItems: 'center', gap: 16}}><DecorativeGlyph kind={index === 0 ? 'plugin' : 'code'} size={43} color={item.tint}/>
          <div style={{fontSize: 32, fontWeight: 600, letterSpacing: -.8}}>{item.name}</div></div>
        <div style={{color: C.muted, fontSize: 21, marginTop: 12}}>Demonstration package</div>
        <div style={{marginTop: 17, display: 'flex', alignItems: 'center', gap: 9, fontSize: 23, color: done ? C.green : item.tint}}>
          {done && <StatusMark/>}{done ? 'Installed' : installing ? 'Installing…' : 'Dependencies included'}</div>
        <div style={{marginTop: 12, height: 8, borderRadius: 4, background: '#aebdff16', overflow: 'hidden'}}>
          <div style={{height: '100%', width: `${progress * 100}%`, borderRadius: 4,
            background: done ? C.green : item.tint, boxShadow: `0 0 14px ${done ? C.green : item.tint}55`}}/></div>
        <div style={{marginTop: 11, display: 'flex', alignItems: 'center', gap: 9, fontSize: 19, color: C.cyan, opacity: reusing}}>
          <span style={{width: 7, height: 7, background: C.cyan, borderRadius: '50%'}}/>Reusing dependencies</div>
      </div>;
    })}
    {GRAPH_NODES.map(({packageIndex, x, y, arrival, land}) => {
      const item = DEMO_PACKAGES[packageIndex]!;
      const reveal = ease(frame, arrival - 2, arrival + 12);
      const installed = ease(frame, arrival + 6, arrival + 16);
      const shared = packageIndex === 2 ? ease(frame, 155, 175) : 0;
      const flash = Math.max(0, 1 - Math.abs(frame - land) / 9) * (arrival > 0 ? 1 : ease(frame, land - 6, land));
      return <div key={item.id} style={{position: 'absolute', left: x, top: y, width: 350, height: 110, borderRadius: 17,
        display: 'flex', alignItems: 'center', padding: '17px 20px', gap: 17, border: `1px solid ${shared ? `${C.cyan}88` : '#c6d6ff2c'}`,
        background: '#101624', opacity: reveal, transform: `scale(${.92 + .08 * reveal})`,
        boxShadow: `0 0 ${18 + flash * 30 + shared * 30}px ${flash > 0 ? `${item.tint}66` : shared ? '#81dfef16' : 'transparent'}`}}>
        <Logo file={item.icon} size={49}/><div><div style={{fontSize: 29, fontWeight: 500}}>{item.name}</div>
          <div style={{marginTop: 7, display: 'flex', alignItems: 'center', gap: 11, fontSize: 20, color: C.green, opacity: installed}}>
          <span>{packageIndex === 6 ? 'Already installed' : 'Installed'}</span>
          {packageIndex === 2 && <span style={{opacity: shared, padding: '3px 13px', borderRadius: 999, color: C.cyan,
            fontSize: 19, fontWeight: 700, letterSpacing: .4, border: `1px solid ${C.cyan}`, background: 'rgba(129,223,239,.16)',
            boxShadow: `0 0 ${13 + 7 * Math.sin(frame / 7)}px rgba(129,223,239,${.35 + .2 * Math.sin(frame / 7)})`}}>shared</span>}
        </div></div>
        <div style={{marginLeft: 'auto'}}><StatusMark opacity={installed}/>{versions && <div className="mono" style={{fontSize: 17, color: C.cyan, marginTop: 8}}>{item.version}</div>}</div>
      </div>;
    })}
  </div>;
}

export function AgentTargets({small = false}: {small?: boolean}) {
  return <div style={{display: 'flex', alignItems: 'center', gap: small ? 13 : 23}}>{CLIENTS.map((client) =>
    <div key={client.id} style={{display: 'flex', alignItems: 'center', gap: small ? 7 : 10}}><Logo file={client.icon} size={small ? 20 : 30}/>
      <span style={{fontSize: small ? 16 : 23, color: '#cad4e9'}}>{client.short}</span></div>)}</div>;
}

export function FileCard({kind, frame = 200, from = 0, compact = false, compactness = compact ? 1 : 0, style}: {
  kind: 'toml' | 'lock'; frame?: number; from?: number; compact?: boolean; compactness?: number; style?: CSSProperties;
}) {
  const color = kind === 'toml' ? C.violet : C.cyan;
  const lines = kind === 'toml' ? TOML_EXCERPT : LOCK_EXCERPT;
  const p = Math.max(0, Math.min(1, compactness));
  return <div style={{position: 'relative', width: 460 - p * 277, height: 462 - p * 412, borderRadius: 20 - p * 7,
    border: `1px solid ${color}${Math.round(102 * (1 - p)).toString(16).padStart(2, '0')}`, background: `rgba(16,22,36,${1 - p})`,
    boxShadow: `0 ${18 * (1 - p)}px ${45 * (1 - p)}px rgba(0,0,0,${.2 * (1 - p)})`, overflow: 'hidden', ...style}}>
    <div style={{padding: `${25 - p * 16}px ${26 - p * 9}px`, display: 'flex', alignItems: 'center', gap: 14 - p * 4,
      borderBottom: `1px solid rgba(198,214,255,${.125 * (1 - p)})`}}>
      <svg width={28 - p * 6} height={35 - p * 8} viewBox="0 0 24 30" fill="none"><path d="M3 1h12l6 6v22H3Z M15 1v7h6" stroke={color} strokeWidth="1.5"/><path d="M7 15h10M7 20h8" stroke={color} strokeOpacity=".5"/></svg>
      <span className="mono" style={{fontSize: 33 - p * 12, color}}>{`uap.${kind}`}</span>
    </div>
    <div style={{padding: `${19 * (1 - p)}px ${26 - p * 9}px 0`, color: C.muted, fontSize: 23 - p * 8,
      opacity: 1 - ease(p, 0, .45)}}>{kind === 'toml' ? 'Plugins + agents' : 'Exact versions'}</div>
    {p < 1 && <div style={{opacity: 1 - ease(p, 0, .55)}}>
      <div className="mono" style={{padding: '22px 26px', fontSize: 18, lineHeight: '27px', whiteSpace: 'pre'}}>
        {lines.map((line, i) => <div key={i} style={{color: i < 2 ? '#ced9ee' : color, opacity: ease(frame, from + i * 5, from + i * 5 + 12)}}>{line || ' '}</div>)}
      </div>
      <div style={{position: 'absolute', bottom: 21, left: 26, color: '#7d8ba5', fontSize: 17}}>Excerpt</div>
    </div>}
  </div>;
}

export function FilePair({scale = 1, style}: {scale?: number; style?: CSSProperties}) {
  return <div style={{position: 'absolute', width: 382, height: 50, display: 'flex', gap: 16,
    transform: `scale(${scale})`, transformOrigin: 'top left', ...style}}><FileCard kind="toml" compact/><FileCard kind="lock" compact/></div>;
}

export type DeviceKind = 'laptop' | 'desktop' | 'allinone';
// Photoreal device cutouts with fully transparent backgrounds. `screen` is the
// display-glass rectangle as a fraction of the asset box (calibrated per asset).
const DEVICES = {
  laptop: {file: 'device-laptop.png', w: 845, h: 559, screen: {x: .124, y: .014, w: .754, h: .728}},
  desktop: {file: 'device-desktop.png', w: 903, h: 558, screen: {x: .017, y: .014, w: .775, h: .721}},
  allinone: {file: 'device-allinone.png', w: 1264, h: 848, screen: {x: .2025, y: .1356, w: .5949, h: .5177}},
} as const;

export type DeviceGeometry = {
  imageH: number;
  glassLeft: number; glassTop: number; glassW: number; glassH: number;
  k: number; contentLeft: number; contentTop: number;
};

// Maps a fixed design box (contentW×contentH) into the glass: uniform scale,
// letterboxed horizontally. contentLeft/Top are relative to the device origin.
export function deviceGeometry(kind: DeviceKind, width: number, contentW: number, contentH: number): DeviceGeometry {
  const d = DEVICES[kind];
  const imageH = width * d.h / d.w;
  const glassLeft = width * d.screen.x;
  const glassTop = imageH * d.screen.y;
  const glassW = width * d.screen.w;
  const glassH = imageH * d.screen.h;
  const k = Math.min(glassW / contentW, glassH / contentH);
  return {imageH, glassLeft, glassTop, glassW, glassH, k,
    contentLeft: glassLeft + (glassW - contentW * k) / 2, contentTop: glassTop};
}

export function Device({children, label, style, width, height, kind, contentW, contentH}: {
  children: ReactNode; label: string; style?: CSSProperties; width: number; height: number;
  kind: DeviceKind; contentW: number; contentH: number;
}) {
  const d = DEVICES[kind];
  const g = deviceGeometry(kind, width, contentW, contentH);
  return <div style={{position: 'absolute', width, height: height + 80, ...style}}>
    <Img src={staticFile(`assets/${d.file}`)} style={{position: 'absolute', left: 0, top: 0, width, height: g.imageH, display: 'block'}}/>
    <div style={{position: 'absolute', left: g.glassLeft, top: g.glassTop, width: g.glassW, height: g.glassH,
      overflow: 'hidden', borderRadius: 8}}>
      <div style={{position: 'absolute', left: g.contentLeft - g.glassLeft, top: 0, width: contentW, height: contentH,
        transform: `scale(${g.k})`, transformOrigin: 'top left'}}>{children}</div>
    </div>
    <div style={{position: 'absolute', top: height + 34, left: 0, width: '100%', textAlign: 'center',
      color: '#b6c3db', fontSize: 28}}>{label}</div>
  </div>;
}

// Shared end/start pose for the save-to-export handoff.
export function WorkEnvironment({style, frame = 0}: {style?: CSSProperties; frame?: number}) {
  return <Device kind="laptop" label="Work computer" width={610} height={420} contentW={610} contentH={394} style={{left: 96, top: 341, ...style}}>
    <div style={{padding: '26px 28px'}}><AgentTargets/><div style={{height: 28}}/><PackageGrid pinOpacity={ease(frame, 96, 116)}/></div>
  </Device>;
}

export function PackageGrid({frame = 300, installedFrom = 0, pins = true, pinOpacity = 1, highlight = 0, dense = false}: {
  frame?: number; installedFrom?: number; pins?: boolean; pinOpacity?: number; highlight?: number; dense?: boolean;
}) {
  const pinReveal = pins ? pinOpacity : 0;
  if (dense) return <div style={{display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '6px 14px'}}>{DEMO_PACKAGES.map((item, i) => {
    const done = ease(frame, installedFrom + i * 4, installedFrom + i * 4 + 12);
    return <div key={item.id} style={{display: 'flex', alignItems: 'center', gap: 9, minWidth: 0,
      opacity: done, transform: `translateY(${(1 - done) * 10}px)`}}>
      <Logo file={item.icon} size={30}/><div style={{minWidth: 0}}><div style={{fontSize: 16, color: '#d8e2f5', whiteSpace: 'nowrap'}}>{item.name}</div>
        <div style={{height: 30 * pinReveal, overflow: 'hidden', opacity: pinReveal}}><div className="mono" style={{marginTop: 4, fontSize: 17, lineHeight: '20px', display: 'inline-block', padding: '2px 6px', borderRadius: 5,
          color: C.cyan, border: `1px solid rgba(129,223,239,${.15 + highlight * .65})`,
          background: `rgba(129,223,239,${.03 + highlight * .12})`, boxShadow: `0 0 ${highlight * 13}px #81dfef33`}}>{item.version}</div></div></div>
    </div>;
  })}</div>;
  // Wide screens: one row per package, name and pinned version spread across the full column.
  return <div style={{display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '47px 40px'}}>{DEMO_PACKAGES.map((item, i) => {
    const done = ease(frame, installedFrom + i * 4, installedFrom + i * 4 + 12);
    return <div key={item.id} style={{display: 'flex', alignItems: 'center', gap: 9, height: 30,
      opacity: done, transform: `translateY(${(1 - done) * 10}px)`}}>
      <Logo file={item.icon} size={30}/>
      <div style={{fontSize: 16, color: '#d8e2f5', whiteSpace: 'nowrap'}}>{item.name}</div>
      <div className="mono" style={{marginLeft: 'auto', fontSize: 17, lineHeight: '20px', padding: '2px 6px', borderRadius: 5,
        color: C.cyan, border: `1px solid rgba(129,223,239,${.15 + highlight * .65})`,
        background: `rgba(129,223,239,${.03 + highlight * .12})`, boxShadow: `0 0 ${highlight * 13}px #81dfef33`,
        opacity: pinReveal}}>{item.version}</div>
    </div>;
  })}</div>;
}
