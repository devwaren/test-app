import { Load } from "@/components";
import { pages } from "@/pages";
import { createLazyFileRoute } from "@tanstack/react-router";

export const Route = createLazyFileRoute("/dashboard/music-votes")({
  component: RouteComponent,
});

const { MusicVotes } = pages;

function RouteComponent() {
  return (
    <Load>
      <MusicVotes />
    </Load>
  );
}
