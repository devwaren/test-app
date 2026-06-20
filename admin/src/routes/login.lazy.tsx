import CheckAuth from "@/CheckAuth/CheckAuth";
import { Load } from "@/components";
import Login from "@/pages/Auth/Login";
import { createLazyFileRoute } from "@tanstack/react-router";
export const Route = createLazyFileRoute("/login")({
  component: RouteComponent,
});

function RouteComponent() {
  return (
    <Load>
      <CheckAuth>
        <Login />
      </CheckAuth>
    </Load>
  );
}
