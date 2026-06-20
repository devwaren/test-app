import { create } from 'zustand';
import Cookies from 'js-cookie';

// Define the structure of the enable settings
type EnableSettings = {
    show_votes: boolean;
    weather: boolean;
    darkmode: boolean;
    particles: boolean;
};

// Define the structure of the Zustand store
type EnableStore = {
    enable: EnableSettings;
    setEnable: (newEnable: Partial<EnableSettings>) => void;
    loadEnableFromCookies: () => void;
};

export const useEnableStore = create<EnableStore>((set) => ({
    enable: {
        show_votes: true,  // Set initial value for show_votes
        weather: false,    // Set initial value for weather
        darkmode: true,    // Set initial value for darkmode
        particles: false,  // Set initial value for particles
    },
    setEnable: (newEnable: Partial<EnableSettings>) => {
        set((state) => {
            const updatedEnable = { ...state.enable, ...newEnable };

            // Save the new state to cookies
            Cookies.set('enable', JSON.stringify(updatedEnable), { expires: 7 }); // Expires in 7 days

            return { enable: updatedEnable };  // Return updated enable state
        });
    },
    loadEnableFromCookies: () => {
        const savedEnable = Cookies.get('enable');
        if (savedEnable) {
            set({ enable: JSON.parse(savedEnable) });  // Load the state from cookies
        }
    },
}));
