import { Load } from "@/components";
import { createLazyFileRoute } from "@tanstack/react-router";
import { pages } from "@/pages";

export const Route = createLazyFileRoute("/dashboard/requested-songs")({
  component: RouteComponent,
});

const { RequestedSongs } = pages;

function RouteComponent() {
  return (
    <Load>
      <RequestedSongs />
    </Load>
  );
}
