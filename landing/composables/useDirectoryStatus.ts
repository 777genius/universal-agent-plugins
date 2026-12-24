export function useDirectoryStatus() {
  const registry = useRegistry();
  return {
    published: computed(() => registry.data_source === 'published_snapshot'),
  };
}
