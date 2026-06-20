import { lazy } from "react";
const ProfileHeader = lazy(() => import("./ProfileHeader.tsx"));
const TimeShows = lazy(() => import("./TimeShows.tsx"));
import { LinkTabs } from "./LinkTabs";

export const sections = { ProfileHeader, TimeShows, LinkTabs };
