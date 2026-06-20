import { Load } from "@/components";
import { pages } from "@/pages";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/dashboard/rbo-movies-release")({
  component: RouteComponent,
});

const { Rbo } = pages;

function RouteComponent() {
  return (
    <Load>
      <Rbo />
    </Load>
  );
}
