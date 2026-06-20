import { Load } from "@/components";
import { pages } from "@/pages";
import { createLazyFileRoute } from "@tanstack/react-router";

export const Route = createLazyFileRoute("/dashboard/magic-videos")({
  component: RouteComponent,
});

const { MagicVideos } = pages;

function RouteComponent() {
  return (
    <Load>
      <MagicVideos />
    </Load>
  );
}
