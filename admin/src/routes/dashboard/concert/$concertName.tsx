import { Load, SelectiveConcert } from "@/components";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/dashboard/concert/$concertName")({
  component: RouteComponent,
});

function RouteComponent() {
  return (
    <Load>
      <SelectiveConcert />
    </Load>
  );
}
