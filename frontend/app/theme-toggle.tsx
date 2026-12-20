import { useState } from "react";
import { Moon, Sun } from "lucide-react";
export function ThemeToggle() {
  const [theme, set] = useState(document.documentElement.dataset.theme);
  return (
    <button
      title="切换主题"
      onClick={() => {
        const val = theme === "dark" ? "light" : "dark";
        document.documentElement.dataset.theme = val;
        localStorage.setItem("inlet-theme", val);
        set(val);
      }}
    >
      {theme === "dark" ? (
        <Sun className="theme-icon" />
      ) : (
        <Moon className="theme-icon" />
      )}
    </button>
  );
}
