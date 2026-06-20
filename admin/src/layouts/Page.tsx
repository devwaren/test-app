import { Navbar } from "@/components";
import { Outlet } from "@tanstack/react-router";

type Props = {};
export default function Page({}: Props) {
  return (
    <div className="grid overflow-hidden max-h-screen overflow-y-scroll">
      <div className="sticky top-0 left-0 z-20">
        <div className="relative w-full h-[100px] p-4 pb-9">
          {/* Glass effect background */}
          <div className="w-full h-full absolute top-0 left-0 backdrop-blur-sm bg-yellow-100/10 dark:bg-gray-500/10 shadow-sm pointer-events-none"></div>
          <Navbar />
        </div>
      </div>
      <div className="p-4 overflow-y-scroll">
        <Outlet />
      </div>
    </div>
  );
}
