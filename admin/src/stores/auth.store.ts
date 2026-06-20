import { create } from "zustand";
import { immer } from "zustand/middleware/immer";
import Cookies from "js-cookie";

const isProd = import.meta.env.MODE === "production" ? true : false;

export const useAuthStore = create<AuthStore>()(

    immer((set) => ({
        authUser: Cookies.get("authUser") ? JSON.parse(Cookies.get("authUser") as string) : undefined,
        token: Cookies.get("token") || undefined,


        SET_USER: (authUser: AuthStore["authUser"]) =>
            set((state: AuthStore) => {
                state.authUser = authUser;
                Cookies.set("authUser", JSON.stringify(authUser), {
                    expires: 7,
                    // secure: isProd, // Ensure cookie is sent only over HTTPS
                });
            }),
        SET_TOKEN: (authToken: AuthStore["token"]) =>
            set((state: AuthStore) => {
                state.token = authToken;
                Cookies.set("token", (authToken as string), {
                    expires: 7,
                    // secure: isProd, // Ensure cookie is sent only over HTTPS

                });
            }),
        CLEAR_AUTH: () =>
            set((state: AuthStore) => {
                state.authUser = undefined;
                state.token = undefined;

                // Remove all remaining cookies dynamically
                document.cookie.split(";").forEach((cookie) => {
                    const cookieName = cookie.split("=")[0].trim();
                    Cookies.remove(cookieName, { secure: isProd });
                });
            }),
    }))
);
