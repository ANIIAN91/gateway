export function openDashboardHash(targetHash: string) {
  if (typeof window === "undefined") return;
  window.location.hash = targetHash;
  scrollDashboardSection(targetHash);
}

function scrollDashboardSection(targetHash: string) {
  const [, section] = targetHash.split(":", 2);
  if (!section || typeof document === "undefined") return;
  window.setTimeout(() => {
    const target = Array.from(document.querySelectorAll<HTMLElement>("[data-dashboard-section]")).find(
      (element) => element.dataset.dashboardSection === section,
    );
    target?.scrollIntoView({ block: "start", behavior: "smooth" });
  }, 0);
}
