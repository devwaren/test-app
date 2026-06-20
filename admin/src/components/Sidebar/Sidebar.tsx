import { AudioPlayer } from "@/widgets";
import { sections } from "./Sections";
import WeatherAPI from "@/widgets/AccuWeather";

const { ProfileHeader, TimeShows, LinkTabs } = sections;

type Props = {};
export default function Sidebar({}: Props) {
  return (
    <aside className="fixed max-w-[500px] h-screen top-0 left-0 lg:sticky min-h-screen bg-gray-400/80 dark:bg-gray-800 dark:text-gray-300 z-[50] flex flex-col justify-between overflow-hidden">
      <div>
        <ProfileHeader />
        <TimeShows />
        <div className="p-4">
          <AudioPlayer />
          <WeatherAPI />
        </div>
        <LinkTabs />
      </div>
      <div className="p-4"></div>
    </aside>
  );
}
