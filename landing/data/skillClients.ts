import { clients } from './clients.ts';
import { scopedComponentSupported } from '../utils/projectCatalogSource.ts';
import type { ClientID } from '../types/registry.ts';
import capabilities from './clientCapabilities.generated.json' with { type: 'json' };

const supported = new Set(
  capabilities
    .filter((client) => client.saved_dependency && client.skill_support !== 'unsupported')
    .map((client) => client.id),
);
export const skillClients = clients.filter((client) => supported.has(client.id));

/** Skill placement follows the generated component matrix for the selected scope. */
export function skillTargetSupported(id: string, scope: 'user' | 'project'): boolean {
  return supported.has(id) && scopedComponentSupported(id as ClientID, 'skills', scope);
}
