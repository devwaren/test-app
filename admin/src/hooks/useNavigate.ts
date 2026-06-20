import { useRouter } from "@tanstack/react-router";

type Path = `/${string}`;

type NavigateRules = -1 | 1;

type Navigation = "prev" | "next" | NavigateRules | Path;

type Navigate = (par: Navigation) => void;

const useNavigate = (): Navigate => {
  const route = useRouter();

  return (par: Navigation) => {
    if (par === null || par === undefined) {
      console.error("Navigation parameter cannot be null or undefined.");
      return;
    }

    switch (par) {
      case "prev":
      case -1:
        route.history.go(-1);
        break;
      case "next":
      case 1:
        route.history.go(1);
        break;
      default:
        if (typeof par === "string" && par.startsWith("/")) {
          route.history.push(par);
        } else {
          console.error(`Invalid navigation parameter: ${par}`);
        }
        break;
    }
  };
};

export { useNavigate };
