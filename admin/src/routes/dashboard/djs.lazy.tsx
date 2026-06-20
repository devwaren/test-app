import { Load } from "@/components";
import { createLazyFileRoute } from "@tanstack/react-router";
import { pages } from "@/pages";
export const Route = createLazyFileRoute("/dashboard/djs")({
  component: RouteComponent,
});

const { ManageDJs } = pages;

function RouteComponent() {
  return (
    <Load>
      <ManageDJs />
    </Load>
  );
}
