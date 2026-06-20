import { Load, SelectedMovie } from "@/components";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/dashboard/movie/$movieName")({
  component: RouteComponent,
});

function RouteComponent() {
  const { movieName } = Route.useParams();

  return (
    <Load>
      <SelectedMovie movieName={movieName} />
    </Load>
  );
}
