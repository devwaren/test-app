import { lazy } from "react";

const CloseButton = lazy(() => import("./Close.tsx"));
const SubmitButton = lazy(() => import("./SubmitButton.tsx"));
const DarkModeToggle = lazy(() => import("./DarkModeToggle.tsx"));

export { CloseButton, SubmitButton, DarkModeToggle };
