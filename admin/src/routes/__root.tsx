import CheckAuth from "@/CheckAuth/CheckAuth";
import { createRootRoute, Outlet } from "@tanstack/react-router";
import { ToastContainer } from "react-toastify";

export const Route = createRootRoute({
  component: RootComponent,
});

function RootComponent() {
  return (
    <>
      <CheckAuth>
        <Outlet />
        <ToastContainer />
      </CheckAuth>
    </>
  );
}
