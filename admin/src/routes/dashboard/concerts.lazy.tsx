import { Load } from "@/components";
import { pages } from "@/pages";
import { createLazyFileRoute } from "@tanstack/react-router";

export const Route = createLazyFileRoute("/dashboard/concerts")({
  component: RouteComponent,
});

const { ManageConcerts } = pages;

function RouteComponent() {
  return (
    <Load>
      <ManageConcerts />
    </Load>
  );
}
