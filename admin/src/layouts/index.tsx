import { lazy } from "react";

const Dashboard = lazy(() => import("./Dashboard.tsx"));
const Page = lazy(() => import("./Page.tsx"));

export const layouts = { Dashboard, Page };
