import { useEffect } from "react";
import { useThemeStore } from "@/stores/theme.store";
import { Tooltip } from "react-tooltip";

type Props = {};
export default function DarkModeToggle({}: Props) {
  const { darkMode, setDarkMode } = useThemeStore();

  useEffect(() => {
    if (darkMode) {
      document.documentElement.classList.add("dark");
    } else {
      document.documentElement.classList.remove("dark");
    }
  }, [darkMode]);

  return (
    <div>
      <button
        onClick={() => setDarkMode(!darkMode)}
        aria-label=""
        data-tip={darkMode ? "Switch to Light Mode" : "Switch to Dark Mode"} // Tooltip text
        className="text-2xl dark:text-white z-[999] text-black bg-white dark:bg-gray-800 p-2 rounded-full w-8 h-8 flex justify-center items-center shadow-xl border"
        data-for="darkModeButton" // Unique id for the tooltip
      >
        <i className={`bx ${darkMode ? "bx-sun" : "bx-moon"}`}></i>
      </button>

      {/* Specify a tooltip with the same ID */}
      <Tooltip id="darkModeButton" place="top" delayShow={500} />
    </div>
  );
}
