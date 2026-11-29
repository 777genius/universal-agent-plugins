import type { RegistryIndex } from './registry';

declare module 'nuxt/schema' {
  interface RuntimeConfig {
    // Signed snapshots vary; the validated domain type owns nullable fields.
    registryIndex: RegistryIndex;
  }
}
