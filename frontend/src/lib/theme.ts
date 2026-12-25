import { Events } from "@wailsio/runtime";
import { Vigil } from "@/lib/vigil";

const KEY = "theme";
const system = window.matchMedia("(prefers-color-scheme: dark)");
// Remembered here too, so that a window never opens in the wrong colours while
// the settings load.
let chosen = localStorage.getItem(KEY) ?? "system";

const paint = () => document.documentElement.classList.toggle("dark", chosen === "system" ? system.matches : chosen === "dark");

/** Shows a theme ("system", "light" or "dark") without saving it. */
export function showTheme(theme: string) {
  chosen = theme;
  paint();
}

/** Goes back to the saved theme. */
export const loadTheme = () =>
  Vigil.Settings()
    .then((s) => {
      localStorage.setItem(KEY, s.theme);
      showTheme(s.theme);
    })
    .catch(console.error);

export function startTheme() {
  system.addEventListener("change", paint);
  paint();
  loadTheme();
  Events.On("theme", loadTheme);
}
