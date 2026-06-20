import { createRouter, RouterProvider } from "@tanstack/react-router";
import "boxicons/css/boxicons.min.css";
import "remixicon/fonts/remixicon.css";
import "slick-carousel/slick/slick.css";
import "slick-carousel/slick/slick-theme.css";
import Hydrate from "./server/Hydrate.tsx";
import { routeTree } from "./gen/routeTree.gen.mts";
import { pages } from "./pages/";

const { NotFound404 } = pages;

// Define the router
const router = createRouter({
  routeTree,
  defaultNotFoundComponent: NotFound404,
});

export default function App() {
  return (
    <Hydrate>
      <RouterProvider router={router} />
    </Hydrate>
  );
}
