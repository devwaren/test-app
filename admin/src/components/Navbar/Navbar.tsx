import { assets } from "@/assets/assets";
import { useAuth, useNavigate } from "@/hooks";
import DarkModeToggle from "../Buttons/DarkModeToggle";

type Props = {};

export default function Navbar({}: Props) {
  const { arrow_left, arrow_right } = assets;

  const navigate = useNavigate();

  const { userFullname, userFirstName } = useAuth();

  return (
    <header className="relative w-full flex justify-between items-center font-semibold py-4 bg-yellow-100 dark:bg-slate-800 p-4 rounded-md pb-4 shadow-md">
      <div className="flex items-center gap-2">
        <img
          src={arrow_left}
          alt="arrow icon left"
          className="w-8 bg-black dark:bg-gray-400  p-2 rounded-2xl cursor-pointer"
          onClick={() => navigate("prev")}
        />
        <img
          src={arrow_right}
          alt="arrow icon right"
          className="w-8 bg-black dark:bg-gray-400 p-2 rounded-2xl cursor-pointer"
          onClick={() => navigate("next")}
        />
        <div className="ml-5">
          <h1 className="text-base font-normal text-black dark:text-white">
            Magic 89.9 | Website Admin Panel ver. 1.0.4
          </h1>
        </div>
      </div>
      <div className="flex items-center gap-4">
        <div className="bg-black rounded-2xl">
          <p className=" py-1 px-3 text-[15px] cursor-pointer bg-gradient-to-tr from-yellow-200 via-white to-teal-400 bg-clip-text text-transparent">
            Welcome back, {userFirstName}!
          </p>
        </div>
        <DarkModeToggle />
        <p className="bg-yellow-500 text-black w-7 h-7 rounded-full flex items-center justify-center cursor-pointer">
          {userFullname?.slice(0, 1)}
        </p>
      </div>
    </header>
  );
}
