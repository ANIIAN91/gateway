export function openDashboardHash(targetHash: string) {
  if (typeof window === "undefined") return;
  window.location.hash = targetHash;
}
