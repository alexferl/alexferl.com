// Color theme handling: cycles between system, light, and dark.
//
// The script is loaded synchronously from the document head so the stored
// preference is applied to <html> before the first paint. "System" leaves
// the data-theme attribute off so Bulma follows prefers-color-scheme.
(() => {
  "use strict";

  const STORAGE_KEY = "theme";
  const MODES = ["system", "light", "dark"];
  const NAMES = { system: "System", light: "Light", dark: "Dark" };
  const THEME_COLORS = { light: "#ffffff", dark: "#363636" };

  const root = document.documentElement;
  const media = window.matchMedia("(prefers-color-scheme: dark)");

  function storedMode() {
    try {
      const value = localStorage.getItem(STORAGE_KEY);
      if (MODES.includes(value)) {
        return value;
      }
    } catch (_) {
      // Storage may be unavailable (private mode, blocked cookies).
    }
    return "system";
  }

  let mode = storedMode();

  function nextMode() {
    return MODES[(MODES.indexOf(mode) + 1) % MODES.length];
  }

  function apply(next) {
    mode = next;
    root.setAttribute("data-theme-mode", mode);
    if (mode === "system") {
      root.removeAttribute("data-theme");
    } else {
      root.setAttribute("data-theme", mode);
    }

    const resolved = mode === "system" ? (media.matches ? "dark" : "light") : mode;
    const themeColor = document.querySelector('meta[name="theme-color"]');
    if (themeColor) {
      themeColor.setAttribute("content", THEME_COLORS[resolved]);
    }

    for (const toggle of document.querySelectorAll("[data-theme-toggle]")) {
      const next = nextMode();
      toggle.setAttribute("aria-label", `Color theme: ${NAMES[mode]}. Activate to switch to ${NAMES[next]}.`);
      toggle.setAttribute("title", `Switch to ${NAMES[next]} theme`);
    }
  }

  apply(mode);

  // The toggle is rendered after the head script, so sync the button
  // labels once the document has been parsed.
  document.addEventListener("DOMContentLoaded", () => apply(mode));

  document.addEventListener("click", (event) => {
    const toggle = event.target.closest("[data-theme-toggle]");
    if (!toggle) {
      return;
    }
    const next = nextMode();
    try {
      localStorage.setItem(STORAGE_KEY, next);
    } catch (_) {
      // Ignore storage failures; the choice still applies to this page.
    }
    apply(next);
  });

  media.addEventListener("change", () => {
    if (mode === "system") {
      apply(mode);
    }
  });
})();
