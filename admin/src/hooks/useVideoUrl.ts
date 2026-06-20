import { useHydrate } from "./useHydrate";

const useVideoUrl = () => {
  const videoUrl = useHydrate<string>({
    initialize: () =>
      import.meta.env.MODE === "production"
        ? "https://demo-magic899.up.railway.app"
        : "http://localhost:8081",
    initialState: "http://localhost:8081",
  });

  const videoLink = videoUrl + "/play/video/";

  return { videoLink };
};

export { useVideoUrl };
