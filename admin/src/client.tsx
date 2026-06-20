import React, { lazy } from "react";
import { hydrateRoot } from "react-dom/client";
const App = lazy(() => import("./App.tsx"));
import { disableReactDevTools } from "@fvilers/disable-react-devtools";
import "./css/index.css";

if (import.meta.env.MODE === "production") {
  disableReactDevTools();
}

hydrateRoot(
  document.getElementById("root") as HTMLElement,
  <React.StrictMode>
    <App />
  </React.StrictMode>
);
