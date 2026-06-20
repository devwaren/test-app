import {
  Calendar,
  Download,
  FileQuestion,
  Headphones,
  LayoutDashboard,
  Music,
  NewspaperIcon,
  Podcast,
  User,
  Video,
  WatchIcon,
} from "lucide-react";

type Props = {
  icon: string;
  size?: number;
};
export default function Icons({ icon, size = 24 }: Props) {
  switch (icon) {
    case "dashboard":
      return <LayoutDashboard size={size} />;
    case "music":
      return <Music size={size} />;
    case "news":
      return <NewspaperIcon size={size} />;
    case "events":
      return <Calendar size={size} />;
    case "users":
      return <User size={size} />;
    case "headphones":
      return <Headphones size={size} />;
    case "microphone":
      return <Podcast size={size} />;
    case "videos":
      return <Video size={size} />;
    case "movies":
      return <WatchIcon size={size} />;
    case "question":
      return <FileQuestion size={size} />;
    case "download":
      return <Download size={size} />;
    default:
      return <Music size={size} />;
  }
}
