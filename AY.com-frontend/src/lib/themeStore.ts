import { writable } from "svelte/store";

export type Theme = "dark" | "light";

const getInitialTheme = (): Theme => {
  if (typeof window !== "undefined") {
    const saved = localStorage.getItem("theme") as Theme;
    if (saved) return saved;

    if (window.matchMedia && window.matchMedia("(prefers-color-scheme: light)").matches) {
      return "light";
    }
  }
  return "dark";
};

export const theme = writable<Theme>(getInitialTheme());

theme.subscribe((value) => {
  if (typeof window !== "undefined") {
    localStorage.setItem("theme", value);
    document.documentElement.setAttribute("data-theme", value);
  }
});

export const toggleTheme = () => {
  theme.update(currentTheme => currentTheme === "dark" ? "light" : "dark");
};
