import { Load } from "@/components";
import { lazy } from "react";
const SelectedMagicVideo = lazy(
  () =>
    import("@/components/Selectives/SelectiveMagicVideo/SelectedMagicVideo.tsx")
);
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/dashboard/magic-video/$magicVideoId")({
  component: RouteComponent,
});

function RouteComponent() {
  const { magicVideoId } = Route.useParams();

  return (
    <Load>
      <SelectedMagicVideo magicVideoId={magicVideoId} />
    </Load>
  );
}
