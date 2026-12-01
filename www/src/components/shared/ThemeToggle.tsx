import { useTheme } from "@/hooks/useTheme";
import { SunIcon } from "@/components/icons/sun-icon";
import MoonIcon from "@/components/icons/moon-icon";

export function ThemeToggle() {
  const { theme, toggle } = useTheme();
  const isDark = theme === "dark";

  return (
    <button
      onClick={toggle}
      aria-label={`Switch to ${isDark ? "light" : "dark"} theme`}
      className="flex w-full items-center gap-2 rounded-lg px-3 py-2 text-left text-sm text-fg-muted transition-colors hover:bg-fg/5"
    >
      <span aria-hidden className="inline-flex">
        {isDark ? <SunIcon size={18} /> : <MoonIcon size={18} />}
      </span>
      {isDark ? "Light mode" : "Dark mode"}
    </button>
  );
}
