import { cyclicRefRemover } from "@/components";
import { useNewQuery } from "./useNewQuery";

const useFetchMovies = (id?: string) => {
  const { data, isLoading, isError } = useNewQuery<{ concerts: Concert[] }>({
    key: "movies",
    api: "/api/v1/concerts",
    id,
  });

  const concerts = cyclicRefRemover(data?.concerts) || [];

  return { concerts, isLoading, isError };
};

export { useFetchMovies };
