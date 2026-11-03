import React from 'react';
import {AbsoluteFill} from 'remotion';
import {CatalogTabs} from '../CatalogPrimitives';
import {C, Check, DecorativeGlyph, ease, Eyebrow, Logo, mix, Pointer, Reveal, TerminalChrome, TypedCommand} from '../visuals';
import {SignalRing, SurfaceSweep} from './SceneAccents';

const PLUGIN_ROWS = [
  {name: 'marketing-kit', icon: 'uap-logo-v34.svg'},
  {name: 'HubSpot', icon: 'hubspot.svg'},
  {name: 'Notion', icon: 'notion.svg'},
  {name: 'Figma', icon: 'figma.svg'},
] as const;
const SKILL_ROWS = [
  {name: 'frontend-design', source: 'github.com/anthropics/skills'},
  {name: 'webapp-testing', source: 'github.com/anthropics/skills'},
  {name: 'pdf', source: 'github.com/anthropics/skills'},
  {name: 'xlsx', source: 'github.com/anthropics/skills'},
] as const;
const SOURCE_CHIPS = ['GitHub repo', 'Folder URL', 'SKILL.md URL', 'Website index'] as const;

function SkillRows({frame}: {frame: number}) {
  return <div style={{display: 'flex', flexDirection: 'column', gap: 15}}>
    {SKILL_ROWS.map((skill, i) => {
      const shown = ease(frame, 66 + i * 8, 82 + i * 8);
      return <div key={skill.name} style={{display: 'flex', alignItems: 'center', gap: 16, height: 58,
        opacity: shown, transform: `translateY(${(1 - shown) * 12}px)`}}>
        <DecorativeGlyph kind="code" size={30} color={C.violet}/>
        <div style={{fontSize: 27, color: C.text}}>{skill.name}</div>
        <div className="mono" style={{fontSize: 18, color: C.violet, padding: '3px 10px', borderRadius: 6,
          border: '1px solid rgba(169,155,250,.35)'}}>SKILL.md</div>
        <div className="mono" style={{marginLeft: 'auto', fontSize: 19, color: C.muted}}>{skill.source}</div>
      </div>;
    })}
  </div>;
}

export function InstallSkills({frame}: {frame: number}) {
  const tabSwitch = ease(frame, 56, 64);
  const pluginRows = 1 - tabSwitch;
  const inputTyped = 112;
  const complete = ease(frame, 250, 257) * (1 - ease(frame, 272, 295));
  return <AbsoluteFill>
    <Reveal frame={frame} duration={18} style={{position: 'absolute', left: 96, top: 78}}>
      <Eyebrow>Skills, too</Eyebrow>
      <h1 className="headline" style={{fontSize: 78, marginTop: 25}}>Install skills, not just plugins</h1>
    </Reveal>

    <Reveal frame={frame} from={20} duration={22} style={{position: 'absolute', left: 96, top: 300, width: 1080}}>
      <div style={{marginBottom: 22}}><CatalogTabs skills={tabSwitch}/></div>
      <div className="catalog-controls" style={{display: 'flex', gap: 20, marginBottom: 26}}>
        <div className="search-field" style={{width: 560, flexShrink: 0}}>
          <DecorativeGlyph kind="search" size={29} color={C.muted}/>
          <span style={{color: C.muted}}>{frame < 60 ? 'Search plugins…' : 'Search skills…'}</span>
        </div>
        <div className="mono" style={{marginLeft: 'auto', alignSelf: 'center', fontSize: 21, color: C.muted}}>
          universal-agent-plugins.com</div>
      </div>
      <div style={{position: 'relative', height: 264}}>
        <div style={{position: 'absolute', inset: 0, opacity: pluginRows}}>
          {PLUGIN_ROWS.map((plugin, i) => <div key={plugin.name} style={{display: 'flex', alignItems: 'center', gap: 16, height: 58,
            opacity: ease(frame, 34 + i * 7, 50 + i * 7)}}>
            <Logo file={plugin.icon} size={30}/>
            <div style={{fontSize: 27, color: C.text}}>{plugin.name}</div>
          </div>)}
        </div>
        <SkillRows frame={frame}/>
      </div>
    </Reveal>

    <Reveal frame={frame} from={100} duration={20} style={{position: 'absolute', left: 1250, top: 300, width: 574}}>
      <div style={{fontSize: 26, color: '#c5cee2'}}>Or enter a source</div>
      <div style={{marginTop: 20, height: 76, display: 'flex', alignItems: 'center', padding: '0 22px',
        border: '1px solid #c6d6ff2e', background: '#090c12', borderRadius: 7}}>
        <div className="mono" style={{fontSize: 26, whiteSpace: 'nowrap'}}>
          <TypedCommand frame={frame} start={inputTyped} duration={52} text="github.com/anthropics/skills"/>
        </div>
      </div>
      <div style={{display: 'flex', flexWrap: 'wrap', gap: 12, marginTop: 22}}>
        {SOURCE_CHIPS.map((chip, i) => <div key={chip} style={{fontSize: 21, color: C.cyan, padding: '7px 18px', flex: '0 0 calc(50% - 6px)', textAlign: 'center',
          borderRadius: 999, border: '1px solid rgba(129,223,239,.3)',
          opacity: ease(frame, 182 + i * 8, 198 + i * 8)}}>{chip}</div>)}
      </div>
      <div style={{marginTop: 30, fontSize: 23, lineHeight: '34px', color: C.muted, opacity: ease(frame, 214, 232)}}>
        From a GitHub repo, folder or SKILL.md link,<br/>or a website with a discovery index.</div>
    </Reveal>

    <Reveal frame={frame} from={208} duration={14} style={{position: 'absolute', left: 96, top: 830, width: 1728}}>
      <div className="terminal" style={{position: 'relative', height: 176,
        borderColor: `rgba(129,223,239,${.18 + complete * .5})`, boxShadow: `0 0 ${complete * 46}px #81dfef2b, 0 20px 70px #0002`}}>
        <TerminalChrome/>
        <div className="mono" style={{padding: '20px 28px', fontSize: 34, letterSpacing: -1.1, whiteSpace: 'nowrap'}}>
          <span style={{color: C.cyan, marginRight: 15}}>$</span>
          <TypedCommand frame={frame} start={218} duration={32} text="agentplugins skills add anthropics/skills --skill frontend-design"/>
        </div>
        <SurfaceSweep frame={frame} start={250} duration={28}/>
      </div>
      <div style={{display: 'flex', alignItems: 'center', gap: 12, marginTop: 18, opacity: ease(frame, 252, 264)}}>
        <div style={{transform: `scale(${.45 + .55 * ease(frame, 252, 265)}) rotate(${(1 - ease(frame, 252, 265)) * -24}deg)`}}><Check selected size={26}/></div>
        <div style={{fontSize: 25, color: C.green}}>Installed for Codex, Claude, and Gemini</div>
      </div>
      <SignalRing frame={frame} start={253} x={13} y={207} radius={35} color={C.green} duration={27}/>
    </Reveal>

    {frame >= 32 && frame < 72 && <Pointer
      x={mix(ease(frame, 32, 52), 1420, 246, 0, 1)}
      y={mix(ease(frame, 32, 52), 760, 323, 0, 1)}
      pressed={frame >= 56 && frame < 64}
      opacity={mix(frame, 0, 1, 32, 40) * mix(frame, 1, 0, 66, 72)}/>}
  </AbsoluteFill>;
}
