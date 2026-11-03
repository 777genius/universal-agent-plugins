# Universal Agent Plugins product film

One isolated Remotion composition: `UapProductFilm`, 1920×1080, 30 fps.
Current checkpoint: revision 25 has fourteen semantic scenes and a measured 82.733-second timeline;
the final lockup is completely static for at least the last 90 frames.

All visuals are deterministic local reenactments. Nothing runs an installer,
opens a client runtime, contacts a product API, or sends a notification/webhook.
The film itself never executes clients. Revision 12's separate disposable CLI
evidence covers exact seven-package restore on two destinations and three targets;
native process replies, Directory input and security evaluator remain explicit
fixtures. See `docs/video/evidence-r12/README.md` in the repository.

## Reproduce on the isolated render host

Production uses Node 26.11.1. Dependency versions are exact
in `package.json`; retain the generated lockfile with the finished film.
Do not install, build, render, or test this film on real user projects.

```sh
cd /srv/workers/jobs/uap-film-r12-render-20261018
npm ci
# If npm reports a blocked esbuild install script:
npm install-scripts approve esbuild
npm rebuild esbuild
npm run typecheck
npm run validate
npm run studio
```

Visual development does not require fabricated narration. Studio can show the
composition before all thirteen actual clips are available. The nine approved
clips retain their original identity; four new clips use semantic scene IDs. Preview command:

```sh
npm run preview
```

Final production, after actual v4 narration is frozen:

```sh
npm run prepare-voice
npm run validate -- --final
npm run sound
npm run freeze -- --with-sound --stems
npm run typecheck
npm run render
node --experimental-strip-types scripts/verify-output.ts
npm run poster
```

`sound` generates original restrained ambient music and UI effects at 48kHz
stereo. It writes `music.wav`, `notification.wav`, `click.wav`, `confirm.wav`,
and `out/sound-manifest.json`. It never edits the parent's voice manifest.
`freeze --with-sound` merges that sound manifest into frozen render props only.
Generate the music after locking the measured scene durations.

`render` requires frozen `requireVoice: true`, runs final asset/audio validation,
and produces H.264/yuv420p/AAC MP4 at full resolution. Mastering retains the video
stream and targets -16 LUFS / -1.5 dBTP with a measured two-pass loudness filter,
trimming encoder tails to the frozen timeline. `poster` selects a settled
command frame using the actual timeline. Remotion's pinned compositor provides
ffmpeg/ffprobe on the Linux host; `FILM_FFMPEG_BINARY` and `FILM_FFPROBE_BINARY`
can explicitly select other installed binaries.

## Narration contract

Parent owns `public/audio/voice-01.mp3` through `voice-09.mp3` and
`public/audio/voice-manifest.json`. No voice placeholders are generated.
All duration values must come from the actual files. Example schema:

```json
{
  "clips": [
    {
      "scene": 5,
      "file": "audio/voice-05.mp3",
      "durationSeconds": 9.9,
      "sceneDurationFrames": 360
    }
  ]
}
```

Without `sceneDurationFrames`, the schedule extends naturally to fit voice plus
settle/tail. With it, the duration is frozen and validation rejects truncation.
`offsetFrames` optionally fixes the voice start; otherwise speech starts at frame 6
(frame 0 on the final slate). The revised edit uses the raw natural recordings
without inserted sentence pauses. Original motion cue coordinates are mapped
into shorter scene durations. Plan Yes is pressed at virtual frame195;
notification sound and click cues occur at144 and175. A visible pointer clicks the
notification toast, disappears by182, and terminal focus follows at183..197.
Installation terminals remain keyboard-driven with miniature Terminal labels.

No credentials, account balances, or customer data belong in manifests.

## Frozen product meaning

`src/data.ts` binds the reviewed three-client editorial fixture, release 0.1.74,
the `marketing-kit` demonstration package with its dependency pins
(Playwright 0.0.80, Context7 0.2.3), registry source, snapshot count, and
notification boundaries.
Reference commit/tree values are provenance from the user's screenshot, not
live runtime proof. Shared package validation does not claim successful OAuth,
runtime verification, or autonomous task success.

Codex: projected MCP. Claude: native plugin, reflecting corrected current
release metadata. Gemini: native MCP. Each retains its own next action.
The compact UAP SDK + CLI section lists detection, selected-agent installation,
plugin-management CLI and typed hooks. It shows no authoring command or old module path.
The underlying authoring release qualification remains source-build preview. The current owner-directed notification scene presents four agent logos equally,
including upcoming Gemini platform parity; the actual clicked alert belongs to
Codex. Historical released capability limits remain recorded in the fact ledger.
It does not assert every feature for every agent on every released platform.

Authentic logos retain the source assets' geometry and colors. Their use
identifies products rather than vendor endorsement. Inter and JetBrains Mono
come from pinned Fontsource packages; their Latin CSS embeds local WOFF2s in
the bundle and `FontReady` waits for all used weights. Preserve upstream font
licenses with production assets. No CDN/font download occurs during rendering.

## Outputs and verification

`freeze` writes `out/timeline.json`, frozen render props, SRT/WebVTT sidecars,
an input SHA256 receipt, and optional per-clip/aligned 48kHz WAV voice stems.
The final MP4/poster are under `out/`; original music/SFX remain public assets.
The current delivery alias is `out/uap-product-film-v16.mp4`; earlier masters keep
their versioned names and superseded receipts live in `out/archive-v*`. Revision3 adds semantic filter icons, separated badges/buttons,
a button-local press animation and an integrated animated SDK workbench.
Revision4 uses three native gray notification cards, four equal agent identities,
a continuous catalog pointer and revised scene8v4 narration. Illustrative labels
and the result-count line are removed from the film at the owner's request.

Validation catches missing local assets, duplicate voice scenes, wrong measured
durations, schedule gaps/overlaps, voice truncation, insufficient final holds,
and loss of client/platform boundaries. It does not replace visual playback QA.
Inspect the landing orbit, aligned logo nodes, meaningful catalog dropdown,
Install-to-command morph, full one-line command, Gemini multiselect, early default
Yes and keyboard press, aligned individual progress/results, compact SDK features,
notification focus and platform boundaries.
Confirm the final 90 rendered frames have no camera, text, overlay or opacity
changes and the URL stays unobscured. Check audio peaks/loudness on actual output.

Planning authority: `../../docs/video/UAP_VIDEO_PLAN.md`, creative brief,
fact/correction ledgers, and independent review 2 PASS. Final acceptance is recorded in `out/e2e-verification.json` after hosted
typecheck, rendered visual QA, full media decoding, static-tail checks, source
hash verification and audio loudness/peak measurements. No release, upload, commit or push is part of this source.

## Owner revision5

The43.3s master adds easy-install introduction and Agent Plugins1.0 standard, smooth composited catalog entry, shorter discovery-to-command cadence, a native1s click dismissal, agent-notifications.com and three animated feature items. All22 setup logos come from the published terminal section. Install/Update/Remove is shown in the results beat. Heading punctuation is removed. Historical revision4 master and receipts are preserved in out/archive-v4. Two independent GPT-6.1 xhigh review rounds completed; one command-boundary typography defect corrected.

## Owner revision6

Command narration prelaps the scene by27frames, starting during the discovery morph instead of after the terminal settles. The plan metadata follows the suppliedreal screenshot: Projected Codex/Claude and Native Gemini. Yes grows into the same shared unscaled ProgressTerminal used by the nextstage. Creators sayusing SDK. Notification terminal stays hidden until the click, then slides fromleft with subtle focusbounce. Earlier requirements remain in effect. Master and receipts fromv5 preserved in archive-v5.

### Owner revision 7

The catalog cursor remains visible above the MCP dropdown while hovering, clicking and selecting. All revision 6 timing, audio and other visuals are preserved. Final media checks and independent source/visual review passed. Previous master and receipts are preserved in `out/archive-v6`.

### Owner revision 8

Install-plan copy is simplified to shared parameters, agent logos, automatic-install badges and brief activation hints. Paths, hashes and repeated implementation details remain in the fixture rather than onscreen. Timing, narration and Yes-to-progress morph are retained. Pinned typecheck, full media verification, source/input hashes and independent source/visual review PASS. Prior export and receipts are preserved in `out/archive-v7`.

### Owner revision 9

Cursor is included in the supported-agent strip alongside Claude, Codex, OpenCode and Gemini. Existing asset and evenly distributed cells reused. Final encoded media and local delivery verified; previous master/receipts retained in `out/archive-v8`.

### Owner revision 10

A large external Window focused label animates in and out below the terminal, with a transient cyan/violet glow that fades fully. The small internal label is removed; feature list repositioned without overlaps. Terminal entry/bounce, timing and audio retained. Typecheck, media and local delivery verification PASS. Prior master/receipts retained in `out/archive-v9`.

### Owner revision 11

Brand screen includes the requested cross-platform notifications description. Window focused animates inside the terminal header; focus glow and fade retained. Typecheck, independent source/visual review, full media and local delivery verification PASS. Prior master/receipts retained in `out/archive-v10`.

## Revision 26 motion direction

Revision 25 is preserved by Git commit `dd99d005`. Revision 26 keeps its narration,
project-scope callout, command holds and static closing slate. Frame-driven
photography adds selective camera travel, spatial atmosphere, chapter light
sweeps, and original stereo transition accents. Scene-specific interaction
accents are evaluated in rendered frames and a complete MP4 before delivery.

Research (official documentation, checked 2026-10-28):

- https://www.remotion.dev/docs/transitions/ - transitions can change timeline
  length; overlays preserve the measured narration schedule. This film uses
  deterministic overlays at four selected chapter boundaries.
- https://www.remotion.dev/docs/light-leaks - motivated light overlays can conceal
  cuts. The film uses restrained native gradient sweeps matching its cyan/violet
  palette, without full-screen white flashes.
- https://www.remotion.dev/docs/motion-blur - realistic blur uses temporal sampling;
  reserve it for high-motion footage rather than duplicating every UI frame.
- https://www.remotion.dev/docs/spring - controlled spring curves support responsive
  UI accents. Avoid browser-clock animation in offline rendering.

The installed Remotion 4.0.532 toolchain remains pinned. No dependency upgrade,
paid asset pack, external service, or new voice generation is required.

## Accepted revision 27 plan (two critique rounds completed)

- Shorten Choose to 3.5 seconds; retain its approved narration prelap and finish
  the exit after speech ends. Plan lasts 2.4 seconds: review, Yes at 1.5 seconds,
  morph by 2.2 seconds. Narration says only "Review the plan."
- Remove the entire local-install callout from Restore, including its second line.
- Insert one seven-second project-restore scene after Restore. Studio pins
  Superpowers 6.4.2 (released 2026-09-25), Shop pins 7.0.0 (2026-10-10).
  Each project carries its own paired uap.toml/uap.lock to its matching teammate
  folder. Show argumentless agentplugins install in each visible working folder,
  then exact matching versions within each row and different versions between rows.
- Label the new scene "Preview · project auto-detection": this source convenience
  is not in released CLI 0.1.93. No installer changes or release are part of this film.
- Add the official Pi badge to the Agent Notifications client strip, with Pi-local
  Preview status while Agent Notifications PR 539 remains open.
- Use fifteen semantic scenes while preserving the nine legacy voice identities;
  update only Plan narration and add the project-restoration narration. Preserve
  the static 90-frame finale, skill command hold, and v26 effects.
- Validate timing/audio/source hashes, review source/transfer/install/result stills,
  then render and fully decode v27 at 1920x1080/30fps with measured audio mastering.

Sources: https://github.com/obra/superpowers/releases/tag/v6.4.2 and
https://github.com/obra/superpowers/releases/tag/v7.0.0 (also checked plugin.json
at both tags); https://pi.dev/press-kit and
https://github.com/777genius/agent-notifications/pull/539.

Verified v27: `out/uap-product-film-v27.mp4`, 2629 frames / 87.633 seconds,
1920×1080 at 30 fps. Full decode, source/input hashes, static final 90 frames,
and encoded frame review passed. Audio measures −16.13 LUFS / −1.96 dBTP.
Source checkpoint: `132ad567`; artifact details: `revisions/v27.json`.

## Revision 28 — clearer project restoration

Owner revision: remove both visible Preview labels, keep actual support notes in
source documentation. Separate destination files, command and installed result
into spaced rows; show each pinned version immediately after Superpowers on
both machines. Keep paired-file transfer and exact per-project matches.
Remove package convergence and the intermediate UAP logo after Restore.
Restore lasts eight seconds with a five-frame fade, then moves directly to the
project slide. Narration remains unchanged; regenerate the shorter music bed.

Verified v28: `out/uap-product-film-v28.mp4`, 2584 frames / 86.133 seconds,
1920×1080 at 30 fps. Full decode, source/input hashes, static final 90 frames,
and encoded frame review passed. Audio: −16.12 LUFS / −2.15 dBTP.
Source checkpoint: `ac017293`; artifact details: `revisions/v28.json`.

## Revision 29 — calmer motion and aligned commands

Align typed commands to the prompt baseline across the film. Remove the inner
dashed orbit. Export moves the paired files together from the computer into
the command output, with one arrival confirmation. Save shows the two files
sequentially; remove flying version chips, transfer lines and repeated Excerpt
footers. Type the final URL once, remove the lower brand caption, and retain
a static final 90-frame hold after typing. All narration clips remain unchanged.

Verified v29: `out/uap-product-film-v29.mp4`, 2638 frames / 87.933 seconds,
1920×1080 at 30 fps. Full decode, source/input hashes, static final 90 frames,
and encoded frame review passed. Audio: −16.19 LUFS / −2.15 dBTP.
Source checkpoint: `57770f6b`; artifact details: `revisions/v29.json`.

## Revision 30 — update and remove in 7.5 seconds

After Skills, type `agentplugins update superpowers`, change Superpowers
6.4.2 to 7.0.0 beside its name, then type `agentplugins remove superpowers`.
The package fades out and Removed confirms the result. The new Zara narration
retains its natural rate; a measured pause aligns the second action.
All fifteen earlier narration clips remain byte-identical to v29.

Verified v30: `out/uap-product-film-v30.mp4`, 2863 frames / 95.433 seconds,
1920×1080 at 30 fps. Full decode, source/input hashes, encoded frame review and
static final 90 frames passed. Audio: −16.20 LUFS / −1.90 dBTP.
Verified v29 shots are reused outside the new interstitial; the complete
soundtrack was rendered for the new timeline. Assembly provenance is retained
in `out/assembly-receipt.json`; details are in `revisions/v30.json`.

Real release tags: https://github.com/obra/superpowers/releases/tag/v6.4.2 and
https://github.com/obra/superpowers/releases/tag/v7.0.0.

## Revision 31 — one input line, two seconds shorter

The management scene is now 165 frames / 5.5 seconds. Keep `agentplugins `
fixed while backspacing `update superpowers`, then type `remove superpowers`
in the same input line. Reuse the original Zara generation without the inserted
action pause, preserving natural speech rate. Other fifteen voice clips are unchanged.

Verified v31: `out/uap-product-film-v31.mp4`, 2803 frames / 93.433 seconds,
1920×1080 at 30 fps. Full decode, input/source hashes, encoded interaction review
and static final 90 frames passed. Audio: -16.19 LUFS / -2.11 dBTP.
Verified v29 footage surrounds the new insertion; the full soundtrack follows
the shortened timeline. Provenance: `out/assembly-receipt.json`.

## Revision 32 — large package/version below a compact terminal

Keep the approved one-line editing and 5.5-second duration. Reduce the terminal
to 1456×235 and place Superpowers below it at 112px (3.5×), with its version
at 136px (4×). Staggered perspective digit rolls, a 12% pop and a soft green
halo emphasize the upgrade. The package group still disappears on removal.
The entire verified v31 soundtrack is reused byte-for-byte; all sixteen
narration clips and their timing remain unchanged.

Verified v32: `out/uap-product-film-v32.mp4`, 2803 frames / 93.433 seconds,
1920×1080 at 30 fps. Full decode, source/input hashes, encoded version-frame
review and static final 90 frames passed. Audio: -16.19 LUFS / -2.11 dBTP.
See `revisions/v32.json`, `out/assembly-receipt.json` and
`out/audio-reuse-receipt.json` for provenance.

## Revision 33 — clear installation and visible removal

Keep the scope note fixed below the terminal throughout installation. Simplify
the agent picker and omit repeated IDs and demonstration-package labels. Start
progress narration 18 frames earlier and finish the last bar roughly half a
second before the cut. Use restrained file syntax colors and tighter package
spacing to keep Context7 clear of the animated compact files. Move management
immediately after project versions; shrink and arc the package into an opening
trash can. All sixteen recorded voice assets retain their original speech rate.

Verified v33: `out/uap-product-film-v33.mp4`, 2797 frames / 93.233 seconds,
1920×1080 at 30 fps. Full decode, source/input hashes, encoded layout review
and static final 90 frames passed. Audio: -16.17 LUFS / -2.15 dBTP.
See `revisions/v33.json` and `out/assembly-receipt.json`.

## Revision 34 — current branding, aligned projects and spatial transitions

Lower only One command narration to 80% gain and delay its start by 15 frames
(0.5 seconds). Reuse all sixteen voice recordings at their natural rate.
Use the icon fetched from the live landing in every UAP logo slot, including
the separately configured ecosystem hub. Both project columns use 720×310
cards with identical path, package/version and file positions; only destination
cards add the install command in the reserved bottom row. Increase the field
to 42 visible particles and accumulate smooth depth-dependent movement through
every scene boundary, with brief streaks during travel.

Verified v34: `out/uap-product-film-v34.mp4`, 2797 frames / 93.233 seconds,
1920×1080 at 30 fps. Full decode, final source/input hashes, encoded layout
review, copied mastered AAC identity and static 90-frame ending passed. Audio:
-16.16 LUFS / -1.91 dBTP. See `revisions/v34.json`,
`out/e2e-first-pass.json`, `out/e2e-verification-v34.json` and
`out/logo-provenance.json`. The opening scene was corrected after visual QA;
the remaining verified scenes and mastered audio were retained.
