export function normalize(value) {
  return String(value ?? "").toLowerCase();
}

export function filterContainers(containers, term) {
  const query = normalize(term).trim();
  if (!query) return containers;
  return containers.filter((c) => {
    return (
      normalize(c.name).includes(query) ||
      normalize(c.image).includes(query) ||
      normalize(c.status).includes(query)
    );
  });
}

export function sortItems(items, key, dir = "asc") {
  if (!key) return items;
  const multiplier = dir === "desc" ? -1 : 1;
  const sorted = [...items].sort((a, b) => {
    const av = normalize(a[key]);
    const bv = normalize(b[key]);
    if (av < bv) return -1 * multiplier;
    if (av > bv) return 1 * multiplier;
    return 0;
  });
  return sorted;
}

export function toggleSort(currentKey, currentDir, nextKey) {
  if (currentKey !== nextKey) {
    return { key: nextKey, dir: "asc" };
  }
  return { key: nextKey, dir: currentDir === "asc" ? "desc" : "asc" };
}
