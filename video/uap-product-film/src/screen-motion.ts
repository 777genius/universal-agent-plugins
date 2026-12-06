import type {SceneId} from './data.ts';
import type {SceneTiming} from './timing.ts';

// Command, choose, plan and progress are states of the same installation screen;
// save and export also share a screen. Do not trigger star travel for those edits.
export const SCREEN_TRANSITIONS = new Set<SceneId>([
  'discover', 'dependencies', 'save', 'restore', 'projectRestore',
  'manage', 'skills', 'creators', 'notifications', 'finale',
]);

export function screenTransitionMotion(frame: number, schedule: readonly SceneTiming[]) {
  let travel = 0;
  let burst = 0;
  for (const scene of schedule) {
    if (!SCREEN_TRANSITIONS.has(scene.id)) continue;
    const p = Math.max(0, Math.min(1, (frame - scene.from + 12) / 36));
    travel += p * p * (3 - 2 * p);
    if (p > 0 && p < 1) burst = Math.max(burst, Math.sin(Math.PI * p));
  }
  return {travel, burst};
}
