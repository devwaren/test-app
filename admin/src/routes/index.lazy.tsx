import { Load } from "@/components";
import { pages } from "@/pages";
import { createLazyFileRoute } from "@tanstack/react-router";

export const Route = createLazyFileRoute("/")({
  component: RouteComponent,
});

const { Home } = pages;

function RouteComponent() {
  return (
    <Load>
      <Home />
    </Load>
  );
}
