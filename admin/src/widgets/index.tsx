import { lazy } from "react";
const AudioPlayer = lazy(() => import("./AudioPlayer.tsx"));
const TimeShower = lazy(() => import("./TimeShower.tsx"));

export { AudioPlayer, TimeShower };
