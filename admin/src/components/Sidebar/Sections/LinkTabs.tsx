import { cyclicRefRemover, Icons } from "@/components";
import { links } from "@/constants";
import { Link, useLocation } from "@tanstack/react-router";

type Props = {};
export function LinkTabs({}: Props) {
  const cleanedLinks = cyclicRefRemover(links);
  const location = useLocation();

  return (
    <div className="px-4 h-[calc(100%-30em)] overflow-y-auto">
      <ul>
        {cleanedLinks.map(link => (
          <Link key={link.path} to={link.path}>
            <li
              className={`flex items-center relative rounded-md dark:hover:bg-gray-500/80 hover:bg-yellow-100/80  dark:hover:text-white overflow-hidden gap-4 py-2 px-4 my-1 ${
                location.pathname === link.path
                  ? "bg-yellow-100/60 text-black dark:bg-gray-700/80 dark:text-white"
                  : ""
              }`}>
              <Icons icon={link.icon} size={20} />
              <p>{link.name}</p>
              {location.pathname === link.path && (
                <div className="h-full w-[2px] bg-black dark:bg-yellow-300 absolute left-0"></div>
              )}
            </li>
          </Link>
        ))}
      </ul>
    </div>
  );
}
