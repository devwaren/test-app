import { useAuth, useHydrate } from "@/hooks";

type Props = {};
export default function ProfileHeader({}: Props) {
  const { userFirstName, userRole, userImage, logout } = useAuth();

  const imagesUrl = useHydrate<string>({
    initialize: () =>
      import.meta.env.MODE === "production"
        ? "https://demo-magic899.up.railway.app"
        : "http://localhost:8081",
    initialState: "https://demo-magic899.up.railway.app",
  });

  const imageLink = imagesUrl + "/images/" + userImage;

  return (
    <div className="flex items-center justify-between h-[100px] bg-yellow-100 dark:bg-gray-900 dark:text-white gap-4 py-4 pl-4 shadow-md z-[20]">
      <div className="flex items-center gap-4">
        <div className="w-[60px] h-[60px] rounded-full overflow-hidden border border-black p-1">
          <img
            src={imageLink || "/magic.webp"}
            alt="profile"
            className="w-full h-full object-cover rounded-full"
          />
        </div>
        <div className="leading-[20px]">
          <h1 className="text-base">{userFirstName}</h1>
          <p className="text-xs dark:text-gray-400">{userRole}</p>
          <button
            className="text-xs bg-red-500 px-2 py-1 rounded-md text-white mt-2"
            onClick={logout}>
            Logout
          </button>
        </div>
      </div>
      <button className="block lg:hidden bg-yellow-300 h-full rounded-l-full p-2 shadow-lg text-black">
        <div className="bx bx-arrow-to-left text-4xl px-2"></div>
      </button>
    </div>
  );
}
