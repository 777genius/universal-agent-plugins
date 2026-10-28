import React from 'react';
import {AbsoluteFill} from 'remotion';
import {HERO_COMMAND} from '../data';
import {CATALOG, CatalogCard, CatalogSelect, CatalogTabs} from '../CatalogPrimitives';
import {C, DecorativeGlyph, ease, Eyebrow, FlowLabel, Logo, mix, Pointer, Reveal, TerminalChrome, TypedCommand} from '../visuals';

import {InstallScope} from './InstallScope';
import {SignalRing, SurfaceSweep} from './SceneAccents';

export function Discover({frame}: {frame: number}) {
  const menuOpen = frame >= 57 && frame < 108;
  const selected = frame >= 91;
  const filtered = ease(frame, 152, 176);
  const expanded = ease(frame, 246, 316);
  const surroundings = 1 - ease(frame, 246, 282);
  const query = 'marketing-kit'.slice(0, Math.floor(mix(frame, 0, 13, 119, 146)));
  const cardCopy = 1 - ease(frame, 251, 273);
  const command = ease(frame, 277, 284);
  const hint = ease(frame, 330, 350);
  return <AbsoluteFill>
    <div style={{opacity: surroundings}}>
      <div className="mono" style={{position: 'absolute', left: 1110, top: 57, width: 714, height: 53,
        color: '#b5bfd4', fontSize: 24, display: 'flex', alignItems: 'center', justifyContent: 'flex-end'}}>universal-agent-plugins.com</div>
      <Reveal frame={frame} duration={16} style={{position: 'absolute', left: 96, top: 57, display: 'flex', gap: 20, alignItems: 'center'}}>
        <Logo size={63}/><Eyebrow>Plugin directory</Eyebrow>
      </Reveal>
      <Reveal frame={frame} from={5} duration={16} style={{position: 'absolute', left: 96, top: 147}}>
        <div style={{display: 'flex', alignItems: 'center', gap: 32}}>
          <h1 className="headline" style={{fontSize: 70}}>Find your</h1>
          <CatalogTabs fontSize={70}/>
        </div>
        <div style={{display: 'flex', gap: 24, alignItems: 'center', marginTop: 18}}>
          <div style={{fontSize: 30, fontWeight: 600}}>1,500+ plugins</div>
          <div style={{fontSize: 26, color: C.muted}}>Reviewed + community</div>
        </div>
      </Reveal>
      <Reveal frame={frame} from={9} duration={16} style={{position: 'absolute', left: 96, top: 352, width: 1728}}>
        <div className="catalog-controls" style={{display: 'flex', gap: 20}}>
          <div className="search-field" style={{width: 790, flexShrink: 0}}>
            <DecorativeGlyph kind="search" size={29} color={C.muted}/>
            <div style={{display: 'flex', alignItems: 'center'}}>
              {frame > 119 && frame < 150
                ? <TypedCommand frame={frame} start={119} duration={27} text="marketing-kit"/>
                : <span style={{color: query ? C.text : C.muted}}>{query || 'Search plugins, authors, capabilities…'}</span>}
            </div>
          </div>
          <div style={{width: 285}}><CatalogSelect label="All categories" icon="category" value={selected ? 'Marketing' : 'All'} open={menuOpen}/></div>
          <div style={{width: 285}}><CatalogSelect label="All agents" icon="agent" value="All"/></div>
          <div style={{width: 285}}><CatalogSelect label="All sources" icon="source" value="All"/></div>
        </div>
      </Reveal>
      {CATALOG.slice(1).map((plugin, i) => <Reveal key={plugin.name} frame={frame} from={16 + i * 2} duration={24} distance={24}
        style={{position: 'absolute', left: 96 + ((i + 1) % 3) * 584, top: 483 + Math.floor((i + 1) / 3) * 276,
          width: 560, opacity: (1 - filtered) * (i < 3 ? 1 : 1 - ease(frame, 91, 108)),
          transformOrigin: 'center top', transform: `translateY(${-filtered * 12}px) perspective(1400px) rotateX(${(1 - ease(frame, 16 + i * 2, 40 + i * 2)) * 13}deg)`}}><CatalogCard plugin={plugin}/></Reveal>)}
      {menuOpen && <div className="app-select__content" style={{position: 'absolute', left: 906, top: 431, width: 285, zIndex: 30,
        opacity: ease(frame, 57, 65) * (1 - ease(frame, 100, 108)),
        transform: `translateY(${(1 - ease(frame, 57, 67)) * -7 - ease(frame, 100, 108) * 5}px)`}}>
        <div className="app-select__viewport">{['All categories', 'Marketing', 'Design', 'Development'].map((option) =>
          <div key={option} className="app-select__item" data-highlighted={option === 'Marketing' && frame >= 82 ? '' : undefined}
            style={{color: option === 'Marketing' && selected ? C.cyan : undefined}}>{option}
            {option === 'Marketing' && selected && <span className="app-select__indicator">✓</span>}</div>)}</div>
      </div>}
    </div>
    <Reveal frame={frame} from={16} duration={24} distance={24} style={{position: 'absolute', left: 96,
      top: mix(expanded, 483, 384, 0, 1), width: mix(expanded, 560, 1728, 0, 1),
      height: mix(expanded, 248, 388, 0, 1), overflow: 'hidden', borderRadius: mix(expanded, 20, 6, 0, 1),
      background: `rgba(9,12,18,${expanded})`, borderStyle: 'solid', borderWidth: expanded,
      borderColor: 'rgba(198,214,255,.18)', boxShadow: `0 20px 70px rgba(0,0,0,${expanded * 2 / 15})`}}>
      <div style={{opacity: cardCopy, position: 'absolute', inset: 0}}>
        <CatalogCard plugin={CATALOG[0]} pressProgress={ease(frame, 226, 230) * (1 - ease(frame, 235, 246))}/>
        <SurfaceSweep frame={frame} start={178} duration={38}/>
      </div>
      <div style={{opacity: ease(frame, 265, 294)}}><TerminalChrome/></div>
      <div className="mono" style={{position: 'absolute', left: 49, top: 122, fontSize: 47, letterSpacing: -1.1,
        whiteSpace: 'nowrap', display: 'flex', alignItems: 'baseline', gap: 23, opacity: command}}>
        <span style={{color: C.cyan}}>$</span><span><TypedCommand frame={frame} start={277} duration={78} text={HERO_COMMAND}/></span>
      </div>
      <InstallScope opacity={ease(frame, 320, 345)}/>
    </Reveal>
    <div style={{position: 'absolute', left: 96, top: 119, opacity: ease(frame, 282, 316)}}>
      <Eyebrow>From discovery to your agents</Eyebrow>
      <h1 className="headline" style={{fontSize: 98, marginTop: 25}}>One command</h1>
    </div>
    <div aria-hidden style={{position: 'absolute', inset: 0, pointerEvents: 'none',
      opacity: ease(frame, 38, 48) * (1 - ease(frame, 238, 254)),
      background: `radial-gradient(circle 185px at ${cursorPoint(frame).x}px ${cursorPoint(frame).y}px,#81dfef16,transparent 75%)`}}/>
    <SignalRing frame={frame} start={57} x={1070} y={392} radius={40} duration={18}/>
    <SignalRing frame={frame} start={91} x={1070} y={517} radius={36} duration={18} color={C.violet}/>
    <SignalRing frame={frame} start={230} x={457} y={686} radius={66} duration={24}/>
    {frame >= 38 && frame < 254 && <Pointer x={cursorPoint(frame).x} y={cursorPoint(frame).y}
      pressed={(frame >= 57 && frame < 63) || (frame >= 91 && frame < 98) || (frame >= 119 && frame < 123) || (frame >= 230 && frame < 241)}
      opacity={mix(frame, 1, 0, 244, 254)}/>}
    <FlowLabel style={{opacity: hint}}/>
  </AbsoluteFill>;
}

// One continuous path through filter, search, and the actual Install button.
const CURSOR_PATH = [
  [38, 1249, 625], [57, 1070, 392], [69, 1070, 392], [86, 1070, 517],
  [98, 1070, 517], [119, 551, 388], [148, 551, 388], [190, 822, 635],
  [230, 457, 686], [254, 457, 686],
] as const;
function cursorPoint(frame: number): {x: number; y: number} {
  for (let i = 1; i < CURSOR_PATH.length; i++) {
    const previous = CURSOR_PATH[i - 1]!;
    const next = CURSOR_PATH[i]!;
    if (frame <= next[0]) {
      const progress = ease(frame, previous[0], next[0]);
      return {x: mix(progress, previous[1], next[1], 0, 1), y: mix(progress, previous[2], next[2], 0, 1)};
    }
  }
  return {x: 457, y: 686};
}
