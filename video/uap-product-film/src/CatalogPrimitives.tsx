import React from 'react';
import {C, Logo} from './visuals';

export const CATALOG = [
  {name: 'marketing-kit', icon: 'uap-logo-v34.svg', description: 'Campaign planning with Notion, HubSpot and Playwright.', component: 'Skills', trust: 'Reviewed'},
  {name: 'HubSpot CRM', icon: 'hubspot.svg', description: 'Connect your leads, contacts and CRM context.', component: 'MCP', trust: 'Reviewed'},
  {name: 'marketing-cro', icon: 'uap-logo-v34.svg', description: 'Conversion optimization and marketing messaging.', component: 'Skills', trust: 'Community'},
  {name: 'Marketing, SEO & Growth', icon: 'uap-logo-v34.svg', description: 'Marketing and growth skills from Agentic Awesome Skills.', component: 'Skills', trust: 'Community'},
  {name: 'Chrome DevTools', icon: 'googlechrome.svg', description: 'Inspect, debug, and automate Chrome.', component: 'MCP', trust: 'Reviewed'},
  {name: 'Context7', icon: 'context7.svg', description: 'Current documentation for your agents.', component: 'MCP', trust: 'Reviewed'},
] as const;

export function CatalogCard({plugin, children, pressProgress = 0}: {plugin: typeof CATALOG[number]; children?: React.ReactNode; pressProgress?: number}) {
  return <article className="plugin-card film-catalog-card">
    <span className="plugin-card__ribbon">{plugin.trust}</span>
    <div className="plugin-card__identity plugin-card__identity--with-ribbon">
      <span className="plugin-card__icon"><Logo file={plugin.icon} size={42}/></span>
      <div className="plugin-card__identity-copy"><h3>{plugin.name}</h3>
      </div>
    </div>
    <p className="plugin-card__description">{plugin.description}</p>
    <div className="badge-list"><span>{plugin.component}</span></div>
    <div className="plugin-card__bottom"><div className="plugin-card__install-toggle" style={{
      transform: `scale(${1 - .03 * pressProgress})`, transformOrigin: 'center',
      boxShadow: `0 9px 24px #ff00ff33, 0 0 ${pressProgress * 23}px rgba(160,210,255,${pressProgress * .5})`,
    }}>Install<div style={{position: 'absolute', inset: 0, borderRadius: 'inherit', pointerEvents: 'none',
      border: `2px solid rgba(231,241,255,${pressProgress * .8})`}}/></div>{children}</div>
  </article>;
}

export function CatalogSelect({label, value, open = false, icon}: {label: string; value: string; open?: boolean; icon: 'category' | 'component' | 'agent' | 'source'}) {
  return <div className="app-select__trigger" data-state={open ? 'open' : 'closed'}>
    <span className="app-select__value"><CatalogFilterIcon kind={icon}/>
      <span>{value === 'All' ? label : value}</span></span>
    <span className="app-select__chevron"><svg viewBox="0 0 16 16" fill="none"><path d="m3.5 6 4.5 4 4.5-4"/></svg></span>
  </div>;
}

// Original paths from landing/components/registry/FilterIcon.vue.
function CatalogFilterIcon({kind}: {kind: 'category' | 'component' | 'agent' | 'source'}) {
  return <svg className="filter-icon" width="25" height="25" viewBox="0 0 24 24" fill="none" stroke="#9da9c2" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
    {kind === 'category' ? <><path d="M3 3h7l11 11-7 7L3 10V3Z"/><circle cx="7.5" cy="7.5" r="1"/></> : kind === 'component' ? <>{[[4, 4], [14, 4], [4, 14], [14, 14]].map(([x, y], i) => <rect key={i} x={x} y={y} width="6" height="6" rx="1.5"/>)}</> :
      kind === 'agent' ? <><rect x="5" y="7" width="14" height="11" rx="3"/><path d="M12 4v3M9 12h.01M15 12h.01M9 15h6"/></> :
      <><circle cx="6" cy="5" r="2"/><circle cx="18" cy="7" r="2"/><circle cx="6" cy="19" r="2"/><path d="M6 7v10M8 9c2.5 0 3 4 6 4h2M16.5 8.5 14 11l2.5 2.5"/></>}
  </svg>;
}

// The site's Plugins / Skills switch, driven by the film timeline rather than clicks.
export function CatalogTabs({skills = 0, fontSize = 25}: {skills?: number; fontSize?: number}) {
  return <div style={{display: 'inline-flex', padding: fontSize * .12, borderRadius: fontSize * .4,
    border: '2px solid rgba(182,196,230,.18)', background: '#101421', gap: fontSize * .04}}>
    {(['Plugins', 'Skills'] as const).map((label, i) => {
      const active = i === 0 ? 1 - skills : skills;
      return <div key={label} style={{padding: `${fontSize * .16}px ${fontSize * .42}px`,
        borderRadius: fontSize * .28, fontSize, fontWeight: 600, lineHeight: 1.1,
        letterSpacing: '-.04em', color: active > .5 ? '#e4e5ff' : C.muted,
        background: `rgba(103, 21, 121, ${active * .45})`}}>{label}</div>;
    })}
  </div>;
}
