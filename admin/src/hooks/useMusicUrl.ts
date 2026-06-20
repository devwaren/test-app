import { useHydrate } from "./useHydrate";

const useMusicUrl = () => {
  const musicUrl = useHydrate<string>({
    initialize: () =>
      import.meta.env.MODE === "production"
        ? "https://demo-magic899.up.railway.app"
        : "http://localhost:8081",
    initialState: "https://demo-magic899.up.railway.app",
  });

  const musicLink = musicUrl + "/play/music/";

  return { musicLink };
};

export { useMusicUrl };
