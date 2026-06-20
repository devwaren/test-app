import { TimeShower } from "@/widgets";

type Props = {};
export default function TimeShows({}: Props) {
  return (
    <div className="p-4 relative">
      <TimeShower />
      <img
        src="/djs/headphone.png"
        alt="headphone"
        className="w-40 absolute top-[-10px] right-0"
      />
    </div>
  );
}
