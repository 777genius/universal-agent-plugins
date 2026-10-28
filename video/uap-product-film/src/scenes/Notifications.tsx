import React from 'react';
import {AbsoluteFill, spring} from 'remotion';
import {C, DecorativeGlyph, ease, Eyebrow, Logo, mix, Pointer, Reveal, TerminalChrome} from '../visuals';
import {VISUAL_CUES} from '../timing';
import {FinalSlate} from './Finale';

const NOTICES = [
  {title: '❓ Question', time: '2 min ago', body: 'Which browser should this workflow use?'},
  {title: '📋 Plan Ready for Review', time: '1 min ago', body: 'Review the browser workflow before changes.'},
  {title: '✅ Task Completed', time: 'now', body: 'Codex finished the browser workflow.'},
] as const;

function NativeNotice({frame, index, press, dismiss = 0}: {frame: number; index: number; press: number; dismiss?: number}) {
  const notice = NOTICES[index]!;
  return <Reveal frame={frame} from={125 + index * 5} duration={13} distance={18}
    style={{position: 'absolute', left: 744, top: 245 + index * 190, width: 1080, height: 176}}>
    <div style={{position: 'absolute', inset: 0, borderRadius: 27, color: '#151516', opacity: 1 - dismiss,
      border: `1px solid ${press ? 'rgba(238,238,238,.95)' : 'rgba(224,224,224,.60)'}`,
      background: 'linear-gradient(140deg,rgba(190,190,190,.90),rgba(170,170,170,.92))',
      backdropFilter: 'blur(22px)',
      transform: `translateX(${dismiss * 90}px) scale(${1 - press * .012})`, transformOrigin: 'center',
      boxShadow: `0 12px 30px #0003, 0 0 ${press * 30}px rgba(129,223,239,${press * .45})`}}>
      <div style={{position: 'absolute', left: 24, top: 34}}><Logo file="agent-notifications-logo.png" size={108}/></div>
      <div style={{position: 'absolute', left: 148, right: 188, top: 22,
        fontSize: 33, fontWeight: 700, lineHeight: '42px', letterSpacing: -.5}}>{notice.title}</div>
      <div style={{position: 'absolute', top: 29, right: 27, fontSize: 24, color: '#55565c'}}>{notice.time}</div>
      <div style={{position: 'absolute', left: 148, top: 72, fontSize: 29, fontWeight: 650,
        lineHeight: '35px', letterSpacing: -.4}}>main · demo-plugin</div>
      <div style={{position: 'absolute', left: 148, right: 27, top: 117,
        fontSize: 27, lineHeight: '35px', letterSpacing: -.2}}>{notice.body}</div>
    </div>
  </Reveal>;
}

function PlatformStrip({frame}: {frame: number}) {
  return <Reveal frame={frame} from={201} duration={16} distance={18}
    style={{position: 'absolute', left: 96, top: 930, width: 1728, height: 98}}>
    <div style={{position: 'absolute', inset: 0, borderRadius: 23, border: '1px solid #c6d6ff22',
      background: 'linear-gradient(135deg,#121927b8,#0b111edb)'}}/>
    <div style={{position: 'absolute', left: 50, top: 13, display: 'flex', gap: 77}}>
      {([['os-apple.svg', 'macOS'], ['os-linux.svg', 'Linux'], ['os-windows.svg', 'Windows']] as const).map(([file, name]) =>
        <div key={name} style={{width: 80, textAlign: 'center'}}>
          <div style={{width: 49, height: 49, margin: '0 auto', borderRadius: 12, background: '#edf1f8', display: 'grid', placeItems: 'center'}}>
            <Logo file={file} size={35}/>
          </div>
          <div style={{fontSize: 20, marginTop: 5, color: C.muted}}>{name}</div>
        </div>)}
    </div>
    <div style={{position: 'absolute', left: 549, top: 20, bottom: 20, width: 1, background: '#c6d6ff27'}}/>
    <div style={{position: 'absolute', left: 670, right: 88, top: 13, display: 'flex', justifyContent: 'space-between'}}>
      {([['claude.svg', 'Claude'], ['openai.svg', 'Codex'], ['opencode-dark.svg', 'OpenCode'], ['gemini.svg', 'Gemini'], ['cursor.svg', 'Cursor'], ['qoder.svg', 'Qoder'], ['pi.svg', 'Pi']] as const).map(([file, name]) =>
        <div key={name} style={{width: 120, textAlign: 'center'}}>
          <div style={{width: 49, height: 49, margin: '0 auto', display: 'grid', placeItems: 'center',
            ...(name === 'Pi' ? {background: '#edf1f8', borderRadius: 10, colorScheme: 'light'} : {})}}><Logo file={file} size={40}/></div>
          <div style={{fontSize: 20, marginTop: 5, display: 'flex', justifyContent: 'center', alignItems: 'center', gap: 5}}>{name}
            {name === 'Pi' && <span style={{fontSize: 14, color: C.amber, padding: '2px 4px', border: `1px solid ${C.amber}66`, borderRadius: 4}}>Preview</span>}
          </div>
        </div>)}
    </div>
  </Reveal>;
}

const TERMINALS = [
  ['terminal-ghostty.svg', 'Ghostty'], ['terminal-iterm2.svg', 'iTerm2'], ['terminal-warp.svg', 'Warp'],
  ['terminal-kitty.svg', 'kitty'], ['terminal-wezterm.svg', 'WezTerm'], ['terminal-vscode.svg', 'VS Code'],
  ['terminal-cursor.svg', 'Cursor'], ['terminal-jetbrains.svg', 'JetBrains'], ['terminal-generic-terminal.svg', 'Apple'],
  ['terminal-alacritty.svg', 'Alacritty'], ['terminal-hyper.svg', 'Hyper'], ['terminal-gnome-terminal.svg', 'GNOME'],
  ['terminal-konsole.svg', 'Konsole'], ['terminal-tilix.svg', 'Tilix'], ['terminal-terminator.svg', 'Terminator'],
  ['terminal-xfce4-terminal.svg', 'XFCE4'], ['terminal-mate-terminal.png', 'MATE'], ['terminal-windows-terminal.png', 'Windows'],
  ['terminal-powershell.svg', 'PowerShell'], ['terminal-conemu.png', 'ConEmu'], ['terminal-tmux.svg', 'tmux'],
  ['terminal-zellij.svg', 'zellij'],
] as const;

function TerminalStrip({frame, from}: {frame: number; from: number}) {
  return <Reveal frame={frame} from={from} duration={9} distance={12}
    style={{position: 'absolute', left: 744, top: 648, width: 1080, height: 236, opacity: ease(frame, from, from + 9)}}>
    <div style={{fontSize: 28, fontWeight: 600, letterSpacing: -.4, marginBottom: 18}}>Built for your setup</div>
    <div style={{display: 'grid', gridTemplateColumns: 'repeat(11, minmax(0, 1fr))', columnGap: 7, rowGap: 18}}>
      {TERMINALS.map(([file, name]) => <div key={file} style={{textAlign: 'center'}}>
        <div style={{width: 54, height: 54, margin: '0 auto', borderRadius: 13, background: '#edf1f8', display: 'grid', placeItems: 'center'}}>
          <Logo file={file} size={38}/>
        </div>
        <div style={{fontSize: 15, lineHeight: '19px', marginTop: 6, color: '#bac5db', whiteSpace: 'nowrap'}}>{name}</div>
      </div>)}
    </div>
  </Reveal>;
}

function FeatureList({frame}: {frame: number}) {
  const actions = [
    {label: 'Click to focus', kind: 'arrow', start: 161, end: 194},
    {label: 'Sounds', kind: 'speaker', start: 141, end: 162},
    {label: 'Webhooks', kind: 'webhook', start: 197, end: 360},
  ] as const;
  return <div style={{position: 'absolute', left: 111, top: 681, width: 570, display: 'flex', flexDirection: 'column', gap: 19}}>
    {actions.map(({label, kind, start, end}) => {
      const active = ease(frame, start, start + 7) * (1 - ease(frame, end, end + 12));
      return <div key={label} style={{display: 'flex', alignItems: 'center', gap: 18, height: 46}}>
        <DecorativeGlyph kind={kind} size={30} color={C.cyan}/>
        <div style={{position: 'relative', fontSize: 34, fontWeight: 500, lineHeight: '46px', letterSpacing: -.4}}>{label}
          <div style={{position: 'absolute', left: 0, right: 0, bottom: -3, height: 2, borderRadius: 2,
            background: C.cyan, opacity: active * .9, transform: `scaleX(${active})`, transformOrigin: 'left'}}/>
        </div>
      </div>;
    })}
  </div>;
}

export function Notifications({frame, virtualFramesPerSecond = 390 / 9.5}: {frame: number; virtualFramesPerSecond?: number}) {
  const feature = ease(frame, 125, 137);
  const brandOpacity = 1 - feature;
  const focusSeconds = (frame - VISUAL_CUES.focus) / virtualFramesPerSecond;
  const focusGlow = ease(focusSeconds, 0, .35) * (1 - ease(focusSeconds, .55, 2.5));
  const focusLabelIn = ease(focusSeconds, .25, .65);
  const focusLabelOut = ease(focusSeconds, 1.45, 2.35);
  const focusLabelOpacity = focusLabelIn * (1 - focusLabelOut);
  const terminalDuration = Math.max(1, Math.round(virtualFramesPerSecond * .75));
  const terminalEntry = frame < VISUAL_CUES.focus ? 0 : frame >= VISUAL_CUES.focus + terminalDuration ? 1 : spring({
    frame: frame - VISUAL_CUES.focus,
    fps: virtualFramesPerSecond,
    durationInFrames: terminalDuration,
    config: {damping: 13, stiffness: 180, mass: .8},
  });
  const terminalSlide = Math.min(1, Math.max(0, terminalEntry));
  const terminalBounce = Math.max(0, terminalEntry - 1);
  const terminalOpacity = frame < VISUAL_CUES.focus ? 0 : ease(frame, VISUAL_CUES.focus, VISUAL_CUES.focus + virtualFramesPerSecond * .12);
  const toastPress = ease(frame, VISUAL_CUES.focus - 2, VISUAL_CUES.focus) * (1 - ease(frame, VISUAL_CUES.focus + 4, VISUAL_CUES.focus + 12));
  const dismissed = ease(frame, VISUAL_CUES.focus, VISUAL_CUES.focus + virtualFramesPerSecond);
  const fold = ease(frame, 372, 389);
  return <AbsoluteFill>
    <div style={{opacity: brandOpacity * (1 - fold)}}>
      <div style={{position: 'absolute', left: 188, top: 227,
        filter: 'drop-shadow(0 20px 80px rgba(121,127,240,.2))',
        opacity: mix(frame, 0, 1, 0, 12)}}><Logo file="agent-notifications-logo.png" size={396}/></div>
      <Reveal frame={frame} from={0} distance={0} style={{position: 'absolute', left: 677, top: 258}}>
        <div style={{display: 'flex', alignItems: 'center', gap: 17}}><Logo size={42}/><Eyebrow>Built with UAP</Eyebrow></div>
        <h1 className="headline gradient-text" style={{fontSize: 88, marginTop: 30, lineHeight: 1.08}}>Agent<br/>Notifications</h1>
        <div style={{fontSize: 30, lineHeight: '44px', maxWidth: 1020, color: '#c5cee2', marginTop: 24}}>
          Cross-platform smart notifications.<br/>Desktop alerts, sounds, click-to-focus, and webhooks.
        </div>
        <div style={{fontSize: 31, color: '#bbc7df', marginTop: 23, letterSpacing: -.4}}>agent-notifications.com</div>
        <div style={{display: 'flex', alignItems: 'center', gap: 22, marginTop: 39}}>
          <DecorativeGlyph kind="star" color={C.amber} size={46}/>
          <div style={{fontSize: 49, fontWeight: 500, letterSpacing: -1.6}}>800+ GitHub stars</div>
        </div>
      </Reveal>
    </div>
    <div style={{position: 'absolute', left: 96, top: 78, opacity: mix(frame, 0, 1, 111, 125) * (1 - fold)}}>
      <div style={{display: 'flex', alignItems: 'center', gap: 22}}>
        <Logo file="agent-notifications-logo.png" size={67}/><h1 className="headline" style={{fontSize: 70}}>Desktop alerts + webhooks</h1>
      </div>
      <div style={{fontSize: 27, color: '#bbc7df', marginTop: 12, marginLeft: 89}}>agent-notifications.com</div>
    </div>
    <div style={{opacity: feature * (1 - fold)}}>
      <div className="terminal" style={{position: 'absolute', left: 96, top: 245, width: 600, height: 394,
        opacity: terminalOpacity,
        transform: `translate(${-720 * (1 - terminalSlide)}px, ${-Math.min(5, terminalBounce * 40)}px) scale(${1 + Math.min(.015, terminalBounce * .12)})`,
        transformOrigin: 'center',
        overflow: 'hidden', borderColor: `rgba(129,223,239,${.18 + focusGlow * .62})`,
        boxShadow: `0 0 ${18 + focusGlow * 46}px rgba(129,223,239,${focusGlow * .28}), 0 0 ${focusGlow * 8}px rgba(181,169,255,${focusGlow * .35})`}}>
        <TerminalChrome/>
        <div style={{position: 'absolute', right: 24, top: 15,
          fontSize: 34, lineHeight: '42px', fontWeight: 600, letterSpacing: -.8,
          whiteSpace: 'nowrap', color: C.cyan, opacity: focusLabelOpacity,
          transform: `translateY(${(1 - focusLabelIn) * 10 - focusLabelOut * 6}px)`,
          filter: `blur(${(1 - focusLabelIn) * 4}px)`}}>Window focused</div>
        <div className="mono" style={{padding: '34px 24px', fontSize: 25, lineHeight: 1.8}}>
          <div><span style={{color: C.violet}}>~/demo-plugin</span></div>
          <div style={{marginTop: 13, color: '#bbc7df'}}>Demo turn complete.</div>
          <div style={{color: C.muted}}>Ready for your next instruction.</div>
        </div>
      </div>

      {NOTICES.map((_, index) => <NativeNotice key={index} frame={frame} index={index} press={index === 2 ? toastPress : 0} dismiss={index === 2 ? dismissed : 0}/>)}
      {frame >= 144 && frame < 164 && <div style={{position: 'absolute', left: 646, top: 182,
        opacity: mix(frame, 1, 0, 149, 164)}}>
        <DecorativeGlyph kind="speaker" color={C.cyan} size={42}/>
        <div style={{position: 'absolute', width: 62, height: 62, left: -10, top: -10, borderRadius: '50%',
          border: '1px solid #a2e6f0', transform: `scale(${mix(frame, .8, 1.6, 144, 164)})`, opacity: .45}}/>
      </div>}
      {frame >= VISUAL_CUES.focus - 28 && frame < VISUAL_CUES.focus + 7 && <Pointer
        x={mix(ease(frame, VISUAL_CUES.focus - 28, VISUAL_CUES.focus - 4), 1817, 1460, 0, 1)}
        y={mix(ease(frame, VISUAL_CUES.focus - 28, VISUAL_CUES.focus - 4), 582, 662, 0, 1)}
        pressed={frame >= VISUAL_CUES.focus && frame < VISUAL_CUES.focus + 4}
        opacity={mix(frame, 0, 1, VISUAL_CUES.focus - 28, VISUAL_CUES.focus - 24) * mix(frame, 1, 0, VISUAL_CUES.focus + 3, VISUAL_CUES.focus + 7)}/>}
      <FeatureList frame={frame}/>
      <TerminalStrip frame={frame} from={VISUAL_CUES.focus + virtualFramesPerSecond}/>
      <PlatformStrip frame={frame}/>
    </div>
    {frame >= 372 && <FinalSlate opacity={fold}/>}
  </AbsoluteFill>;
}
