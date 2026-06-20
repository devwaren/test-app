import Load from "@/components/ui/Load";
import { layouts } from "@/layouts";
import { createLazyFileRoute } from "@tanstack/react-router";

export const Route = createLazyFileRoute("/dashboard")({
  component: RouteComponent,
});
const { Dashboard } = layouts;

function RouteComponent() {
  return (
    <Load>
      <Dashboard />
    </Load>
  );
}
