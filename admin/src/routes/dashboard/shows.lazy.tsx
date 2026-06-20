import { Load } from "@/components";
import { createLazyFileRoute } from "@tanstack/react-router";
import { pages } from "@/pages";

export const Route = createLazyFileRoute("/dashboard/shows")({
  component: RouteComponent,
});

const { Shows } = pages;

function RouteComponent() {
  return (
    <Load>
      <Shows />
    </Load>
  );
}
