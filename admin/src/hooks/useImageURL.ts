import { useHydrate } from "./useHydrate";

const useImageURL = () => {
  const imagesUrl = useHydrate<string>({
    initialize: () =>
      import.meta.env.MODE === "production"
        ? "https://demo-magic899.up.railway.app"
        : "http://localhost:8081",
    initialState: "http://localhost:8081",
  });

  const imageLink = imagesUrl + "/images/";

  return { imageLink };
};

export { useImageURL };
