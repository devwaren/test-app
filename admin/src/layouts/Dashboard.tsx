import { Sidebar } from "@/components";
import Page from "./Page";

type Props = {};
export default function Dashboard({}: Props) {
  return (
    <div className="grid grid-cols-5 bg-magic bg-no-repeat bg-cover bg-center h-full overflow-hidden">
      <Sidebar />
      <div className="col-span-5 lg:col-span-4 relative bg-gray-600/90 dark:bg-black/90 text-white w-full overflow-hidden">
        <Page />
      </div>
    </div>
  );
}
