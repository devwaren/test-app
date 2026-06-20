import Load from "@/components/ui/Load";
import { pages } from "@/pages";
import { createLazyFileRoute } from "@tanstack/react-router";

export const Route = createLazyFileRoute("/dashboard/")({
  component: RouteComponent,
});

const { Settings } = pages;

function RouteComponent() {
  return (
    <Load>
      <Settings />
    </Load>
  );
}
