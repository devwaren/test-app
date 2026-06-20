import Cookies from "js-cookie";
import { create } from "zustand";

type DarkModeState = {
    darkMode: boolean;
    setDarkMode: (darkMode: boolean) => void;  // Accept the boolean directly
}

export const useThemeStore = create<DarkModeState>(
    (set) => ({
        darkMode: Cookies.get("darkMode") === "true",  // Initialize with cookie value
        setDarkMode: (darkMode: boolean) => {
            Cookies.set("darkMode", String(darkMode));  // Save the new dark mode value in cookies
            set({ darkMode });  // Directly update the state
        },
    })
);
