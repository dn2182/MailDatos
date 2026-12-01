import type { Config } from "tailwindcss";

// Semantic tokens resolve to CSS variables set per-theme in globals.css, so
// `text-fg`, `bg-surface`, `border-line` adapt to light/dark automatically.
const token = (name: string) => `rgb(var(${name}) / <alpha-value>)`;

export default {
  content: ["./index.html", "./src/**/*.{ts,tsx}"],
  darkMode: "class",
  theme: {
    extend: {
      colors: {
        brand: {
          50: "#eff6ff",
          100: "#dbeafe",
          400: "#60a5fa",
          500: "#3b82f6",
          600: "#2563eb",
          700: "#1d4ed8",
        },
        fg: token("--fg"),
        "fg-muted": token("--fg-muted"),
        "fg-subtle": token("--fg-subtle"),
        surface: token("--surface"),
        line: token("--line"),
        accent: token("--accent"),
      },
      boxShadow: {
        glass: "0 8px 32px -8px rgb(15 23 42 / 0.24), inset 0 1px 0 0 rgb(255 255 255 / 0.30)",
      },
    },
  },
  plugins: [],
} satisfies Config;
