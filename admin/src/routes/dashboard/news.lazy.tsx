import Load from "@/components/ui/Load";
import { pages } from "@/pages";
import { createLazyFileRoute } from "@tanstack/react-router";

export const Route = createLazyFileRoute("/dashboard/news")({
  component: RouteComponent,
});

const { News } = pages;

function RouteComponent() {
  return (
    <Load>
      <News />
    </Load>
  );
}
